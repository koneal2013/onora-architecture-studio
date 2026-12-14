import React, { useEffect, useMemo, useState } from 'react';
import type { LessonPlaybook } from '../types/game';
import { gameApi } from '../engine/apiClient';
import { tokenizeCode } from '../engine/codeHighlight';
import { IconBook, IconClose, IconExternalLink, IconPrinter, IconRefresh } from './Icons';

export interface PlaybookModalProps {
  missionId: string;
  onClose: () => void;
}

export function PlaybookModal({ missionId, onClose }: PlaybookModalProps): React.ReactElement {
  const [playbook, setPlaybook] = useState<LessonPlaybook | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [retryCount, setRetryCount] = useState(0);

  useEffect(() => {
    let cancelled = false;
    setLoading(true);
    setError(null);
    gameApi
      .getPlaybook(missionId)
      .then((res) => {
        if (!cancelled) {
          setPlaybook(res);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Unable to load study playbook');
          setLoading(false);
        }
      });
    return () => {
      cancelled = true;
    };
  }, [missionId, retryCount]);

  const highlightedSnippet = useMemo(() => {
    if (!playbook?.realWorldSnippet?.code) return [];
    return tokenizeCode(playbook.realWorldSnippet.code, playbook.realWorldSnippet.language);
  }, [playbook]);

  const htmlUrl = `/api/playbooks/${encodeURIComponent(missionId)}?format=html`;

  return (
    <div
      className="studio-scrim"
      role="dialog"
      aria-modal="true"
      aria-label="Onora 3-Page Study Playbook"
      onClick={(ev) => {
        if (ev.target === ev.currentTarget) onClose();
      }}
    >
      <div className="studio-modal onora-enter">
        <div className="modal-header no-print">
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <IconBook size={20} style={{ color: 'var(--header-accent)' }} />
            <div>
              <div className="onora-kicker" style={{ color: 'var(--header-accent)' }}>
                3-PAGE ONORA STUDY PLAYBOOK · {playbook?.code ?? missionId}
              </div>
              <h2 className="onora-display-m" style={{ color: 'var(--header-text)', marginTop: 2 }}>
                {playbook?.title ?? 'Loading Study Playbook…'}
              </h2>
            </div>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
            <a
              href={htmlUrl}
              target="_blank"
              rel="noopener noreferrer"
              className="btn-header"
              style={{ textDecoration: 'none' }}
            >
              <IconExternalLink size={14} />
              <span>Open Printable HTML</span>
            </a>
            <button
              type="button"
              className="btn-header btn-header-accent"
              onClick={() => window.print()}
            >
              <IconPrinter size={14} />
              <span>Print</span>
            </button>
            <button type="button" className="btn-header" aria-label="Close playbook" onClick={onClose}>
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

          {loading && !playbook && (
            <div className="onora-card" style={{ padding: 'var(--space-6)', textAlign: 'center' }}>
              <span className="onora-kicker">LOADING PLAYBOOK FROM GO SERVER…</span>
            </div>
          )}

          {playbook && (
            <>
              {/* Page 1: Architecture Flow, ASCII Topology & Go + React Production Code */}
              <section className="playbook-print-page" style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-4)' }}>
                <div>
                  <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    PAGE 1 · ARCHITECTURE &amp; PRODUCTION CODE
                  </div>
                  <h3 className="onora-display-m" style={{ marginTop: 2 }}>
                    {playbook.title}
                  </h3>
                  <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
                    {playbook.subtitle}
                  </p>
                  <div className="onora-mono" style={{ marginTop: 8, color: 'var(--accent)' }}>
                    {playbook.architectureFlow}
                  </div>
                </div>

                <div className="code-viewer-surface" style={{ padding: 'var(--space-4)' }}>
                  <div className="onora-kicker" style={{ color: 'var(--header-accent)', marginBottom: 8 }}>
                    TOPOLOGY DIAGRAM
                  </div>
                  <pre style={{ margin: 0, font: 'var(--mono-s)', whiteSpace: 'pre', overflowX: 'auto' }}>
                    {playbook.topologyDiagram}
                  </pre>
                </div>

                <div>
                  <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 6 }}>
                    {playbook.realWorldSnippet.title}
                  </div>
                  <div className="code-viewer-surface" style={{ padding: 'var(--space-3) 0' }}>
                    {highlightedSnippet.map((tokens, lineIdx) => (
                      <div key={lineIdx} className="code-line">
                        <span className="code-line-num">{lineIdx + 1}</span>
                        <span style={{ whiteSpace: 'pre' }}>
                          {tokens.length === 0 ? ' ' : tokens.map((tok, ti) => (
                            <span key={ti} className={`tok-${tok.kind}`}>
                              {tok.text}
                            </span>
                          ))}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>

                {/* Board vs Production Reality */}
                <div className="onora-card" style={{ padding: 'var(--space-4)' }}>
                  <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                    BOARD VS. ONORA PRODUCTION REALITY
                  </div>
                  <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(220px, 1fr))', gap: 'var(--space-3)' }}>
                    <div>
                      <div className="onora-kicker">WHAT THE BOARD SHOWS</div>
                      <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
                        {playbook.simulatorVsProd.boardShows}
                      </p>
                    </div>
                    <div>
                      <div className="onora-kicker">ONORA PRODUCTION REALITY</div>
                      <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
                        {playbook.simulatorVsProd.prodReality}
                      </p>
                    </div>
                    <div>
                      <div className="onora-kicker" style={{ color: 'var(--warning)' }}>BIGGEST CAVEAT</div>
                      <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
                        {playbook.simulatorVsProd.biggestCaveat}
                      </p>
                    </div>
                  </div>
                </div>
              </section>

              {/* Page 2: Straight Answer, Zero-Downtime Runbook & Decision Matrix */}
              <section className="playbook-print-page" style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-4)' }}>
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  PAGE 2 · RUNBOOK, TRADE-OFFS &amp; CAPACITY MATH
                </div>

                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))', gap: 'var(--space-3)' }}>
                  <div className="onora-card" style={{ padding: 'var(--space-4)' }}>
                    <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 8 }}>
                      STRAIGHT ANSWER
                    </div>
                    {playbook.straightAnswer.map((b) => (
                      <div key={b.lead} style={{ marginBottom: 10 }}>
                        <strong style={{ font: 'var(--body-s)', fontWeight: 700 }}>{b.lead}</strong>
                        {b.details && (
                          <ul style={{ margin: '4px 0 0', paddingLeft: 18, font: 'var(--body-s)', color: 'var(--muted)' }}>
                            {b.details.map((d) => <li key={d}>{d}</li>)}
                          </ul>
                        )}
                      </div>
                    ))}
                  </div>

                  <div className="onora-card" style={{ padding: 'var(--space-4)' }}>
                    <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 8 }}>
                      ZERO-DOWNTIME RUNBOOK
                    </div>
                    {playbook.operationalSteps.map((b, i) => (
                      <div key={b.lead} style={{ marginBottom: 10 }}>
                        <strong style={{ font: 'var(--body-s)', fontWeight: 700 }}>
                          {i + 1}. {b.lead}
                        </strong>
                        {b.details && (
                          <ul style={{ margin: '4px 0 0', paddingLeft: 18, font: 'var(--body-s)', color: 'var(--muted)' }}>
                            {b.details.map((d) => <li key={d}>{d}</li>)}
                          </ul>
                        )}
                      </div>
                    ))}
                  </div>
                </div>

                {/* Decision Matrix */}
                {playbook.tradeoffTable.length > 0 && (
                  <div className="onora-table-wrap">
                    <table className="onora-table">
                      <thead>
                        <tr>
                          <th>Option</th>
                          <th>When It Wins</th>
                          <th>Watch Out</th>
                        </tr>
                      </thead>
                      <tbody>
                        {playbook.tradeoffTable.map((row) => (
                          <tr key={row.option}>
                            <td style={{ fontWeight: 600 }}>{row.option}</td>
                            <td>{row.whenItWins}</td>
                            <td style={{ color: 'var(--muted)' }}>{row.watchOut}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}

                {/* Capacity Math & Rules of Thumb */}
                <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))', gap: 'var(--space-3)' }}>
                  <div className="onora-card" style={{ padding: 'var(--space-4)' }}>
                    <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 6 }}>
                      CAPACITY MATH
                    </div>
                    <ul style={{ margin: 0, paddingLeft: 18, font: 'var(--mono-s)', display: 'flex', flexDirection: 'column', gap: 6 }}>
                      {playbook.capacityMath.map((line) => <li key={line}>{line}</li>)}
                    </ul>
                  </div>
                  <div className="onora-card" style={{ padding: 'var(--space-4)' }}>
                    <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 6 }}>
                      RULES OF THUMB
                    </div>
                    <ul style={{ margin: 0, paddingLeft: 18, font: 'var(--body-s)', display: 'flex', flexDirection: 'column', gap: 6 }}>
                      {playbook.rulesOfThumb.map((line) => <li key={line}>{line}</li>)}
                    </ul>
                  </div>
                </div>
              </section>

              {/* Page 3: Failure Modes, Scale Boundaries & Staff Q&As */}
              <section style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-4)' }}>
                <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  PAGE 3 · FAILURE MODES &amp; STAFF INTERVIEW Q&amp;A
                </div>

                {playbook.failureModes.length > 0 && (
                  <div className="onora-table-wrap">
                    <table className="onora-table">
                      <thead>
                        <tr>
                          <th>Failure Mode</th>
                          <th>Clinical Guardrail / Mitigation</th>
                        </tr>
                      </thead>
                      <tbody>
                        {playbook.failureModes.map((fm) => (
                          <tr key={fm.failure}>
                            <td style={{ fontWeight: 600, color: 'var(--warning)' }}>{fm.failure}</td>
                            <td>{fm.guardrail}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}

                {playbook.interviewQA.length > 0 && (
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
                    {playbook.interviewQA.map((qa) => (
                      <div key={qa.question} className="onora-card" style={{ padding: 'var(--space-4)' }}>
                        <div style={{ font: 'var(--ui-m)', color: 'var(--text)' }}>{qa.question}</div>
                        <p className="onora-body-s" style={{ margin: '6px 0 0', color: 'var(--text)' }}>
                          {qa.shortAnswer}
                        </p>
                        {qa.keyPoints.length > 0 && (
                          <ul style={{ margin: '8px 0 0', paddingLeft: 18, font: 'var(--body-s)', color: 'var(--muted)' }}>
                            {qa.keyPoints.map((kp) => <li key={kp}>{kp}</li>)}
                          </ul>
                        )}
                      </div>
                    ))}
                  </div>
                )}

                {playbook.interviewSoundbite && (
                  <div
                    className="onora-card"
                    style={{
                      padding: 'var(--space-4)',
                      borderLeft: '3px solid var(--accent)',
                      background: 'var(--accent-soft)',
                    }}
                  >
                    <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                      INTERVIEW SOUNDBITE
                    </div>
                    <p style={{ margin: '6px 0 0', font: 'var(--body-m)', color: 'var(--text)' }}>
                      {playbook.interviewSoundbite}
                    </p>
                  </div>
                )}
              </section>
            </>
          )}
        </div>

        <div className="modal-footer no-print">
          <span className="onora-body-s">Onora Concierge Longevity Clinic · System Design Reference</span>
          <button type="button" className="btn-primary" onClick={onClose}>
            <span>Close Playbook</span>
          </button>
        </div>
      </div>
    </div>
  );
}

export default PlaybookModal;
