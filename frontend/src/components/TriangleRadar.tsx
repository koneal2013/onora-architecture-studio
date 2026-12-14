import React, { useState } from 'react';
import type { CityNode, NodeCatalogEntry, NodeKind, SimulationState, ThemeMode } from '../types/game';
import { statusTokens, themes, vitalityBand } from '../theme/onoraTokens';
import { IconAlert, IconChevronDown, IconChevronUp, IconClose } from './Icons';

export interface TriangleRadarProps {
  state: SimulationState;
  nodeCatalog: Record<NodeKind, NodeCatalogEntry>;
  theme: ThemeMode;
  onSelectNode: (nodeId: string) => void;
  onClose: () => void;
}

function buildRadarPolygon(scores: [number, number, number, number], cx: number, cy: number, radius: number): string {
  // Top (Availability), Right (Reliability), Bottom (Scalability), Left (Maintainability)
  const angles = [-Math.PI / 2, 0, Math.PI / 2, Math.PI];
  return scores
    .map((score, idx) => {
      const r = (Math.max(5, Math.min(100, score)) / 100) * radius;
      const x = cx + Math.cos(angles[idx]) * r;
      const y = cy + Math.sin(angles[idx]) * r;
      return `${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');
}

function buildSparklinePath(values: number[], width: number, height: number, maxVal: number): string {
  if (values.length < 2) return '';
  const safeMax = Math.max(1, maxVal);
  return values
    .map((val, idx) => {
      const x = (idx / (values.length - 1)) * width;
      const y = height - (Math.max(0, val) / safeMax) * (height - 8) - 4;
      return `${idx === 0 ? 'M' : 'L'}${x.toFixed(1)},${y.toFixed(1)}`;
    })
    .join(' ');
}

export function TriangleRadar({
  state,
  nodeCatalog,
  theme,
  onSelectNode,
  onClose,
}: TriangleRadarProps): React.ReactElement {
  const [compact, setCompact] = useState(false);
  const t = state.telemetry;
  const palette = themes[theme];
  const st = statusTokens[theme];

  const pillars: Array<{ label: string; score: number }> = [
    { label: 'Availability', score: Math.round(t.availabilityScore) },
    { label: 'Reliability', score: Math.round(t.reliabilityScore) },
    { label: 'Scalability', score: Math.round(t.scalabilityScore) },
    { label: 'Maintainability', score: Math.round(t.maintainabilityScore) },
  ];

  const avgScore = Math.round(
    (t.availabilityScore + t.reliabilityScore + t.scalabilityScore + t.maintainabilityScore) / 4,
  );
  const gradeBand = vitalityBand(avgScore);
  const gradePillClass =
    gradeBand === 'success'
      ? 'onora-pill-success'
      : gradeBand === 'accent'
        ? 'onora-pill-accent'
        : 'onora-pill-danger';

  const history = t.history.slice(-40);
  const qpsSeries = history.map((pt) => pt.qps);
  const p99Series = history.map((pt) => pt.p99Ms);
  // Add distinct Y-axis headroom so steady-state QPS and p99 curves remain visually separated
  const maxQps = Math.max(10, ...qpsSeries) * 1.25;
  const maxP99 = Math.max(50, ...p99Series) * 1.65;

  const spofNodes: CityNode[] = t.spofNodes
    .map((id) => state.nodes.find((n) => n.id === id))
    .filter((n): n is CityNode => Boolean(n));

  return (
    <section
      aria-label="DDIA System Health Radar"
      className="floating-overlay-right onora-floating onora-enter"
    >
      {/* Header */}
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
          <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
            DDIA HEALTH RADAR
          </span>
          <span className={`onora-pill ${gradePillClass}`}>Grade {t.overallGrade}</span>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
          <button
            type="button"
            className="btn-ghost"
            style={{ padding: '4px 6px' }}
            aria-label={compact ? 'Expand health radar' : 'Collapse health radar'}
            onClick={() => setCompact((v) => !v)}
          >
            {compact ? <IconChevronDown size={14} /> : <IconChevronUp size={14} />}
          </button>
          <button
            type="button"
            className="btn-ghost"
            style={{ padding: '4px 6px' }}
            aria-label="Close health radar"
            onClick={onClose}
          >
            <IconClose size={14} />
          </button>
        </div>
      </div>

      <div className="floating-overlay-scroll">
        {/* CAP / PACELC Posture Badge */}
        <div
          style={{
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'space-between',
            gap: 8,
            padding: '6px 10px',
            background: 'var(--bg)',
            border: '1px solid var(--border)',
            borderRadius: 'var(--radius-control-web)',
          }}
        >
          <span className="onora-kicker">CAP / PACELC</span>
          <span className="onora-mono" style={{ color: 'var(--text)' }}>
            {t.consistencyPosture}
          </span>
        </div>

        {!compact && (
          <>
            {/* 4-Pillar SVG Radar */}
            <div style={{ display: 'flex', justifyContent: 'center' }}>
              <svg
                width="100%"
                height={180}
                viewBox="0 0 268 180"
                style={{ maxWidth: 268 }}
                role="img"
                aria-label="Four DDIA pillars radar chart"
              >
                {[0.25, 0.5, 0.75, 1].map((ring) => (
                  <polygon
                    key={ring}
                    points={buildRadarPolygon([ring * 100, ring * 100, ring * 100, ring * 100], 134, 90, 54)}
                    fill="none"
                    stroke={palette.border}
                    strokeWidth={1}
                  />
                ))}
                <line x1={134} y1={36} x2={134} y2={144} stroke={palette.border} strokeWidth={1} />
                <line x1={80} y1={90} x2={188} y2={90} stroke={palette.border} strokeWidth={1} />
                <polygon
                  points={buildRadarPolygon(
                    [t.availabilityScore, t.reliabilityScore, t.scalabilityScore, t.maintainabilityScore],
                    134,
                    90,
                    54,
                  )}
                  fill={palette.accentSoft}
                  stroke={palette.accent}
                  strokeWidth={2}
                />
                <text x={134} y={22} textAnchor="middle" fill={palette.muted} fontSize={9.5} fontWeight={700}>
                  AVAIL {Math.round(t.availabilityScore)}
                </text>
                <text x={196} y={93} textAnchor="start" fill={palette.muted} fontSize={9.5} fontWeight={700}>
                  REL {Math.round(t.reliabilityScore)}
                </text>
                <text x={134} y={168} textAnchor="middle" fill={palette.muted} fontSize={9.5} fontWeight={700}>
                  SCALE {Math.round(t.scalabilityScore)}
                </text>
                <text x={72} y={93} textAnchor="end" fill={palette.muted} fontSize={9.5} fontWeight={700}>
                  MAINT {Math.round(t.maintainabilityScore)}
                </text>
              </svg>
            </div>

            {/* Pillar Numeric Summary */}
            <div style={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 6 }}>
              {pillars.map((p) => (
                <div
                  key={p.label}
                  style={{
                    padding: '6px 8px',
                    borderRadius: 'var(--radius-badge)',
                    border: '1px solid var(--border)',
                    background: 'var(--bg)',
                    display: 'flex',
                    justifyContent: 'space-between',
                    alignItems: 'baseline',
                  }}
                >
                  <span className="onora-kicker">{p.label}</span>
                  <span className="onora-mono" style={{ color: 'var(--text)' }}>
                    {p.score}
                  </span>
                </div>
              ))}
            </div>

            {/* 40-Second Dual-Series Sparkline (QPS = Gold accent, p99 = Rose-Gold accent2) */}
            <div
              style={{
                padding: '8px 10px',
                border: '1px solid var(--border)',
                borderRadius: 'var(--radius-control-web)',
                background: 'var(--bg)',
              }}
            >
              <div
                style={{
                  display: 'flex',
                  justifyContent: 'space-between',
                  alignItems: 'center',
                  marginBottom: 6,
                }}
              >
                <span className="onora-kicker">40S SPARKLINE</span>
                <span className="onora-mono" style={{ fontSize: 11 }}>
                  <span style={{ color: palette.accent }}>QPS {Math.round(t.deliveredQps)}</span>
                  {' · '}
                  <span style={{ color: palette.accent2 }}>p99 {Math.round(t.p99LatencyMs)}ms</span>
                </span>
              </div>
              {history.length >= 2 ? (
                <svg width="100%" height={56} viewBox="0 0 280 56" preserveAspectRatio="none" aria-label="QPS and p99 latency sparkline">
                  <path
                    d={buildSparklinePath(qpsSeries, 280, 56, maxQps)}
                    fill="none"
                    stroke={palette.accent}
                    strokeWidth={1.8}
                  />
                  <path
                    d={buildSparklinePath(p99Series, 280, 56, maxP99)}
                    fill="none"
                    stroke={palette.accent2}
                    strokeWidth={1.6}
                    strokeDasharray="4 2"
                  />
                </svg>
              ) : (
                <div className="onora-body-s" style={{ textAlign: 'center', padding: '12px 0' }}>
                  Collecting live samples…
                </div>
              )}
            </div>
          </>
        )}

        {/* SPOF Warnings */}
        {spofNodes.length > 0 ? (
          <div
            style={{
              padding: '8px 10px',
              borderRadius: 'var(--radius-control-web)',
              border: `1px solid ${st.warning}`,
              background: st.warningSoft,
              display: 'flex',
              flexDirection: 'column',
              gap: 6,
            }}
          >
            <div
              className="onora-kicker"
              style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: st.warning }}
            >
              <IconAlert size={13} />
              <span>SINGLE POINTS OF FAILURE ({spofNodes.length})</span>
            </div>
            <div style={{ display: 'flex', flexWrap: 'wrap', gap: 6 }}>
              {spofNodes.map((node) => (
                <button
                  key={node.id}
                  type="button"
                  className="btn-ghost"
                  style={{ padding: '4px 8px', font: 'var(--mono-s)' }}
                  onClick={() => onSelectNode(node.id)}
                >
                  {node.label || nodeCatalog[node.kind]?.name || node.kind}
                </button>
              ))}
            </div>
          </div>
        ) : (
          <div className="onora-body-s" style={{ color: 'var(--success)' }}>
            No active single points of failure detected.
          </div>
        )}
      </div>
    </section>
  );
}

export default TriangleRadar;
