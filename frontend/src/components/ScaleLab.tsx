import React, { useEffect, useMemo, useState } from 'react';
import type {
  ChaosEventType,
  ScaleBaselineSnapshot,
  ScaleEstimateInput,
  ScaleEstimateResponse,
  ScalePreset,
  ScaleWorkloadProfile,
  SimulationState,
  TrafficMix,
} from '../types/game';
import { gameApi } from '../engine/apiClient';
import { formatHourlyCost } from '../theme/onoraTokens';
import { IconAlert, IconBookmark, IconCheck, IconTrendingUp, IconZap } from './Icons';

export interface ScaleLabProps {
  state: SimulationState;
  scalePresets: ScalePreset[];
  onApplyTraffic: (mix: TrafficMix) => void;
  onTriggerChaos: (type: ChaosEventType) => void;
}

const DEFAULT_INPUT: ScaleEstimateInput = {
  dailyUsers: 1_000_000,
  requestsPerUserPerDay: 20,
  peakMultiplier: 5,
  readPercent: 90,
  profile: 'mixed-clinic',
};

const FALLBACK_PRESETS: ScalePreset[] = [
  {
    id: 'clinic-10k',
    label: '10k Clinic',
    description: 'Single concierge clinic',
    input: { dailyUsers: 10_000, requestsPerUserPerDay: 15, peakMultiplier: 4, readPercent: 85, profile: 'mixed-clinic' },
  },
  {
    id: 'network-100k',
    label: '100k Network',
    description: 'Regional multi-clinic network',
    input: { dailyUsers: 100_000, requestsPerUserPerDay: 20, peakMultiplier: 5, readPercent: 88, profile: 'mixed-clinic' },
  },
  {
    id: 'national-1m',
    label: '1M National',
    description: 'National clinic flagship (1,158 req/s peak)',
    input: { dailyUsers: 1_000_000, requestsPerUserPerDay: 20, peakMultiplier: 5, readPercent: 90, profile: 'mixed-clinic' },
  },
  {
    id: 'peak-2x',
    label: '2× Peak',
    description: 'Double national demand (2,315 req/s)',
    input: { dailyUsers: 2_000_000, requestsPerUserPerDay: 20, peakMultiplier: 5, readPercent: 90, profile: 'mixed-clinic' },
  },
];

function formatDeltaArrow(delta: number, suffix: string, invertGood = false): { text: string; color: string } {
  if (!Number.isFinite(delta) || Math.abs(delta) < 0.05) {
    return { text: '0' + suffix, color: 'var(--muted)' };
  }
  const positive = delta > 0;
  const arrow = positive ? '▲' : '▼';
  const rounded = Math.abs(delta) >= 10 ? Math.round(Math.abs(delta)) : Number(Math.abs(delta).toFixed(1));
  const good = invertGood ? !positive : positive;
  return {
    text: `${arrow} ${rounded}${suffix}`,
    color: good ? 'var(--success)' : 'var(--warning)',
  };
}

function mixesEqual(a: TrafficMix, b: TrafficMix): boolean {
  return (
    Math.round(a.read) === Math.round(b.read) &&
    Math.round(a.write) === Math.round(b.write) &&
    Math.round(a.static) === Math.round(b.static) &&
    Math.round(a.freight_truck) === Math.round(b.freight_truck)
  );
}

