import React, { useEffect, useMemo, useState } from 'react';
import type {
  CityNode,
  NodeCatalogEntry,
  NodeConfig,
  NodeEducationEntry,
  NodeHealthStatus,
  NodeKind,
  NumericKnobSpec,
  StackProfile,
} from '../types/game';
import { formatHourlyCost } from '../theme/onoraTokens';
import {
  IconAlert,
  IconCheck,
  IconClose,
  IconLink,
  IconTrash,
  IconUpgrade,
  IconWrench,
} from './Icons';

export interface NodeInspectorProps {
  node: CityNode;
  catalog: NodeCatalogEntry;
  guide?: NodeEducationEntry;
  stackProfile: StackProfile;
  isOverlayMode: boolean;
  onClose: () => void;
  onUpdateConfig: (nodeId: string, patch: Partial<NodeConfig>) => void;
  onUpgradeNode: (nodeId: string) => void;
  onRepairNode: (nodeId: string) => void;
  onWireFromNode: (nodeId: string) => void;
  onDeleteNode: (nodeId: string) => void;
}

const TIER_CAP_MULT: Record<1 | 2 | 3, number> = { 1: 1.0, 2: 1.75, 3: 2.6 };
const TIER_COST_MULT: Record<1 | 2 | 3, number> = { 1: 1.0, 2: 1.6, 3: 2.3 };

const STATUS_LABELS: Record<NodeHealthStatus, { label: string; pillClass: string }> = {
  healthy: { label: 'Healthy', pillClass: 'onora-pill-success' },
  stressed: { label: 'Stressed', pillClass: 'onora-pill-warning' },
  degraded: { label: 'Degraded', pillClass: 'onora-pill-warning' },
  down: { label: 'Down', pillClass: 'onora-pill-danger' },
  repairing: { label: 'Repairing', pillClass: 'onora-pill-accent' },
};

const FALLBACK_KNOBS: Partial<Record<NodeKind, NumericKnobSpec[]>> = {
  gateway: [
    {
      field: 'rateLimitRps',
      label: 'Rate Limit Ceiling',
      unit: 'req/s',
      min: 200,
      max: 2000,
      step: 50,
      defaultValue: 900,
      help: 'Caps maximum throughput accepted by the Auth Gateway before shedding excess probes.',
    },
  ],
  sharded_db: [
    {
      field: 'shardCount',
      label: 'Partition Shard Count',
      unit: 'shards',
      min: 2,
      max: 16,
      step: 1,
      defaultValue: 4,
      help: 'Splits high-write biomarker telemetry across logical shards (increases capacity and hourly spend).',
    },
    {
      field: 'dbPoolSize',
      label: 'Database Connection Pool',
      unit: 'conns',
      min: 10,
      max: 500,
      step: 10,
      defaultValue: 100,
      help: 'Total pgxpool / Citus backend slots available for concurrent queries.',
    },
  ],
  chunker: [
    {
      field: 'chunkFactor',
      label: 'Batch Chunk Factor',
      unit: '× chunks',
      min: 2,
      max: 6,
      step: 1,
      defaultValue: 4,
      help: 'Splits each wearable or lab archive batch into smaller parallel jobs.',
    },
  ],
  app_server: [
    {
      field: 'dbPoolSize',
      label: 'Go sql.DB / pgxpool Size',
      unit: 'conns',
      min: 1,
      max: 100,
      step: 1,
      defaultValue: 25,
      help: 'Max open Postgres connections per Go API instance.',
    },
  ],
  sql_db: [
    {
      field: 'dbPoolSize',
      label: 'Postgres Max Connections',
      unit: 'conns',
      min: 10,
      max: 500,
      step: 10,
      defaultValue: 100,
      help: 'Concurrent backend connection slots on PostgreSQL 16 (Forced RLS).',
    },
  ],
  read_replica: [
    {
      field: 'dbPoolSize',
      label: 'Replica Connection Pool',
      unit: 'conns',
      min: 10,
      max: 500,
      step: 10,
      defaultValue: 100,
      help: 'Read-only connection slots for Care Portal roster and vitality charts.',
    },
  ],
};

