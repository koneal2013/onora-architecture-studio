import React from 'react';
import type {
  ChaosEventType,
  MissionDefinition,
  ScalePreset,
  SimulationState,
  TrafficMix,
} from '../types/game';
import { IconAlert, IconClose, IconZap } from './Icons';
import { ScaleLab } from './ScaleLab';

export interface ChaosDeckProps {
  mission: MissionDefinition;
  state: SimulationState;
  scalePresets: ScalePreset[];
  onTriggerChaos: (type: ChaosEventType) => void;
  onChangeTraffic: (mix: TrafficMix) => void;
  onClose: () => void;
}

const CHAOS_TRIGGERS: Array<{
  type: ChaosEventType;
  label: string;
  detail: string;
}> = [
  {
    type: 'celebrity_spike',
    label: 'Morning Burst Spike (2.2×)',
    detail: 'Multiplies 6 AM Moments & chart read traffic by 2.2× for 12s.',
  },
  {
    type: 'node_crash',
    label: 'Crash a Node',
    detail: 'Drops a compute, cache, or database tier offline for 10s (click node to repair).',
  },
  {
    type: 'ddos_wave',
    label: 'Bot & AST Abuse Wave',
    detail: 'Injects +180/s credential stuffing & GraphQL AST abuse probes for 12s.',
  },
  {
    type: 'freight_surge',
    label: 'Wearable Batch Surge',
    detail: 'Injects +70/s bulk wearable & lab archive payloads for 12s.',
  },
  {
    type: 'region_brownout',
    label: 'Region Brownout',
    detail: 'Severs up to 2 wires and degrades 1 node to 45% health for 12s.',
  },
];

const SANDBOX_PRESETS: Array<{ label: string; mix: TrafficMix }> = [
  {
    label: 'Clinic Steady',
    mix: { read: 220, write: 80, static: 240, freight_truck: 40, realtime: 100, celebrity: 60, payment: 40, attack: 50 },
  },
  {
    label: '7 AM Lab Surge',
    mix: { read: 280, write: 110, static: 320, freight_truck: 120, realtime: 80, celebrity: 40, payment: 30, attack: 40 },
  },
  {
    label: '6 AM Moments Storm',
    mix: { read: 520, write: 140, static: 380, freight_truck: 30, realtime: 220, celebrity: 280, payment: 45, attack: 60 },
  },
  {
    label: 'Abuse Probe Wave',
    mix: { read: 240, write: 90, static: 180, freight_truck: 20, realtime: 90, celebrity: 40, payment: 140, attack: 320 },
  },
];

const TRAFFIC_CHANNELS: Array<{ key: keyof TrafficMix; label: string; baseMax: number }> = [
  { key: 'read', label: 'Chart & Vitality Reads', baseMax: 800 },
  { key: 'write', label: 'Check-In & Chart Writes', baseMax: 500 },
  { key: 'static', label: 'React SPA & Lab PDFs', baseMax: 900 },
  { key: 'freight_truck', label: 'Wearable & Lab Batches', baseMax: 250 },
  { key: 'realtime', label: 'Ask Onora SSE Streams', baseMax: 600 },
  { key: 'celebrity', label: '6 AM Moments Burst', baseMax: 500 },
  { key: 'payment', label: 'Concierge Booking & Stripe', baseMax: 350 },
  { key: 'attack', label: 'Abuse & PHI Probes', baseMax: 450 },
];

function expandedCeiling(value: number, baseMax: number): number {
  if (value <= baseMax) return baseMax;
  return Math.ceil((value * 1.4) / 50) * 50;
}

