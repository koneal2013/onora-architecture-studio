/**
 * Onora Architecture Studio — Hybrid Tactile Web Audio Engine
 *  - Primary voice: CC0 1.0 Public Domain Kenney.nl Interface Sounds (`/sfx/*.wav`),
 *    lazy-loaded and decoded into Web Audio `AudioBuffer`s on first user gesture.
 *  - Subtle ±3–5% playback rate jitter, master lowpass warmth filter, and per-event
 *    cooldowns (45ms–600ms) so high-speed simulation stays serene and editorial.
 *  - Seamless fallback: warm D-major pentatonic Web Audio synthesizer when samples
 *    are still loading, unreachable, or unavailable.
 *  - Gracefully no-ops in SSR, Node, and jsdom test environments without throwing.
 */

export type SoundId =
  | 'place'
  | 'connect'
  | 'delete'
  | 'split'
  | 'repair'
  | 'fault'
  | 'complete'
  | 'toggle';

export type SoundKind =
  | SoundId
  | 'mission_complete'
  | 'block'
  | 'drop'
  | 'cache_hit'
  | 'chaos_started';

export interface SoundEngine {
  setEnabled: (enabled: boolean) => void;
  isEnabled: () => boolean;
  play: (kind: SoundKind) => void;
  playPlace: () => void;
  playConnect: () => void;
  playDelete: () => void;
  playSplit: () => void;
  playRepair: () => void;
  playFault: () => void;
  playMissionComplete: () => void;
  playToggle: () => void;
}

interface AudioContextHost {
  AudioContext?: typeof AudioContext;
  webkitAudioContext?: typeof AudioContext;
}

interface SamplePlayOptions {
  gain: number;
  baseRate?: number;
  /** Organic fractional pitch/speed spread (e.g. 0.04 => +/-4%) */
  rateJitter?: number;
  delaySec?: number;
}

interface ToneOptions {
  frequency: number;
  endFrequency?: number;
  type: OscillatorType;
  startTime: number;
  attackSec: number;
  durationSec: number;
  peakGain: number;
  filterCutoffHz?: number;
  filterEndCutoffHz?: number;
  detuneCents?: number;
}

const SFX_PATHS: Readonly<Record<SoundId, string>> = {
  place: '/sfx/place.wav',
  connect: '/sfx/connect.wav',
  delete: '/sfx/delete.wav',
  split: '/sfx/split.wav',
  repair: '/sfx/repair.wav',
  fault: '/sfx/fault.wav',
  complete: '/sfx/complete.wav',
  toggle: '/sfx/toggle.wav',
};

const SFX_PLAY_CONFIG: Readonly<Record<SoundId, SamplePlayOptions>> = {
  place: { gain: 0.42, rateJitter: 0.045 },
  connect: { gain: 0.38, rateJitter: 0.04 },
  delete: { gain: 0.30, rateJitter: 0.035 },
  split: { gain: 0.18, rateJitter: 0.05 },
  repair: { gain: 0.45, rateJitter: 0.03 },
  fault: { gain: 0.34, rateJitter: 0.03 },
  complete: { gain: 0.55, rateJitter: 0 },
  toggle: { gain: 0.28, rateJitter: 0.035 },
};

// D Major Pentatonic palette — warm, calm, architectural
const PLACE_MELODY_HZ: readonly number[] = [
  293.66, // D4
  329.63, // E4
  369.99, // F#4
  440.0,  // A4
  493.88, // B4
  587.33, // D5
  440.0,  // A4
  369.99, // F#4
];

const CONNECT_INTERVALS_HZ: readonly (readonly [number, number])[] = [
  [293.66, 440.0],
  [329.63, 493.88],
  [369.99, 587.33],
  [440.0, 659.25],
];

const SPLIT_CRYSTAL_HZ: readonly number[] = [739.99, 880.0, 987.77, 1174.66];
const REPAIR_TRIAD_HZ: readonly number[] = [392.0, 493.88, 587.33];
const MISSION_COMPLETE_ARPEGGIO_HZ: readonly number[] = [293.66, 369.99, 440.0, 587.33];

const MASTER_GAIN_LEVEL = 0.26;
const MASTER_FILTER_CUTOFF_HZ = 4800;
const MASTER_FILTER_Q = 0.65;
const MIN_EXP_GAIN = 0.0001;

// Per-event cooldown windows (45ms–600ms)
const COOLDOWN_MS: Readonly<Record<SoundId, number>> = {
  place: 45,
  connect: 55,
  delete: 60,
  split: 185,
  repair: 160,
  fault: 380,
  complete: 600,
  toggle: 55,
};