function getKnobCallout(
  kind: NodeKind,
  field: NumericKnobSpec['field'],
  value: number,
): { tone: 'ok' | 'warn' | 'info'; text: string } | null {
  if (field === 'dbPoolSize' && kind === 'app_server') {
    if (value === 1) {
      return {
        tone: 'warn',
        text: 'Session-lock deadlock hazard: dbPoolSize = 1 serializes every Go GraphQL resolver onto one connection (0.35× cap, +60ms), mirroring Onora gql/server.go per-tx mutex contention.',
      };
    }
    if (value < 15) {
      return {
        tone: 'warn',
        text: 'Under-provisioned Go pool: concurrent clinic requests queue waiting for a free sql.DB slot.',
      };
    }
    if (value >= 20 && value <= 40) {
      return {
        tone: 'ok',
        text: 'Optimal Go pgxpool sweet spot (20–40): high concurrency with minimal Postgres context switching (+5% capacity bonus).',
      };
    }
    if (value > 50) {
      return {
        tone: 'warn',
        text: 'Over-sized Go pool (>50): excess idle connections pressure Postgres RAM and add tail latency.',
      };
    }
    return {
      tone: 'info',
      text: 'Healthy Go sql.DB pool range. Pair with PgBouncer when scaling beyond 4 Go API replicas.',
    };
  }

  if (field === 'dbPoolSize') {
    if (value < 30) {
      return {
        tone: 'warn',
        text: 'Starved Postgres pool (<30): concurrent Forced RLS queries throttle (0.75× cap, +18ms).',
      };
    }
    if (value >= 80 && value <= 160) {
      return {
        tone: 'ok',
        text: 'Balanced PostgreSQL 16 connection budget (80–160): avoids lock contention while keeping p99 tight (+4% cap).',
      };
    }
    if (value > 200) {
      return {
        tone: 'warn',
        text: 'High backend count (>200): Postgres process scheduling and lock-table contention raise tail latency.',
      };
    }
    return null;
  }

  if (field === 'rateLimitRps') {
    return {
      tone: 'info',
      text: `Gateway caps accepted traffic at ${value} req/s (minimum 50% of base gateway rating) while cheaply blocking credential-stuffing probes.`,
    };
  }

  if (field === 'shardCount') {
    const capDeltaPct = Math.round((value - 4) * 7.5);
    const costDeltaPct = Math.round(Math.min(60, Math.max(0, value - 4) * 4));
    return {
      tone: 'info',
      text: `${value} shards: ${capDeltaPct >= 0 ? `+${capDeltaPct}%` : `${capDeltaPct}%`} capacity vs 4-shard baseline · +${costDeltaPct}% hourly shard overhead.`,
    };
  }

  if (field === 'chunkFactor') {
    return {
      tone: 'info',
      text: `Splits each wearable or lab batch into ${value} parallel biomarker chunks for async Vitality workers.`,
    };
  }

  return null;
}