export function ChaosDeck({
  mission,
  state,
  scalePresets,
  onTriggerChaos,
  onChangeTraffic,
  onClose,
}: ChaosDeckProps): React.ReactElement {
  const isSandbox = mission.act === 'sandbox';

  const handleSliderChange = (key: keyof TrafficMix, value: number) => {
    onChangeTraffic({
      ...state.sandboxTraffic,
      [key]: Math.max(0, Math.round(value)),
    });
  };

  return (
    <section
      aria-label="Stress tests and traffic deck"
      className="floating-overlay-right onora-floating onora-enter"
    >
      <div
        style={{
          padding: 'var(--space-3) var(--space-4)',
          borderBottom: '1px solid var(--border)',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 'var(--space-2)',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <IconZap size={15} style={{ color: 'var(--accent)' }} />
          <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
            {isSandbox ? 'SCALE LAB & STRESS DECK' : 'STRESS TEST DECK'}
          </span>
        </div>

        <button
          type="button"
          className="btn-ghost"
          style={{ padding: '4px 6px' }}
          aria-label="Close stress deck"
          onClick={onClose}
        >
          <IconClose size={14} />
        </button>
      </div>

      <div className="floating-overlay-scroll">
        {/* Active Chaos Countdown Cards */}
        {state.activeChaos.length > 0 && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
            <div className="onora-kicker" style={{ color: 'var(--warning)' }}>
              ACTIVE FAULT INJECTIONS ({state.activeChaos.length})
            </div>
            {state.activeChaos.map((ev) => {
              const pct =
                ev.durationSeconds > 0
                  ? Math.max(0, Math.min(100, (ev.remainingSeconds / ev.durationSeconds) * 100))
                  : 0;
              return (
                <div
                  key={ev.id}
                  style={{
                    padding: '8px 10px',
                    borderRadius: 'var(--radius-control-web)',
                    border: '1px solid var(--warning)',
                    background: 'var(--warning-soft)',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 4,
                  }}
                >
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <span
                      style={{
                        display: 'inline-flex',
                        alignItems: 'center',
                        gap: 6,
                        font: 'var(--ui-s)',
                        color: 'var(--text)',
                      }}
                    >
                      <IconAlert size={13} style={{ color: 'var(--warning)' }} />
                      <span>{ev.title}</span>
                    </span>
                    <span className="onora-mono" style={{ color: 'var(--warning)' }}>
                      {ev.remainingSeconds.toFixed(1)}s
                    </span>
                  </div>
                  <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--muted)' }}>
                    {ev.description}
                  </p>
                  <div className="progress-track">
                    <div
                      className="progress-fill"
                      style={{ width: `${pct}%`, background: 'var(--warning)' }}
                    />
                  </div>
                </div>
              );
            })}
          </div>
        )}

        {/* Clinic Scale Lab embedded in Sandbox */}
        {isSandbox && (
          <ScaleLab
            state={state}
            scalePresets={scalePresets}
            onApplyTraffic={onChangeTraffic}
            onTriggerChaos={onTriggerChaos}
          />
        )}

        {/* 5 Manual Chaos Triggers */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: 6 }}>
          <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
            MANUAL FAULT INJECTION
          </div>
          {CHAOS_TRIGGERS.map((trigger) => (
            <button
              key={trigger.type}
              type="button"
              className="variant-card"
              onClick={() => onTriggerChaos(trigger.type)}
            >
              <div style={{ display: 'flex', justifyContent: 'space-between', width: '100%' }}>
                <span style={{ font: 'var(--ui-s)', color: 'var(--text)' }}>{trigger.label}</span>
                <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  INJECT
                </span>
              </div>
              <span style={{ font: 'var(--body-s)', color: 'var(--muted)' }}>{trigger.detail}</span>
            </button>
          ))}
        </div>

        {/* 8 Live Traffic Sliders (available in Sandbox and live tuning) */}
        <div
          className="rail-section-card"
          style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}
        >
          <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
            LIVE TRAFFIC CHANNELS (REQ/S)
          </div>

          {isSandbox && (
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
              {SANDBOX_PRESETS.map((preset) => (
                <button
                  key={preset.label}
                  type="button"
                  className="btn-ghost"
                  style={{ padding: '4px 8px', font: 'var(--label-xs)' }}
                  onClick={() => onChangeTraffic({ ...preset.mix })}
                >
                  {preset.label}
                </button>
              ))}
            </div>
          )}

          {TRAFFIC_CHANNELS.map((channel) => {
            const val = Math.round(state.sandboxTraffic[channel.key] ?? 0);
            const max = expandedCeiling(val, channel.baseMax);
            const sliderId = `traffic-slider-${channel.key}`;
            return (
              <div key={channel.key} style={{ display: 'flex', flexDirection: 'column', gap: 2 }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', font: 'var(--body-s)' }}>
                  <label htmlFor={sliderId} style={{ color: 'var(--text)' }}>
                    {channel.label}
                  </label>
                  <span className="onora-mono" style={{ color: 'var(--accent)' }}>
                    {val}/s
                  </span>
                </div>
                <input
                  id={sliderId}
                  type="range"
                  className="onora-range"
                  min={0}
                  max={max}
                  step={5}
                  value={val}
                  onChange={(ev) => handleSliderChange(channel.key, Number(ev.target.value))}
                />
              </div>
            );
          })}
        </div>
      </div>
    </section>
  );
}

export default ChaosDeck;