function nowMs(): number {
  if (typeof performance !== 'undefined' && typeof performance.now === 'function') {
    return performance.now();
  }
  return Date.now();
}

function decodeAudioBuffer(ctx: AudioContext, data: ArrayBuffer): Promise<AudioBuffer> {
  return new Promise<AudioBuffer>((resolve, reject) => {
    let settled = false;
    const onSuccess = (buffer: AudioBuffer) => {
      if (!settled) {
        settled = true;
        resolve(buffer);
      }
    };
    const onError = (err: unknown) => {
      if (!settled) {
        settled = true;
        reject(err);
      }
    };

    try {
      const maybePromise = ctx.decodeAudioData(data, onSuccess, onError);
      if (maybePromise && typeof maybePromise.then === 'function') {
        maybePromise.then(onSuccess, onError);
      }
    } catch (err) {
      onError(err);
    }
  });
}

export function createSoundEngine(): SoundEngine {
  let enabled = true;
  let audioCtx: AudioContext | null = null;
  let masterGain: GainNode | null = null;
  let masterFilter: BiquadFilterNode | null = null;

  const sampleBuffers = new Map<SoundId, AudioBuffer>();
  let preloadStarted = false;
  let detachWarmupListeners: (() => void) | null = null;

  let placeStep = 0;
  let connectStep = 0;
  let splitStep = 0;

  const lastPlayedMs: Record<SoundId, number> = {
    place: -Infinity,
    connect: -Infinity,
    delete: -Infinity,
    split: -Infinity,
    repair: -Infinity,
    fault: -Infinity,
    complete: -Infinity,
    toggle: -Infinity,
  };

  function preloadSamples(ctx: AudioContext): void {
    if (preloadStarted) return;
    if (typeof fetch !== 'function' || typeof ctx.decodeAudioData !== 'function') return;
    preloadStarted = true;

    const entries = Object.entries(SFX_PATHS) as [SoundId, string][];
    for (const [id, url] of entries) {
      if (sampleBuffers.has(id)) continue;
      void (async () => {
        try {
          const response = await fetch(url);
          if (!response || !response.ok) return;
          const arrayBuffer = await response.arrayBuffer();
          if (ctx.state === 'closed') return;
          const decoded = await decodeAudioBuffer(ctx, arrayBuffer);
          if (decoded && decoded.length > 0) {
            sampleBuffers.set(id, decoded);
          }
        } catch {
          // Silently keep D-major pentatonic synth fallback
        }
      })();
    }
  }

  function ensureContext(): { ctx: AudioContext; destination: AudioNode } | null {
    if (!enabled || typeof window === 'undefined') {
      return null;
    }

    try {
      if (!audioCtx) {
        const host = window as unknown as AudioContextHost;
        const AudioCtxCtor = host.AudioContext ?? host.webkitAudioContext;
        if (typeof AudioCtxCtor !== 'function') {
          return null;
        }

        const ctx = new AudioCtxCtor();
        const gain = ctx.createGain();
        gain.gain.setValueAtTime(MASTER_GAIN_LEVEL, ctx.currentTime);

        const filter = ctx.createBiquadFilter();
        filter.type = 'lowpass';
        filter.frequency.setValueAtTime(MASTER_FILTER_CUTOFF_HZ, ctx.currentTime);
        filter.Q.setValueAtTime(MASTER_FILTER_Q, ctx.currentTime);

        filter.connect(gain);
        gain.connect(ctx.destination);

        audioCtx = ctx;
        masterGain = gain;
        masterFilter = filter;
      }

      if (audioCtx.state === 'closed') {
        audioCtx = null;
        masterGain = null;
        masterFilter = null;
        preloadStarted = false;
        return null;
      }

      if (audioCtx.state === 'suspended') {
        void audioCtx.resume().catch(() => undefined);
      }

      if (!masterFilter) {
        return null;
      }

      detachWarmupListeners?.();
      detachWarmupListeners = null;
      preloadSamples(audioCtx);
      return { ctx: audioCtx, destination: masterFilter };
    } catch {
      return null;
    }
  }

  function attachFirstInteractionWarmup(): void {
    if (
      typeof window === 'undefined' ||
      typeof window.addEventListener !== 'function' ||
      typeof window.removeEventListener !== 'function'
    ) {
      return;
    }

    const handleFirstGesture = () => {
      if (!enabled) return;
      ensureContext();
    };

    const cleanup = () => {
      try {
        window.removeEventListener('pointerdown', handleFirstGesture);
        window.removeEventListener('keydown', handleFirstGesture);
      } catch {
        // Ignore teardown errors
      }
    };

    try {
      window.addEventListener('pointerdown', handleFirstGesture, { passive: true });
      window.addEventListener('keydown', handleFirstGesture, { passive: true });
      detachWarmupListeners = cleanup;
    } catch {
      // Ignore restricted environments
    }
  }

  attachFirstInteractionWarmup();

  function playSample(
    ctx: AudioContext,
    destination: AudioNode,
    id: SoundId,
    options: SamplePlayOptions,
  ): boolean {
    const buffer = sampleBuffers.get(id);
    if (!buffer) return false;

    try {
      const source = ctx.createBufferSource();
      source.buffer = buffer;

      const baseRate = options.baseRate ?? 1;
      const jitter = options.rateJitter ?? 0;
      const variation = jitter > 0 ? (Math.random() * 2 - 1) * jitter : 0;
      const startTime = ctx.currentTime + (options.delaySec ?? 0.002);

      source.playbackRate.setValueAtTime(Math.max(0.5, baseRate * (1 + variation)), startTime);

      const voiceGain = ctx.createGain();
      voiceGain.gain.setValueAtTime(Math.max(0, options.gain), startTime);

      source.connect(voiceGain);
      voiceGain.connect(destination);

      source.onended = () => {
        try {
          source.disconnect();
          voiceGain.disconnect();
        } catch {
          // Ignore closed-context teardown
        }
      };

      source.start(startTime);
      return true;
    } catch {
      return false;
    }
  }

  function scheduleTone(ctx: AudioContext, destination: AudioNode, options: ToneOptions): void {
    try {
      const {
        frequency,
        endFrequency,
        type,
        startTime,
        attackSec,
        durationSec,
        peakGain,
        filterCutoffHz,
        filterEndCutoffHz,
        detuneCents,
      } = options;

      const safePeak = Math.max(peakGain, MIN_EXP_GAIN * 2);
      const attackEnd = startTime + Math.max(attackSec, 0.003);
      const decayEnd = Math.max(attackEnd + 0.02, startTime + durationSec);
      const stopTime = decayEnd + 0.025;

      const osc = ctx.createOscillator();
      osc.type = type;
      osc.frequency.setValueAtTime(frequency, startTime);
      if (typeof endFrequency === 'number' && endFrequency > 0) {
        osc.frequency.exponentialRampToValueAtTime(endFrequency, decayEnd);
      }
      if (typeof detuneCents === 'number') {
        osc.detune.setValueAtTime(detuneCents, startTime);
      }

      const env = ctx.createGain();
      env.gain.setValueAtTime(MIN_EXP_GAIN, startTime);
      env.gain.exponentialRampToValueAtTime(safePeak, attackEnd);
      env.gain.exponentialRampToValueAtTime(MIN_EXP_GAIN, decayEnd);
      env.gain.linearRampToValueAtTime(0, stopTime);

      let voiceFilter: BiquadFilterNode | null = null;
      if (typeof filterCutoffHz === 'number') {
        voiceFilter = ctx.createBiquadFilter();
        voiceFilter.type = 'lowpass';
        voiceFilter.frequency.setValueAtTime(filterCutoffHz, startTime);
        voiceFilter.Q.setValueAtTime(0.8, startTime);
        if (typeof filterEndCutoffHz === 'number' && filterEndCutoffHz > 0) {
          voiceFilter.frequency.exponentialRampToValueAtTime(filterEndCutoffHz, decayEnd);
        }
        osc.connect(voiceFilter);
        voiceFilter.connect(env);
      } else {
        osc.connect(env);
      }

      env.connect(destination);

      osc.onended = () => {
        try {
          osc.disconnect();
          voiceFilter?.disconnect();
          env.disconnect();
        } catch {
          // Ignore teardown errors
        }
      };

      osc.start(startTime);
      osc.stop(stopTime);
    } catch {
      // Gracefully ignore constrained audio scheduling failures
    }
  }

  function acquireVoice(id: SoundId): { ctx: AudioContext; destination: AudioNode } | null {
    const tMs = nowMs();
    if (tMs - lastPlayedMs[id] < COOLDOWN_MS[id]) {
      return null;
    }
    const audio = ensureContext();
    if (!audio) {
      return null;
    }
    lastPlayedMs[id] = tMs;
    return audio;
  }

  function setEnabled(nextEnabled: boolean): void {
    enabled = nextEnabled;
    if (audioCtx && masterGain && audioCtx.state !== 'closed') {
      try {
        const t = audioCtx.currentTime;
        masterGain.gain.cancelScheduledValues(t);
        masterGain.gain.setTargetAtTime(nextEnabled ? MASTER_GAIN_LEVEL : 0, t, 0.025);
      } catch {
        // Ignore ramp errors
      }
    }
  }

  function isEnabled(): boolean {
    return enabled;
  }

  function playPlace(): void {
    const audio = acquireVoice('place');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'place', SFX_PLAY_CONFIG.place)) return;

    const freq = PLACE_MELODY_HZ[placeStep % PLACE_MELODY_HZ.length];
    placeStep += 1;
    const t = audio.ctx.currentTime + 0.004;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: freq,
      type: 'sine',
      startTime: t,
      attackSec: 0.009,
      durationSec: 0.29,
      peakGain: 0.34,
      filterCutoffHz: 2600,
      filterEndCutoffHz: 950,
    });
    scheduleTone(audio.ctx, audio.destination, {
      frequency: freq * 2,
      type: 'triangle',
      startTime: t,
      attackSec: 0.006,
      durationSec: 0.14,
      peakGain: 0.075,
      filterCutoffHz: 2400,
    });
  }

  function playConnect(): void {
    const audio = acquireVoice('connect');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'connect', SFX_PLAY_CONFIG.connect)) return;

    const [rootHz, upperHz] = CONNECT_INTERVALS_HZ[connectStep % CONNECT_INTERVALS_HZ.length];
    connectStep += 1;
    const t = audio.ctx.currentTime + 0.004;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: rootHz,
      type: 'triangle',
      startTime: t,
      attackSec: 0.006,
      durationSec: 0.16,
      peakGain: 0.22,
      filterCutoffHz: 2400,
    });
    scheduleTone(audio.ctx, audio.destination, {
      frequency: upperHz,
      type: 'sine',
      startTime: t + 0.062,
      attackSec: 0.006,
      durationSec: 0.24,
      peakGain: 0.28,
      filterCutoffHz: 3200,
    });
  }

  function playDelete(): void {
    const audio = acquireVoice('delete');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'delete', SFX_PLAY_CONFIG.delete)) return;

    const t = audio.ctx.currentTime + 0.003;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: 215,
      endFrequency: 128,
      type: 'triangle',
      startTime: t,
      attackSec: 0.007,
      durationSec: 0.135,
      peakGain: 0.24,
      filterCutoffHz: 620,
      filterEndCutoffHz: 240,
    });
    scheduleTone(audio.ctx, audio.destination, {
      frequency: 146.83,
      endFrequency: 110.0,
      type: 'sine',
      startTime: t,
      attackSec: 0.008,
      durationSec: 0.15,
      peakGain: 0.16,
    });
  }

  function playSplit(): void {
    const audio = acquireVoice('split');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'split', SFX_PLAY_CONFIG.split)) return;

    const freq = SPLIT_CRYSTAL_HZ[splitStep % SPLIT_CRYSTAL_HZ.length];
    splitStep += 1;
    const t = audio.ctx.currentTime + 0.003;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: freq,
      endFrequency: freq * 1.015,
      type: 'sine',
      startTime: t,
      attackSec: 0.004,
      durationSec: 0.095,
      peakGain: 0.115,
      filterCutoffHz: 4200,
    });
    scheduleTone(audio.ctx, audio.destination, {
      frequency: freq * 1.25,
      type: 'sine',
      startTime: t + 0.028,
      attackSec: 0.003,
      durationSec: 0.07,
      peakGain: 0.06,
      filterCutoffHz: 4400,
    });
  }

  function playRepair(): void {
    const audio = acquireVoice('repair');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'repair', SFX_PLAY_CONFIG.repair)) return;

    const t = audio.ctx.currentTime + 0.004;
    REPAIR_TRIAD_HZ.forEach((freq, idx) => {
      const noteStart = t + idx * 0.072;
      scheduleTone(audio.ctx, audio.destination, {
        frequency: freq,
        type: 'sine',
        startTime: noteStart,
        attackSec: 0.014,
        durationSec: 0.34 + idx * 0.05,
        peakGain: 0.22 + idx * 0.025,
        filterCutoffHz: 1500 + idx * 450,
        filterEndCutoffHz: 2800,
      });
      scheduleTone(audio.ctx, audio.destination, {
        frequency: freq,
        type: 'triangle',
        startTime: noteStart,
        attackSec: 0.016,
        durationSec: 0.26 + idx * 0.04,
        peakGain: 0.075,
        detuneCents: 3,
        filterCutoffHz: 1800,
      });
    });
  }

  function playFault(): void {
    const audio = acquireVoice('fault');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'fault', SFX_PLAY_CONFIG.fault)) return;

    const t = audio.ctx.currentTime + 0.005;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: 98.0,
      endFrequency: 73.42,
      type: 'sine',
      startTime: t,
      attackSec: 0.018,
      durationSec: 0.26,
      peakGain: 0.34,
      filterCutoffHz: 280,
    });
    scheduleTone(audio.ctx, audio.destination, {
      frequency: 82.41,
      endFrequency: 65.41,
      type: 'triangle',
      startTime: t + 0.135,
      attackSec: 0.02,
      durationSec: 0.32,
      peakGain: 0.26,
      filterCutoffHz: 240,
      filterEndCutoffHz: 140,
    });
  }

  function playMissionComplete(): void {
    const audio = acquireVoice('complete');
    if (!audio) return;

    const t = audio.ctx.currentTime + 0.006;
    if (playSample(audio.ctx, audio.destination, 'complete', SFX_PLAY_CONFIG.complete)) {
      scheduleTone(audio.ctx, audio.destination, {
        frequency: 587.33,
        type: 'sine',
        startTime: t + 0.085,
        attackSec: 0.055,
        durationSec: 0.68,
        peakGain: 0.11,
        filterCutoffHz: 2600,
        filterEndCutoffHz: 1150,
      });
      scheduleTone(audio.ctx, audio.destination, {
        frequency: 880.0,
        type: 'sine',
        startTime: t + 0.14,
        attackSec: 0.075,
        durationSec: 0.72,
        peakGain: 0.065,
        filterCutoffHz: 3200,
        filterEndCutoffHz: 1600,
      });
      return;
    }

    MISSION_COMPLETE_ARPEGGIO_HZ.forEach((freq, idx) => {
      const noteStart = t + idx * 0.095;
      const isFinal = idx === MISSION_COMPLETE_ARPEGGIO_HZ.length - 1;
      const duration = isFinal ? 0.72 : 0.44;
      scheduleTone(audio.ctx, audio.destination, {
        frequency: freq,
        type: 'sine',
        startTime: noteStart,
        attackSec: 0.012,
        durationSec: duration,
        peakGain: isFinal ? 0.32 : 0.24,
        filterCutoffHz: 3400,
      });
      scheduleTone(audio.ctx, audio.destination, {
        frequency: freq,
        type: 'triangle',
        startTime: noteStart,
        attackSec: 0.015,
        durationSec: duration * 0.82,
        peakGain: isFinal ? 0.12 : 0.09,
        detuneCents: idx % 2 === 0 ? 2.5 : -2.5,
        filterCutoffHz: 2800,
        filterEndCutoffHz: 1400,
      });
    });

    const finalStart = t + (MISSION_COMPLETE_ARPEGGIO_HZ.length - 1) * 0.095 + 0.02;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: 880.0,
      type: 'sine',
      startTime: finalStart,
      attackSec: 0.03,
      durationSec: 0.65,
      peakGain: 0.09,
      filterCutoffHz: 3600,
    });
  }

  function playToggle(): void {
    const audio = acquireVoice('toggle');
    if (!audio) return;
    if (playSample(audio.ctx, audio.destination, 'toggle', SFX_PLAY_CONFIG.toggle)) return;

    const t = audio.ctx.currentTime + 0.003;
    scheduleTone(audio.ctx, audio.destination, {
      frequency: 587.33,
      type: 'sine',
      startTime: t,
      attackSec: 0.004,
      durationSec: 0.075,
      peakGain: 0.14,
      filterCutoffHz: 2600,
    });
  }

  function play(kind: SoundKind): void {
    switch (kind) {
      case 'place':
        playPlace();
        break;
      case 'connect':
        playConnect();
        break;
      case 'delete':
        playDelete();
        break;
      case 'split':
        playSplit();
        break;
      case 'repair':
        playRepair();
        break;
      case 'fault':
      case 'chaos_started':
      case 'drop':
        playFault();
        break;
      case 'complete':
      case 'mission_complete':
        playMissionComplete();
        break;
      case 'toggle':
      case 'block':
      case 'cache_hit':
        playToggle();
        break;
    }
  }

  return {
    setEnabled,
    isEnabled,
    play,
    playPlace,
    playConnect,
    playDelete,
    playSplit,
    playRepair,
    playFault,
    playMissionComplete,
    playToggle,
  };
}

export const soundEngine: SoundEngine = createSoundEngine();
export default soundEngine;
