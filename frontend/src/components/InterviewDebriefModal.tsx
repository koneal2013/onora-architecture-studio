import React, { useEffect, useState } from 'react';
import type {
  BlueprintEdgeSpec,
  BlueprintNodeSpec,
  EvaluateResponse,
  InterviewPracticeDrill,
  MissionDefinition,
  SimulationState,
  StackProfileId,
} from '../types/game';
import { gameApi } from '../engine/apiClient';
import { formatCurrencyWhole, formatHourlyCost, vitalityBand } from '../theme/onoraTokens';
import {
  IconAlert,
  IconCheck,
  IconClose,
  IconCopy,
  IconRefresh,
  IconShield,
} from './Icons';
import { InterviewPracticeCard } from './InterviewPracticeCard';

export interface InterviewDebriefModalProps {
  mission: MissionDefinition;
  state: SimulationState;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  drill?: InterviewPracticeDrill;
  inSolution: boolean;
  onSwitchStack: (stackId: StackProfileId) => void;
  onClose: () => void;
}

function formatCompact(value: number): string {
  if (!Number.isFinite(value)) return '—';
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`;
  if (value >= 1_000) return `${(value / 1_000).toFixed(1)}k`;
  return String(Math.round(value));
}

function formatStorageGb(gb: number): string {
  if (!Number.isFinite(gb) || gb < 0) return '—';
  if (gb >= 1_000_000) {
    return `${(gb / 1_000_000).toLocaleString('en-US', { maximumFractionDigits: 2 })} PB`;
  }
  if (gb >= 1_000) {
    return `${(gb / 1_000).toLocaleString('en-US', { maximumFractionDigits: 1 })} TB`;
  }
  return `${gb.toLocaleString('en-US', { maximumFractionDigits: 1 })} GB`;
}

export function InterviewDebriefModal({
  mission,
  state,
  nodes,
  edges,
  drill,
  inSolution,
  onSwitchStack,
  onClose,
}: InterviewDebriefModalProps): React.ReactElement {
  const [evaluation, setEvaluation] = useState<EvaluateResponse | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);
  const [retryCount, setRetryCount] = useState(0);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);

    gameApi
      .evaluate({
        missionId: mission.id,
        stackProfile: state.stackProfile,
        nodes,
        edges,
        sandboxTraffic: state.sandboxTraffic,
        chaosSurvivedCount: state.chaosSurvivedCount,
        activeChaos: state.activeChaos,
      })
      .then((res) => {
        if (!cancelled) {
          setEvaluation(res);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Unable to evaluate architecture debrief');
          setLoading(false);
        }
      });

    return () => {
      cancelled = true;
    };
  }, [
    mission.id,
    state.stackProfile,
    nodes,
    edges,
    state.sandboxTraffic,
    state.chaosSurvivedCount,
    state.activeChaos,
    retryCount,
  ]);

  const debrief = evaluation?.debrief;
  const telemetry = evaluation?.state.telemetry ?? state.telemetry;

  const handleCopyMarkdown = async () => {
    if (!debrief?.markdownSummary) return;
    try {
      await navigator.clipboard.writeText(debrief.markdownSummary);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 1800);
    } catch {
      // clipboard unavailable
    }
  };

  const pillars = [
    { label: 'Availability', score: Math.round(telemetry.availabilityScore) },
    { label: 'Reliability', score: Math.round(telemetry.reliabilityScore) },
    { label: 'Scalability', score: Math.round(telemetry.scalabilityScore) },
    { label: 'Maintainability', score: Math.round(telemetry.maintainabilityScore) },
  ];

  return (
    <div
      className="studio-scrim"
      role="dialog"
      aria-modal="true"
      aria-label="Architecture Debrief and Interview Practice"
      onClick={(ev) => {
        if (ev.target === ev.currentTarget) onClose();
      }}
    >
      <div className="studio-modal onora-enter">
        <div className="modal-header">
          <div>
            <div className="onora-kicker" style={{ color: 'var(--header-accent)' }}>
              ARCHITECTURE DEBRIEF · {mission.code} · {mission.title}
            </div>
            <h2 className="onora-display-m" style={{ color: 'var(--header-text)', marginTop: 4 }}>
              DDIA Scorecard &amp; Staff Interview Practice
            </h2>
          </div>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            {debrief && (
              <button type="button" className="btn-header btn-header-accent" onClick={handleCopyMarkdown}>
                {copied ? <IconCheck size={14} /> : <IconCopy size={14} />}
                <span>{copied ? 'Copied Markdown' : 'Copy Markdown Summary'}</span>
              </button>
            )}
            <button type="button" className="btn-header" aria-label="Close debrief" onClick={onClose}>
              <IconClose size={16} />
            </button>
          </div>
        </div>

        <div className="modal-body">
          {error && (
            <div className="calibrated-notice">
              <span>{error}</span>
              <button
                type="button"
                className="btn-primary"
                onClick={() => setRetryCount((c) => c + 1)}
              >
                <IconRefresh size={13} />
                <span>Retry</span>
              </button>
            </div>
          )}

          {loading && !debrief && (
            <div className="onora-card" style={{ padding: 'var(--space-6)', textAlign: 'center' }}>
              <span className="onora-kicker">EVALUATING TOPOLOGY WITH GO ENGINE…</span>
            </div>
          )}

          {debrief && (
            <>
              {/* Grade & Verdict Banner */}
              <div
                className="onora-card"
                style={{
                  padding: 'var(--space-4) var(--space-5)',
                  borderLeft: '4px solid var(--accent)',
                  display: 'flex',
                  flexWrap: 'wrap',
                  alignItems: 'center',
                  justifyContent: 'space-between',
                  gap: 'var(--space-4)',
                }}
              >
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    gap: 'var(--space-4)',
                    flex: '1 1 360px',
                    minWidth: 0,
                  }}
                >
                  <div
                    style={{
                      width: 64,
                      height: 64,
                      borderRadius: 'var(--radius-surface-web)',
                      background: 'var(--header-bg)',
                      color: 'var(--header-accent)',
                      border: '1px solid var(--header-accent-line)',
                      display: 'inline-flex',
                      alignItems: 'center',
                      justifyContent: 'center',
                      font: 'var(--value-xl)',
                      flex: 'none',
                    }}
                  >
                    {debrief.overallGrade}
                  </div>
                  <div style={{ minWidth: 0, flex: 1 }}>
                    <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                      OVERALL ARCHITECTURE VERDICT · {debrief.posture}
                    </div>
                    <h3 className="onora-display-s" style={{ marginTop: 4 }}>
                      {debrief.verdict}
                    </h3>
                    <p className="onora-body-s" style={{ margin: '4px 0 0' }}>
                      {debrief.postureSummary}
                    </p>
                  </div>
                </div>

                <div
                  className="onora-mono"
                  style={{ textAlign: 'right', color: 'var(--muted)', flex: 'none', whiteSpace: 'nowrap' }}
                >
                  <div>Uptime: {telemetry.availabilityPct.toFixed(1)}%</div>
                  <div>p99: {Math.round(telemetry.p99LatencyMs)}ms</div>
                  <div>Spend: {formatHourlyCost(telemetry.costPerHour)}</div>
                </div>
              </div>

              {/* DDIA 4-Pillar Scorecard */}
              <div
                style={{
                  display: 'grid',
                  gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))',
                  gap: 'var(--space-3)',
                }}
              >
                {pillars.map((pillar) => {
                  const band = vitalityBand(pillar.score);
                  const barColor =
                    band === 'success'
                      ? 'var(--success)'
                      : band === 'accent'
                        ? 'var(--accent)'
                        : 'var(--danger)';
                  return (
                    <div key={pillar.label} className="onora-card" style={{ padding: 'var(--space-3) var(--space-4)' }}>
                      <div className="onora-kicker">{pillar.label}</div>
                      <div className="onora-value-l" style={{ marginTop: 4, color: barColor }}>
                        {pillar.score}
                      </div>
                      <div className="progress-track" style={{ marginTop: 8 }}>
                        <div
                          className="progress-fill"
                          style={{ width: `${pillar.score}%`, background: barColor }}
                        />
                      </div>
                    </div>
                  );
                })}
              </div>

              {/* Back-of-the-Envelope 3x Capacity & Unit Cost */}
              <section>
                <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                  BACK-OF-THE-ENVELOPE 3× HEADROOM &amp; UNIT ECONOMICS
                </div>
                <div
                  style={{
                    display: 'grid',
                    gridTemplateColumns: 'repeat(auto-fit, minmax(170px, 1fr))',
                    gap: 'var(--space-3)',
                  }}
                >
                  <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                    <div className="onora-kicker">DAILY REQUESTS</div>
                    <div className="onora-value-m" style={{ marginTop: 4 }}>
                      {formatCompact(debrief.capacityMath.dailyRequests)}
                    </div>
                  </div>
                  <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                    <div className="onora-kicker">3× PEAK HEADROOM</div>
                    <div className="onora-value-m" style={{ marginTop: 4 }}>
                      {Math.round(debrief.capacityMath.headroom3xPeakQps).toLocaleString('en-US')}/s
                    </div>
                  </div>
                  <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                    <div className="onora-kicker">EST. ANNUAL STORAGE</div>
                    <div className="onora-value-m" style={{ marginTop: 4 }}>
                      {formatStorageGb(debrief.capacityMath.annualStorageGb)}
                    </div>
                  </div>
                  <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                    <div className="onora-kicker">COST / 1M REQS</div>
                    <div className="onora-value-m" style={{ marginTop: 4 }}>
                      ${debrief.capacityMath.costPerMillionReqs.toFixed(2)}
                    </div>
                  </div>
                  <div className="onora-card" style={{ padding: 'var(--space-3)' }}>
                    <div className="onora-kicker">MONTHLY INFRA</div>
                    <div className="onora-value-m" style={{ marginTop: 4 }}>
                      {formatCurrencyWhole(debrief.capacityMath.monthlyInfraCost)}
                    </div>
                  </div>
                </div>
              </section>

              {/* SPOF Audit */}
              <section>
                <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                  SINGLE POINT OF FAILURE AUDIT
                </div>
                {debrief.spofFindings.length === 0 ? (
                  <div
                    className="onora-card"
                    style={{
                      padding: 'var(--space-3) var(--space-4)',
                      borderLeft: '3px solid var(--success)',
                      display: 'flex',
                      alignItems: 'center',
                      gap: 10,
                    }}
                  >
                    <IconShield size={18} style={{ color: 'var(--success)' }} />
                    <span className="onora-body-s" style={{ color: 'var(--text)' }}>
                      Zero single points of failure carrying &gt;30% of legitimate clinic traffic.
                    </span>
                  </div>
                ) : (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
                    {debrief.spofFindings.map((spof) => (
                      <div
                        key={spof.nodeId}
                        className="onora-card"
                        style={{
                          padding: 'var(--space-3) var(--space-4)',
                          borderLeft: '3px solid var(--warning)',
                          display: 'flex',
                          gap: 10,
                          alignItems: 'flex-start',
                        }}
                      >
                        <IconAlert size={16} style={{ color: 'var(--warning)', marginTop: 2, flex: 'none' }} />
                        <div>
                          <div style={{ font: 'var(--ui-m)', color: 'var(--text)' }}>{spof.nodeLabel}</div>
                          <p className="onora-body-s" style={{ margin: '2px 0 0', color: 'var(--text)' }}>
                            {spof.remediation}
                          </p>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </section>

              {/* Key Findings */}
              {debrief.keyFindings.length > 0 && (
                <section>
                  <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                    KEY DIAGNOSTIC FINDINGS
                  </div>
                  <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))', gap: 'var(--space-3)' }}>
                    {debrief.keyFindings.map((finding) => (
                      <div
                        key={finding.title}
                        className="onora-card"
                        style={{
                          padding: 'var(--space-3) var(--space-4)',
                          borderLeft: `3px solid ${
                            finding.tone === 'ok'
                              ? 'var(--success)'
                              : finding.tone === 'warn'
                                ? 'var(--warning)'
                                : finding.tone === 'danger'
                                  ? 'var(--danger)'
                                  : 'var(--info)'
                          }`,
                        }}
                      >
                        <div style={{ font: 'var(--ui-m)', color: 'var(--text)' }}>{finding.title}</div>
                        <p className="onora-body-s" style={{ margin: '4px 0 0' }}>
                          {finding.summary}
                        </p>
                      </div>
                    ))}
                  </div>
                </section>
              )}

              {/* Think-Before-Reveal Interview Practice Drill */}
              {drill && <InterviewPracticeCard drill={drill} />}

              {/* Expandable Staff Go / React Interview Probes */}
              {mission.staffProbes.length > 0 && (
                <section>
                  <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                    STAFF GO &amp; REACT INTERVIEW PROBES
                  </div>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
                    {mission.staffProbes.map((probe) => (
                      <details key={probe.question} className="rail-details">
                        <summary>
                          <span style={{ textTransform: 'none', font: 'var(--ui-m)' }}>{probe.question}</span>
                          <span className="onora-pill onora-pill-accent">{probe.ddiaTag}</span>
                        </summary>
                        <div className="rail-details-body">
                          <p className="onora-body-s" style={{ margin: 0, color: 'var(--text)' }}>
                            {probe.staffAnswer}
                          </p>
                        </div>
                      </details>
                    ))}
                  </div>
                </section>
              )}

              {/* 5-Stack Cost & Latency Comparison Matrix */}
              {debrief.stackComparisons.length > 0 && (
                <section>
                  <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                    5-STACK COST &amp; LATENCY MATRIX (UNIFIED GO COST ENGINE)
                  </div>
                  <div className="onora-table-wrap">
                    <table className="onora-table">
                      <thead>
                        <tr>
                          <th>Stack Profile</th>
                          <th>Hourly</th>
                          <th>Monthly</th>
                          <th>Est. p99</th>
                          <th>Delta vs Active</th>
                          <th>Key Services</th>
                          <th>Action</th>
                        </tr>
                      </thead>
                      <tbody>
                        {debrief.stackComparisons.map((row) => {
                          const isActive = row.stackId === state.stackProfile;
                          const deltaStr =
                            Math.abs(row.deltaCostPct) < 0.5
                              ? 'Baseline'
                              : `${row.deltaCostPct > 0 ? '▲' : '▼'} ${Math.abs(Math.round(row.deltaCostPct))}%`;
                          return (
                            <tr
                              key={row.stackId}
                              style={isActive ? { background: 'var(--accent-soft)' } : undefined}
                            >
                              <td style={{ fontWeight: 600, color: 'var(--text)' }}>{row.stackName}</td>
                              <td className="onora-mono">{formatHourlyCost(row.costPerHour)}</td>
                              <td className="onora-mono">{formatCurrencyWhole(row.costPerMonth)}</td>
                              <td className="onora-mono">{Math.round(row.estP99Ms)}ms</td>
                              <td className="onora-mono">{deltaStr}</td>
                              <td style={{ color: 'var(--muted)' }}>
                                {row.keyServices.slice(0, 4).join(' · ')}
                              </td>
                              <td>
                                {isActive ? (
                                  <span className="onora-pill onora-pill-accent">Active</span>
                                ) : (
                                  <button
                                    type="button"
                                    className="btn-ghost"
                                    disabled={inSolution}
                                    style={{ padding: '4px 10px', font: 'var(--label-xs)' }}
                                    onClick={() => onSwitchStack(row.stackId)}
                                  >
                                    Switch
                                  </button>
                                )}
                              </td>
                            </tr>
                          );
                        })}
                      </tbody>
                    </table>
                  </div>
                </section>
              )}
            </>
          )}
        </div>

        <div className="modal-footer">
          <span className="onora-body-s">
            Interview Rule: {mission.interviewRule}
          </span>
          <button type="button" className="btn-primary" onClick={onClose}>
            <span>Return to Board</span>
          </button>
        </div>
      </div>
    </div>
  );
}

export default InterviewDebriefModal;