export function NodeInspector({
  node,
  catalog,
  guide,
  stackProfile,
  isOverlayMode,
  onClose,
  onUpdateConfig,
  onUpgradeNode,
  onRepairNode,
  onWireFromNode,
  onDeleteNode,
}: NodeInspectorProps): React.ReactElement {
  const [tab, setTab] = useState<'modes' | 'overview' | 'guide'>('modes');
  const [confirmDelete, setConfirmDelete] = useState(false);

  useEffect(() => {
    setConfirmDelete(false);
  }, [node.id]);

  const knobs = useMemo<NumericKnobSpec[]>(() => {
    if (guide?.numericKnobs && guide.numericKnobs.length > 0) {
      return guide.numericKnobs;
    }
    return FALLBACK_KNOBS[node.kind] ?? [];
  }, [guide?.numericKnobs, node.kind]);

  const variants = guide?.variants ?? [];
  const configField = guide?.configField;
  const currentVariantValue = configField
    ? String(node.config[configField] ?? guide?.defaultVariant ?? '')
    : '';
  const replicationMode = node.config.replicationMode ?? 'async';
  const service = stackProfile.services[node.kind];
  const statusMeta = STATUS_LABELS[node.status] ?? STATUS_LABELS.healthy;

  const canUpgrade = !node.locked && node.tier < 3;
  const nextTier = (node.tier < 3 ? node.tier + 1 : 3) as 1 | 2 | 3;
  const costMult = service?.costMultiplier ?? 1;
  const currentBaseCost = catalog.costPerHour * TIER_COST_MULT[node.tier] * costMult;
  const nextBaseCost = catalog.costPerHour * TIER_COST_MULT[nextTier] * costMult;
  const currentBaseCap = Math.round(catalog.baseCapacityQps * TIER_CAP_MULT[node.tier]);
  const nextBaseCap = Math.round(catalog.baseCapacityQps * TIER_CAP_MULT[nextTier]);

  const loadPct = Math.min(200, Math.round(node.loadRatio * 100));
  const healthPct = Math.max(0, Math.min(100, Math.round(node.health)));
  const queuePct =
    catalog.maxQueue > 0 ? Math.min(100, Math.round((node.queueDepth / catalog.maxQueue) * 100)) : 0;
  const cacheTotal = node.cacheHits + node.cacheMisses;
  const cacheHitPct = cacheTotal > 0 ? `${((node.cacheHits / cacheTotal) * 100).toFixed(1)}%` : '—';
  const needsRepair = node.status === 'down' || node.status === 'repairing';

  return (
    <aside
      aria-label={`Inspect ${catalog.name}`}
      className={`node-inspector ${isOverlayMode ? 'is-overlay' : ''}`}
    >
      {/* Header */}
      <div
        style={{
          padding: 'var(--space-3) var(--space-4)',
          borderBottom: '1px solid var(--border)',
          display: 'flex',
          alignItems: 'flex-start',
          justifyContent: 'space-between',
          gap: 'var(--space-2)',
        }}
      >
        <div style={{ minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
            <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
              {catalog.shortName} · LV {node.tier}
            </span>
            <span className={`onora-pill ${statusMeta.pillClass}`}>{statusMeta.label}</span>
          </div>
          <h2 className="onora-display-s" style={{ marginTop: 4 }}>
            {node.label || catalog.name}
          </h2>
          {service && (
            <div className="onora-mono" style={{ color: 'var(--muted)', marginTop: 2 }}>
              {service.serviceName}
            </div>
          )}
        </div>

        <button
          type="button"
          className="btn-ghost"
          style={{ padding: '6px 8px' }}
          aria-label="Close inspector"
          onClick={onClose}
        >
          <IconClose size={15} />
        </button>
      </div>

      {/* Tabs */}
      <div className="inspector-tabs" role="tablist" aria-label="Inspector sections">
        {(['modes', 'overview', 'guide'] as const).map((key) => (
          <button
            key={key}
            type="button"
            role="tab"
            aria-selected={tab === key}
            className={`inspector-tab-btn ${tab === key ? 'is-active' : ''}`}
            onClick={() => setTab(key)}
          >
            {key === 'modes' ? 'Modes' : key === 'overview' ? 'Overview' : 'Guide'}
          </button>
        ))}
      </div>

      {/* Tab Body */}
      <div className="inspector-body">
        {tab === 'modes' && (
          <>
            {variants.length > 0 && configField && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  {guide?.variantGroupLabel || 'OPERATING MODE'}
                </div>
                {variants.map((variant) => {
                  const selected = currentVariantValue === variant.value;
                  return (
                    <button
                      key={variant.value}
                      type="button"
                      role="radio"
                      aria-checked={selected}
                      className={`variant-card ${selected ? 'is-selected' : ''}`}
                      onClick={() =>
                        onUpdateConfig(node.id, { [configField]: variant.value } as Partial<NodeConfig>)
                      }
                    >
                      <div
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-between',
                          gap: 8,
                          width: '100%',
                        }}
                      >
                        <span style={{ font: 'var(--ui-m)', color: 'var(--text)' }}>
                          {variant.label}
                        </span>
                        <span className="onora-pill onora-pill-accent">{variant.shortTag}</span>
                      </div>
                      <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--muted)' }}>
                        {variant.summary}
                      </p>
                      <div className="onora-mono" style={{ color: 'var(--text)', fontSize: 11 }}>
                        {variant.simEffect}
                      </div>
                      {selected && (
                        <div
                          style={{
                            marginTop: 4,
                            paddingTop: 6,
                            borderTop: '1px solid var(--border)',
                            display: 'flex',
                            flexDirection: 'column',
                            gap: 4,
                            font: 'var(--body-s)',
                          }}
                        >
                          {variant.pros.length > 0 && (
                            <div>
                              <strong style={{ color: 'var(--success)' }}>Pros: </strong>
                              <span>{variant.pros.join(' · ')}</span>
                            </div>
                          )}
                          {variant.cons.length > 0 && (
                            <div>
                              <strong style={{ color: 'var(--warning)' }}>Cons: </strong>
                              <span>{variant.cons.join(' · ')}</span>
                            </div>
                          )}
                          <div>
                            <strong style={{ color: 'var(--text)' }}>Best for: </strong>
                            <span style={{ color: 'var(--muted)' }}>{variant.bestFor}</span>
                          </div>
                        </div>
                      )}
                    </button>
                  );
                })}
              </div>
            )}

            {/* SQL Replication Mode Segmented Control */}
            {node.kind === 'sql_db' && (
              <div className="knob-card">
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                  <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    REPLICATION MODE
                  </span>
                  <span className="onora-mono" style={{ color: 'var(--muted)' }}>
                    {replicationMode === 'sync' ? '0ms lag · ACID' : '25–65ms lag'}
                  </span>
                </div>
                <div className="segmented-control" role="group" aria-label="SQL replication mode">
                  <button
                    type="button"
                    aria-pressed={replicationMode === 'async'}
                    className={`segmented-btn ${replicationMode === 'async' ? 'is-active' : ''}`}
                    onClick={() => onUpdateConfig(node.id, { replicationMode: 'async' })}
                  >
                    Async
                  </button>
                  <button
                    type="button"
                    aria-pressed={replicationMode === 'sync'}
                    className={`segmented-btn ${replicationMode === 'sync' ? 'is-active' : ''}`}
                    onClick={() => onUpdateConfig(node.id, { replicationMode: 'sync' })}
                  >
                    Sync
                  </button>
                </div>
                <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--muted)' }}>
                  {replicationMode === 'sync'
                    ? 'Synchronous commit adds +12ms write/booking latency and +1.5% durability with zero replication lag.'
                    : 'Asynchronous WAL streaming keeps check-in writes fast with 25–65ms replica lag.'}
                </p>
              </div>
            )}

            {/* Exposed Numeric Knobs (rateLimitRps, shardCount, chunkFactor, dbPoolSize) */}
            {knobs.length > 0 && (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  NUMERIC TUNING KNOBS
                </div>
                {knobs.map((knob) => {
                  const rawValue = node.config[knob.field];
                  const currentValue =
                    typeof rawValue === 'number' && Number.isFinite(rawValue) && rawValue > 0
                      ? rawValue
                      : knob.defaultValue;
                  const inputId = `knob-${node.id}-${knob.field}`;
                  const callout = getKnobCallout(node.kind, knob.field, currentValue);

                  return (
                    <div key={knob.field} className="knob-card">
                      <div
                        style={{
                          display: 'flex',
                          alignItems: 'baseline',
                          justifyContent: 'space-between',
                          gap: 8,
                        }}
                      >
                        <label
                          htmlFor={inputId}
                          style={{ font: 'var(--ui-s)', color: 'var(--text)' }}
                        >
                          {knob.label}
                        </label>
                        <span className="onora-mono" style={{ color: 'var(--accent)', fontWeight: 500 }}>
                          {currentValue} {knob.unit}
                        </span>
                      </div>
                      <input
                        id={inputId}
                        type="range"
                        className="onora-range"
                        min={knob.min}
                        max={knob.max}
                        step={knob.step}
                        value={currentValue}
                        aria-label={knob.label}
                        onChange={(ev) =>
                          onUpdateConfig(node.id, {
                            [knob.field]: Number(ev.target.value),
                          } as Partial<NodeConfig>)
                        }
                      />
                      <div
                        style={{
                          display: 'flex',
                          justifyContent: 'space-between',
                          font: 'var(--mono-s)',
                          fontSize: 11,
                          color: 'var(--muted)',
                        }}
                      >
                        <span>
                          {knob.min} {knob.unit}
                        </span>
                        <span>default {knob.defaultValue}</span>
                        <span>
                          {knob.max} {knob.unit}
                        </span>
                      </div>
                      <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--muted)' }}>
                        {knob.help}
                      </p>
                      {callout && (
                        <div
                          style={{
                            padding: '6px 10px',
                            borderRadius: 'var(--radius-badge)',
                            border: `1px solid ${
                              callout.tone === 'warn'
                                ? 'var(--warning)'
                                : callout.tone === 'ok'
                                  ? 'var(--success)'
                                  : 'var(--border)'
                            }`,
                            background:
                              callout.tone === 'warn'
                                ? 'var(--warning-soft)'
                                : callout.tone === 'ok'
                                  ? 'var(--success-soft)'
                                  : 'var(--card)',
                            font: 'var(--body-s)',
                            color: 'var(--text)',
                            display: 'flex',
                            gap: 6,
                            alignItems: 'flex-start',
                          }}
                        >
                          {callout.tone === 'warn' && (
                            <IconAlert size={14} style={{ color: 'var(--warning)', flex: 'none', marginTop: 2 }} />
                          )}
                          {callout.tone === 'ok' && (
                            <IconCheck size={14} style={{ color: 'var(--success)', flex: 'none', marginTop: 2 }} />
                          )}
                          <span>{callout.text}</span>
                        </div>
                      )}
                    </div>
                  );
                })}
              </div>
            )}

            {variants.length === 0 && node.kind !== 'sql_db' && knobs.length === 0 && (
              <div className="rail-section-card">
                <div className="onora-kicker">AUTOMATIC TIER BEHAVIOR</div>
                <p style={{ margin: '6px 0 0', font: 'var(--body-s)', color: 'var(--muted)' }}>
                  {catalog.name} operates with fixed architecture defaults. Use tier upgrades or
                  horizontal redundancy to expand capacity.
                </p>
              </div>
            )}
          </>
        )}

        {tab === 'overview' && (
          <>
            {needsRepair && (
              <div className="calibrated-notice" style={{ flexDirection: 'column', alignItems: 'stretch' }}>
                <div>
                  <div className="onora-kicker" style={{ color: 'var(--warning)' }}>
                    {node.status === 'down' ? 'NODE OFFLINE' : 'AUTO-RECOVERY IN PROGRESS'}
                  </div>
                  <p style={{ margin: '4px 0 0' }}>
                    Repair progress: {Math.round(node.repairProgress * 100)}%. Trigger manual
                    intervention to restore this node immediately.
                  </p>
                </div>
                <div className="progress-track">
                  <div
                    className="progress-fill"
                    style={{
                      width: `${Math.round(node.repairProgress * 100)}%`,
                      background: 'var(--accent)',
                    }}
                  />
                </div>
              </div>
            )}

            {/* Live Bars: Load / Health / Queue */}
            <div className="rail-section-card" style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <span className="onora-kicker">LIVE LOAD</span>
                  <span className="onora-mono">{loadPct}%</span>
                </div>
                <div className="progress-track">
                  <div
                    className="progress-fill"
                    style={{
                      width: `${Math.min(100, loadPct)}%`,
                      background:
                        loadPct >= 95
                          ? 'var(--danger)'
                          : loadPct >= 65
                            ? 'var(--warning)'
                            : 'var(--success)',
                    }}
                  />
                </div>
              </div>

              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <span className="onora-kicker">HEALTH</span>
                  <span className="onora-mono">{healthPct}%</span>
                </div>
                <div className="progress-track">
                  <div
                    className="progress-fill"
                    style={{
                      width: `${healthPct}%`,
                      background:
                        healthPct < 45
                          ? 'var(--danger)'
                          : healthPct < 75
                            ? 'var(--accent)'
                            : 'var(--success)',
                    }}
                  />
                </div>
              </div>

              <div>
                <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
                  <span className="onora-kicker">QUEUE DEPTH</span>
                  <span className="onora-mono">
                    {Math.round(node.queueDepth)} / {catalog.maxQueue}
                  </span>
                </div>
                <div className="progress-track">
                  <div
                    className="progress-fill"
                    style={{
                      width: `${queuePct}%`,
                      background: queuePct >= 80 ? 'var(--warning)' : 'var(--info)',
                    }}
                  />
                </div>
              </div>
            </div>

            {/* Numeric Telemetry Grid */}
            <div
              style={{
                display: 'grid',
                gridTemplateColumns: 'repeat(2, minmax(0, 1fr))',
                gap: 'var(--space-2)',
              }}
            >
              <div className="rail-section-card">
                <div className="onora-kicker">OFFERED / CAP</div>
                <div className="onora-mono" style={{ marginTop: 4, color: 'var(--text)' }}>
                  {Math.round(node.offeredQps)} / {Math.round(node.effectiveCapQps || currentBaseCap)}/s
                </div>
              </div>
              <div className="rail-section-card">
                <div className="onora-kicker">EFFECTIVE LATENCY</div>
                <div className="onora-mono" style={{ marginTop: 4, color: 'var(--text)' }}>
                  {node.effectiveLatMs > 0 ? `${Math.round(node.effectiveLatMs)}ms` : '—'}
                </div>
              </div>
              <div className="rail-section-card">
                <div className="onora-kicker">HANDLED</div>
                <div className="onora-mono" style={{ marginTop: 4, color: 'var(--success)' }}>
                  {Math.round(node.processedCount).toLocaleString('en-US')}
                </div>
              </div>
              <div className="rail-section-card">
                <div className="onora-kicker">DROPPED</div>
                <div
                  className="onora-mono"
                  style={{
                    marginTop: 4,
                    color: node.droppedCount > 0 ? 'var(--danger)' : 'var(--muted)',
                  }}
                >
                  {Math.round(node.droppedCount).toLocaleString('en-US')}
                </div>
              </div>
              {node.kind === 'cache' && (
                <div className="rail-section-card" style={{ gridColumn: '1 / -1' }}>
                  <div className="onora-kicker">CACHE HIT RATE</div>
                  <div className="onora-mono" style={{ marginTop: 4, color: 'var(--accent)' }}>
                    {cacheHitPct}
                  </div>
                </div>
              )}
              {node.kind === 'gateway' && (
                <div className="rail-section-card" style={{ gridColumn: '1 / -1' }}>
                  <div className="onora-kicker">ABUSE PROBES BLOCKED</div>
                  <div className="onora-mono" style={{ marginTop: 4, color: 'var(--success)' }}>
                    {Math.round(node.blockedCount).toLocaleString('en-US')}
                  </div>
                </div>
              )}
              {node.kind === 'chunker' && (
                <div className="rail-section-card" style={{ gridColumn: '1 / -1' }}>
                  <div className="onora-kicker">BIOMARKER CHUNKS CREATED</div>
                  <div className="onora-mono" style={{ marginTop: 4, color: 'var(--accent)' }}>
                    {Math.round(node.chunksCreated).toLocaleString('en-US')}
                  </div>
                </div>
              )}
            </div>
          </>
        )}

        {tab === 'guide' && (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
            <div className="rail-section-card">
              <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                PLAIN EXPLANATION
              </div>
              <p style={{ margin: '6px 0 0', font: 'var(--body-s)', color: 'var(--text)' }}>
                {guide?.whatIsIt || catalog.description}
              </p>
              {guide?.whenToUse && (
                <p style={{ margin: '8px 0 0', font: 'var(--body-s)', color: 'var(--muted)' }}>
                  <strong style={{ color: 'var(--text)' }}>When to place: </strong>
                  {guide.whenToUse}
                </p>
              )}
            </div>

            {catalog.onoraAnchor && (
              <div className="rail-section-card">
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  ONORA GO + REACT ANCHOR
                </div>
                <p style={{ margin: '6px 0 0', font: 'var(--body-s)', color: 'var(--text)' }}>
                  {catalog.onoraAnchor}
                </p>
              </div>
            )}

            <div className="rail-section-card">
              <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                SCALING RULE &amp; CAP LIMIT
              </div>
              <p style={{ margin: '6px 0 0', font: 'var(--body-s)', color: 'var(--text)' }}>
                {guide?.scalingRule || 'Scale horizontally before hitting saturation.'}
              </p>
              <div className="onora-mono" style={{ marginTop: 6, color: 'var(--muted)' }}>
                Cap: {guide?.maxCount ?? 4} instances · Sweet spot: {guide?.sweetSpot || '1–2'}
              </div>
            </div>

            {catalog.ddiaConcept && (
              <div className="rail-section-card">
                <div className="onora-kicker">DDIA CONCEPT</div>
                <p style={{ margin: '6px 0 0', font: 'var(--body-s)', color: 'var(--muted)' }}>
                  {catalog.ddiaConcept}
                </p>
              </div>
            )}

            {service?.staffNote && (
              <div className="rail-section-card">
                <div className="onora-kicker">STACK STAFF NOTE · {stackProfile.shortName}</div>
                <p style={{ margin: '6px 0 0', font: 'var(--body-s)', color: 'var(--muted)' }}>
                  {service.staffNote}
                </p>
              </div>
            )}
          </div>
        )}
      </div>

      {/* Footer Actions */}
      <div className="inspector-footer">
        {needsRepair && (
          <button
            type="button"
            className="btn-primary"
            onClick={() => onRepairNode(node.id)}
          >
            <IconWrench size={14} />
            <span>Repair Now</span>
          </button>
        )}

        {canUpgrade && (
          <button
            type="button"
            className="btn-primary"
            onClick={() => onUpgradeNode(node.id)}
          >
            <IconUpgrade size={14} />
            <span>
              Upgrade Lv {node.tier} → {nextTier} (+{nextBaseCap - currentBaseCap}/s ·{' '}
              {formatHourlyCost(nextBaseCost - currentBaseCost)})
            </span>
          </button>
        )}

        <div style={{ display: 'flex', gap: 'var(--space-2)' }}>
          {node.kind !== 'monitor' && (
            <button
              type="button"
              className="btn-ghost"
              style={{ flex: 1 }}
              onClick={() => onWireFromNode(node.id)}
            >
              <IconLink size={14} />
              <span>Wire From Here</span>
            </button>
          )}

          {!confirmDelete ? (
            <button
              type="button"
              className="btn-ghost"
              disabled={Boolean(node.locked)}
              title={node.locked ? 'Locked traffic sources cannot be deleted' : 'Delete component'}
              onClick={() => setConfirmDelete(true)}
            >
              <IconTrash size={14} />
              <span>Delete</span>
            </button>
          ) : null}
        </div>

        {confirmDelete && !node.locked && (
          <div className="confirm-destructive">
            <span>Remove {node.label || catalog.name} and its wires?</span>
            <div style={{ display: 'flex', gap: 'var(--space-2)' }}>
              <button
                type="button"
                className="btn-ghost"
                onClick={() => setConfirmDelete(false)}
              >
                Cancel
              </button>
              <button
                type="button"
                className="btn-danger-solid"
                onClick={() => {
                  setConfirmDelete(false);
                  onDeleteNode(node.id);
                }}
              >
                Confirm Delete
              </button>
            </div>
          </div>
        )}
      </div>
    </aside>
  );
}

export default NodeInspector;