export function ScaleLab({
  state,
  scalePresets,
  onApplyTraffic,
  onTriggerChaos,
}: ScaleLabProps): React.ReactElement {
  const presets = scalePresets.length > 0 ? scalePresets : FALLBACK_PRESETS;
  const [input, setInput] = useState<ScaleEstimateInput>(DEFAULT_INPUT);
  const [baseline, setBaseline] = useState<ScaleBaselineSnapshot | null>(null);
  const [response, setResponse] = useState<ScaleEstimateResponse | null>(null);
  const [loading, setLoading] = useState(false);
  const [apiError, setApiError] = useState<string | null>(null);

  const [hasAppliedPeak, setHasAppliedPeak] = useState(false);
  const [hasRunCrash, setHasRunCrash] = useState(false);
  const [hasRunDouble, setHasRunDouble] = useState(false);

  const telemetryKey = `${Math.round(state.telemetry.deliveredQps)}-${Math.round(
    state.telemetry.p99LatencyMs,
  )}-${state.telemetry.availabilityPct.toFixed(1)}-${Math.round(state.telemetry.costPerHour)}-${state.nodes.length}-${state.edges.length}`;

  useEffect(() => {
    let cancelled = false;
    const timer = window.setTimeout(async () => {
      setLoading(true);
      try {
        const res = await gameApi.estimateScale({
          input,
          nodes: state.nodes,
          edges: state.edges,
          telemetry: state.telemetry,
          baseline: baseline ?? undefined,
        });
        if (!cancelled) {
          setResponse(res);
          setApiError(null);
        }
      } catch (err) {
        if (!cancelled) {
          setApiError(err instanceof Error ? err.message : 'Unable to reach scale estimator');
        }
      } finally {
        if (!cancelled) setLoading(false);
      }
    }, 140);

    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [input, baseline, telemetryKey]);

  const result = response?.result;
  const appliedPeak = Boolean(result && mixesEqual(state.sandboxTraffic, result.peakTrafficMix));
  const appliedAvg = Boolean(result && mixesEqual(state.sandboxTraffic, result.averageTrafficMix));

  const checklist = useMemo(
    () => [
      { id: 'peak', label: 'Peak Load', done: hasAppliedPeak || appliedPeak },
      { id: 'record', label: 'Baseline', done: baseline !== null },
      { id: 'crash', label: 'Crash Drill', done: hasRunCrash || state.chaosSurvivedCount > 0 },
      { id: 'double', label: '2× Peak', done: hasRunDouble },
    ],
    [hasAppliedPeak, appliedPeak, baseline, hasRunCrash, state.chaosSurvivedCount, hasRunDouble],
  );

  const handleRecordBaseline = () => {
    setBaseline({
      label: result ? `${Math.round(result.peakQps).toLocaleString('en-US')}/s target` : 'Live snapshot',
      peakQps: result?.peakQps ?? state.telemetry.incomingQps,
      deliveredQps: state.telemetry.deliveredQps,
      p99LatencyMs: state.telemetry.p99LatencyMs,
      availabilityPct: state.telemetry.availabilityPct,
      costPerHour: state.telemetry.costPerHour,
      grade: state.telemetry.overallGrade,
    });
  };

  const handleApplyMix = (mode: 'peak' | 'average') => {
    if (!result) return;
    const mix = mode === 'peak' ? result.peakTrafficMix : result.averageTrafficMix;
    onApplyTraffic({ ...mix });
    if (mode === 'peak') setHasAppliedPeak(true);
  };

  const handleCrashDrill = () => {
    if (!baseline) handleRecordBaseline();
    setHasRunCrash(true);
    onTriggerChaos('node_crash');
  };

  const handleDoublePeak = async () => {
    const nextInput: ScaleEstimateInput = {
      ...input,
      dailyUsers: Math.min(20_000_000, input.dailyUsers * 2),
    };
    setInput(nextInput);
    setHasRunDouble(true);
    setHasAppliedPeak(true);
    try {
      const res = await gameApi.estimateScale({
        input: nextInput,
        nodes: state.nodes,
        edges: state.edges,
        telemetry: state.telemetry,
        baseline: baseline ?? undefined,
      });
      setResponse(res);
      if (res.result) {
        onApplyTraffic({ ...res.result.peakTrafficMix });
      }
    } catch {
      // effect will handle retry state
    }
  };

  const updateProfile = (profile: ScaleWorkloadProfile) => {
    setInput((prev) => ({ ...prev, profile }));
  };

  return (
    <section
      aria-label="Onora Clinic Scale Lab"
      className="rail-section-card"
      style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}
    >
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', gap: 8 }}>
        <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
          ONORA CLINIC SCALE LAB
        </span>
        {loading && <span className="onora-mono" style={{ fontSize: 10, color: 'var(--muted)' }}>Calculating…</span>}
      </div>

      {/* 4-Step Graduation Checklist */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 4 }}>
        {checklist.map((step) => (
          <div
            key={step.id}
            style={{
              padding: '4px 6px',
              borderRadius: 'var(--radius-badge)',
              border: `1px solid ${step.done ? 'var(--success)' : 'var(--border)'}`,
              background: step.done ? 'var(--success-soft)' : 'var(--card)',
              font: 'var(--label-xs)',
              textTransform: 'uppercase',
              textAlign: 'center',
              color: step.done ? 'var(--success)' : 'var(--muted)',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 3,
            }}
          >
            {step.done && <IconCheck size={10} />}
            <span>{step.label}</span>
          </div>
        ))}
      </div>

      {/* Mixed Clinic vs Portal & API Only Toggle */}
      <div className="segmented-control" role="group" aria-label="Workload profile">
        <button
          type="button"
          className={`segmented-btn ${input.profile === 'mixed-clinic' ? 'is-active' : ''}`}
          aria-pressed={input.profile === 'mixed-clinic'}
          onClick={() => updateProfile('mixed-clinic')}
        >
          Mixed Clinic
        </button>
        <button
          type="button"
          className={`segmented-btn ${input.profile === 'portal-api' ? 'is-active' : ''}`}
          aria-pressed={input.profile === 'portal-api'}
          onClick={() => updateProfile('portal-api')}
        >
          Portal &amp; API Only
        </button>
      </div>

      {/* Presets */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
        {presets.map((preset) => (
          <button
            key={preset.id}
            type="button"
            className="btn-ghost"
            style={{ padding: '4px 8px', font: 'var(--label-xs)' }}
            title={preset.description}
            onClick={() => setInput({ ...preset.input, profile: input.profile })}
          >
            {preset.label}
          </button>
        ))}
      </div>

      {/* DAU / Req-per-user / Peak / Read-ratio Controls */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 8 }}>
        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          <span className="onora-kicker">DAILY MEMBERS (DAU)</span>
          <input
            type="number"
            className="onora-input onora-mono"
            min={100}
            max={20_000_000}
            step={10000}
            value={input.dailyUsers}
            onChange={(ev) =>
              setInput((prev) => ({ ...prev, dailyUsers: Math.max(100, Number(ev.target.value) || 0) }))
            }
          />
        </label>

        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          <span className="onora-kicker">REQ / USER / DAY</span>
          <input
            type="number"
            className="onora-input onora-mono"
            min={1}
            max={500}
            value={input.requestsPerUserPerDay}
            onChange={(ev) =>
              setInput((prev) => ({
                ...prev,
                requestsPerUserPerDay: Math.max(1, Number(ev.target.value) || 1),
              }))
            }
          />
        </label>

        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          <span className="onora-kicker">PEAK MULTIPLIER</span>
          <input
            type="number"
            className="onora-input onora-mono"
            min={1}
            max={20}
            step={0.5}
            value={input.peakMultiplier}
            onChange={(ev) =>
              setInput((prev) => ({
                ...prev,
                peakMultiplier: Math.max(1, Number(ev.target.value) || 1),
              }))
            }
          />
        </label>

        <label style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
          <span className="onora-kicker">
            READ % ({Math.max(0, 100 - input.readPercent)}% W)
          </span>
          <input
            type="number"
            className="onora-input onora-mono"
            min={10}
            max={99}
            value={input.readPercent}
            onChange={(ev) =>
              setInput((prev) => ({
                ...prev,
                readPercent: Math.min(99, Math.max(10, Number(ev.target.value) || 50)),
              }))
            }
          />
        </label>
      </div>

      {apiError && (
        <div className="calibrated-notice">
          <span>{apiError}</span>
        </div>
      )}

      {response && !response.isValid && response.firstError && (
        <div className="calibrated-notice">
          <span>{response.firstError}</span>
        </div>
      )}

      {/* Computed Demand Summary + Apply */}
      {result && (
        <div
          style={{
            padding: '8px 10px',
            border: '1px solid var(--border)',
            borderRadius: 'var(--radius-control-web)',
            background: 'var(--card)',
            display: 'flex',
            flexDirection: 'column',
            gap: 8,
          }}
        >
          <div style={{ display: 'flex', justifyContent: 'space-between', font: 'var(--mono-s)' }}>
            <span>Avg: {result.averageQpsRounded.toLocaleString('en-US')}/s</span>
            <strong style={{ color: 'var(--accent)' }}>
              Peak: {result.peakQps.toLocaleString('en-US')}/s
            </strong>
          </div>
          <div
            className="onora-mono"
            style={{
              fontSize: 11,
              color: 'var(--muted)',
              display: 'flex',
              flexWrap: 'wrap',
              gap: '4px 8px',
            }}
          >
            <span>Read {Math.round(result.peakTrafficMix.read)}/s</span>
            <span aria-hidden="true">·</span>
            <span>Static/PDF {Math.round(result.peakTrafficMix.static)}/s</span>
            <span aria-hidden="true">·</span>
            <span>Write {Math.round(result.peakTrafficMix.write)}/s</span>
            <span aria-hidden="true">·</span>
            <span>Batch {Math.round(result.peakTrafficMix.freight_truck)}/s</span>
          </div>
          <div style={{ display: 'flex', gap: 6 }}>
            <button
              type="button"
              className={appliedPeak ? 'btn-primary' : 'btn-ghost'}
              style={{ flex: 1, padding: '6px 8px' }}
              onClick={() => handleApplyMix('peak')}
            >
              {appliedPeak ? 'Peak Applied' : 'Apply Peak'}
            </button>
            <button
              type="button"
              className={appliedAvg ? 'btn-primary' : 'btn-ghost'}
              style={{ flex: 1, padding: '6px 8px' }}
              onClick={() => handleApplyMix('average')}
            >
              {appliedAvg ? 'Avg Applied' : 'Apply Avg'}
            </button>
          </div>
        </div>
      )}

      {/* Live Bottleneck Diagnosis */}
      {response?.feedback && (
        <div
          style={{
            padding: '8px 10px',
            borderRadius: 'var(--radius-control-web)',
            border: `1px solid ${
              response.feedback.tone === 'ok'
                ? 'var(--success)'
                : response.feedback.tone === 'warn'
                  ? 'var(--warning)'
                  : response.feedback.tone === 'danger'
                    ? 'var(--danger)'
                    : 'var(--border)'
            }`,
            borderLeftWidth: 3,
            background:
              response.feedback.tone === 'ok'
                ? 'var(--success-soft)'
                : response.feedback.tone === 'warn'
                  ? 'var(--warning-soft)'
                  : response.feedback.tone === 'danger'
                    ? 'var(--danger-soft)'
                    : 'var(--card)',
            font: 'var(--body-s)',
          }}
        >
          <div style={{ fontWeight: 600, color: 'var(--text)' }}>{response.feedback.headline}</div>
          <div style={{ color: 'var(--muted)', marginTop: 2 }}>{response.feedback.action}</div>
        </div>
      )}

      {/* Baseline + Crash + 2x Peak Drills */}
      <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
        <button type="button" className="btn-ghost" onClick={handleRecordBaseline}>
          <IconBookmark size={13} />
          <span>{baseline ? 'Update Baseline' : 'Record Baseline'}</span>
        </button>
        <button type="button" className="btn-ghost" onClick={handleCrashDrill}>
          <IconAlert size={13} />
          <span>Lose a Server</span>
        </button>
        <button type="button" className="btn-primary" onClick={handleDoublePeak}>
          <IconTrendingUp size={13} />
          <span>Apply 2× Peak</span>
        </button>
      </div>

      {/* Baseline Delta Table */}
      {baseline && (
        <div className="onora-table-wrap">
          <table className="onora-table">
            <thead>
              <tr>
                <th>Metric</th>
                <th>Base</th>
                <th>Live</th>
                <th>Delta</th>
              </tr>
            </thead>
            <tbody className="onora-mono" style={{ fontSize: 11 }}>
              {(() => {
                const qpsD = formatDeltaArrow(
                  response?.delta?.deliveredQpsDelta ?? state.telemetry.deliveredQps - baseline.deliveredQps,
                  '/s',
                );
                const p99D = formatDeltaArrow(
                  response?.delta?.p99LatencyMsDelta ?? state.telemetry.p99LatencyMs - baseline.p99LatencyMs,
                  'ms',
                  true,
                );
                const availD = formatDeltaArrow(
                  response?.delta?.availabilityPctDelta ??
                    state.telemetry.availabilityPct - baseline.availabilityPct,
                  '%',
                );
                const costD = formatDeltaArrow(
                  response?.delta?.costPerHourDelta ?? state.telemetry.costPerHour - baseline.costPerHour,
                  '/hr',
                  true,
                );
                return (
                  <>
                    <tr>
                      <td>QPS</td>
                      <td>{Math.round(baseline.deliveredQps)}</td>
                      <td>{Math.round(state.telemetry.deliveredQps)}</td>
                      <td style={{ color: qpsD.color }}>{qpsD.text}</td>
                    </tr>
                    <tr>
                      <td>p99</td>
                      <td>{Math.round(baseline.p99LatencyMs)}ms</td>
                      <td>{Math.round(state.telemetry.p99LatencyMs)}ms</td>
                      <td style={{ color: p99D.color }}>{p99D.text}</td>
                    </tr>
                    <tr>
                      <td>Uptime</td>
                      <td>{baseline.availabilityPct.toFixed(1)}%</td>
                      <td>{state.telemetry.availabilityPct.toFixed(1)}%</td>
                      <td style={{ color: availD.color }}>{availD.text}</td>
                    </tr>
                    <tr>
                      <td>Cost</td>
                      <td>{formatHourlyCost(baseline.costPerHour)}</td>
                      <td>{formatHourlyCost(state.telemetry.costPerHour)}</td>
                      <td style={{ color: costD.color }}>{costD.text}</td>
                    </tr>
                  </>
                );
              })()}
            </tbody>
          </table>
          {response?.delta?.summary && (
            <div style={{ padding: '6px 10px', font: 'var(--body-s)', color: 'var(--muted)' }}>
              <IconZap size={12} style={{ marginRight: 4, verticalAlign: 'middle' }} />
              {response.delta.summary}
            </div>
          )}
        </div>
      )}
    </section>
  );
}

export default ScaleLab;
