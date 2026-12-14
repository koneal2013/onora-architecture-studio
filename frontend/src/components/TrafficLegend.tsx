import React, { useMemo, useState } from 'react';
import type {
  MissionDefinition,
  PacketKind,
  PacketSpecMeta,
  ThemeMode,
  TrafficMix,
} from '../types/game';
import { resolveOnoraColor } from '../theme/onoraTokens';
import { IconChevronDown, IconChevronUp } from './Icons';

export interface TrafficLegendProps {
  mission: MissionDefinition;
  traffic: TrafficMix;
  packetSpecs: Record<PacketKind, PacketSpecMeta>;
  theme: ThemeMode;
  activeChunkQps?: number;
}

const ORDERED_KINDS: PacketKind[] = [
  'read',
  'write',
  'static',
  'freight_truck',
  'chunk',
  'realtime',
  'celebrity',
  'payment',
  'attack',
];

function PacketGlyph({ kind, color }: { kind: PacketKind; color: string }): React.ReactElement {
  return (
    <svg width={18} height={14} viewBox="0 0 18 14" aria-hidden="true" style={{ flex: 'none' }}>
      {kind === 'read' && <rect x="4" y="3" width="8" height="8" rx="1.5" fill={color} />}
      {kind === 'write' && <polygon points="9,2 14,7 9,12 4,7" fill={color} />}
      {kind === 'static' && <circle cx="9" cy="7" r="4.5" fill={color} />}
      {kind === 'freight_truck' && (
        <>
          <rect x="1.5" y="3.5" width="3.5" height="7" rx="0.8" fill={color} />
          <rect x="6" y="3.5" width="3.5" height="7" rx="0.8" fill={color} />
          <rect x="10.5" y="3.5" width="3.5" height="7" rx="0.8" fill={color} />
        </>
      )}
      {kind === 'chunk' && (
        <>
          <rect x="3" y="4" width="4.5" height="6" rx="1" fill={color} />
          <rect x="9.5" y="4" width="4.5" height="6" rx="1" fill={color} />
        </>
      )}
      {kind === 'realtime' && (
        <>
          <circle cx="9" cy="7" r="2.5" fill={color} />
          <circle cx="9" cy="7" r="5.5" fill="none" stroke={color} strokeWidth="1.4" />
        </>
      )}
      {kind === 'celebrity' && (
        <polygon points="9,1.5 11,5.2 15,5.8 12,8.5 12.8,12.5 9,10.5 5.2,12.5 6,8.5 3,5.8 7,5.2" fill={color} />
      )}
      {kind === 'payment' && (
        <path d="M9 1.8 14 4v3.4c0 2.7-2 4.6-5 5.6-3-1-5-2.9-5-5.6V4l5-2.2z" fill={color} />
      )}
      {kind === 'attack' && (
        <polygon points="9,1.5 14.5,12 3.5,12" fill="none" stroke={color} strokeWidth="1.8" />
      )}
    </svg>
  );
}

export function TrafficLegend({
  mission,
  traffic,
  packetSpecs,
  theme,
  activeChunkQps = 0,
}: TrafficLegendProps): React.ReactElement | null {
  const [expanded, setExpanded] = useState(true);

  const activeItems = useMemo(() => {
    return ORDERED_KINDS.map((kind) => {
      const qps =
        kind === 'chunk'
          ? Math.round(activeChunkQps)
          : Math.round(traffic[kind as keyof TrafficMix] ?? 0);
      return { kind, qps, spec: packetSpecs[kind] };
    }).filter((item) => item.spec && item.qps > 0);
  }, [traffic, packetSpecs, activeChunkQps]);

  // Auto-hide on simple beginner lessons L1-L3 when <= 2 packet kinds active
  const isSimpleEarlyLesson = mission.order <= 3 && mission.act === 'foundations';
  if (isSimpleEarlyLesson && activeItems.length <= 2) {
    return null;
  }

  if (activeItems.length === 0) {
    return null;
  }

  return (
    <section className="traffic-legend onora-floating" aria-label="Traffic legend">
      <button
        type="button"
        onClick={() => setExpanded((prev) => !prev)}
        aria-expanded={expanded}
        style={{
          width: '100%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 'var(--space-2)',
          padding: '8px 12px',
          background: 'transparent',
          border: 0,
          color: 'var(--text)',
        }}
      >
        <span className="onora-kicker" style={{ color: 'var(--text)' }}>
          TRAFFIC MIX · {activeItems.length}
        </span>
        {expanded ? <IconChevronUp size={14} /> : <IconChevronDown size={14} />}
      </button>

      {expanded && (
        <div
          style={{
            padding: '0 12px 10px',
            borderTop: '1px solid var(--border)',
            paddingTop: 6,
          }}
        >
          {activeItems.map(({ kind, qps, spec }) => {
            const color = resolveOnoraColor(spec.colorToken, theme);
            return (
              <div key={kind} className="traffic-legend-row" title={spec.description}>
                <span style={{ display: 'inline-flex', alignItems: 'center', gap: 6, minWidth: 0 }}>
                  <PacketGlyph kind={kind} color={color} />
                  <span
                    style={{
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                      color: 'var(--text)',
                    }}
                  >
                    {spec.shortLabel || spec.label}
                  </span>
                </span>
                <span className="onora-mono" style={{ color: 'var(--muted)', flex: 'none' }}>
                  {qps}/s
                </span>
              </div>
            );
          })}
        </div>
      )}
    </section>
  );
}

export default TrafficLegend;
