import React, { useState } from 'react';
import type { MissionAct, MissionDefinition } from '../types/game';
import { formatHourlyCost } from '../theme/onoraTokens';
import { IconArrowRight, IconCheck, IconClose, IconRefresh } from './Icons';

export interface CampaignModalProps {
  missions: MissionDefinition[];
  scoredMissionIds: string[];
  currentMissionId: string;
  completedMissionIds: string[];
  onSelectMission: (missionId: string) => void;
  onResetAppState: () => void;
  onClose: () => void;
}

const ACT_SECTIONS: Array<{ act: MissionAct; kicker: string; title: string; subtitle: string }> = [
  {
    act: 'foundations',
    kicker: 'ACT I · CLINIC FOUNDATIONS',
    title: 'Core Go API, Postgres 16 & Read Scaling',
    subtitle: 'Build from a single API + chart store up to load balancers, caching, edge CDN, and read replicas.',
  },
  {
    act: 'scale',
    kicker: 'ACT II · CLINIC SCALE & SAFETY',
    title: 'Wearable Pipelines, PHI Shields & Zero SPOFs',
    subtitle: 'Absorb 7 AM lab batches, block GraphQL AST abuse, partition high-write telemetry, and survive crashes.',
  },
  {
    act: 'onora-bosses',
    kicker: 'ACT III · ONORA PRODUCTION BOSSES',
    title: 'Blank-Canvas Clinic Architecture Challenges',
    subtitle: 'Design full Go + React + AI + Stripe concierge systems from scratch under live production pressure.',
  },
  {
    act: 'sandbox',
    kicker: 'OPTIONAL FINAL LAB',
    title: 'Onora Clinic Scale Lab',
    subtitle: 'Model 10k, 100k, and 1M daily clinic demand, record baselines, and rehearse live failure drills.',
  },
];

export function CampaignModal({
  missions,
  scoredMissionIds,
  currentMissionId,
  completedMissionIds,
  onSelectMission,
  onResetAppState,
  onClose,
}: CampaignModalProps): React.ReactElement {
  const [confirmReset, setConfirmReset] = useState(false);

  const completedSet = new Set(completedMissionIds);
  const scoredSet = new Set(scoredMissionIds);
  const scoredTotal = scoredMissionIds.length || 14;
  const completedScoredCount = scoredMissionIds.filter((id) => completedSet.has(id)).length;
  const progressPct = Math.round((completedScoredCount / Math.max(1, scoredTotal)) * 100);

  const sortedMissions = [...missions].sort((a, b) => a.order - b.order);
  const nextRecommended =
    sortedMissions.find((m) => scoredSet.has(m.id) && !completedSet.has(m.id)) ??
    sortedMissions.find((m) => m.act === 'sandbox') ??
    sortedMissions[0];

  return (
    <div
      className="studio-scrim"
      role="dialog"
      aria-modal="true"
      aria-label="Onora curriculum syllabus"
      onClick={(ev) => {
        if (ev.target === ev.currentTarget) onClose();
      }}
    >
      <div className="studio-modal onora-enter">
        <div className="modal-header">
          <div>
            <div className="onora-kicker" style={{ color: 'var(--header-accent)' }}>
              ONORA CURRICULUM SYLLABUS · 14 LESSONS + SCALE LAB
            </div>
            <h2 className="onora-display-m" style={{ color: 'var(--header-text)', marginTop: 4 }}>
              Go &amp; React Concierge Architecture Path
            </h2>
          </div>
          <button
            type="button"
            className="btn-header"
            aria-label="Close syllabus"
            onClick={onClose}
          >
            <IconClose size={16} />
          </button>
        </div>

        <div className="modal-body">
          {/* Progress & Recommended Next Card */}
          <div
            className="onora-card"
            style={{
              padding: 'var(--space-4)',
              display: 'flex',
              flexWrap: 'wrap',
              alignItems: 'center',
              justifyContent: 'space-between',
              gap: 'var(--space-4)',
            }}
          >
            <div style={{ flex: '1 1 280px', minWidth: 0 }}>
              <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 6 }}>
                <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  COURSE PROGRESS
                </span>
                <span className="onora-mono">
                  {completedScoredCount} / {scoredTotal} lessons ({progressPct}%)
                </span>
              </div>
              <div className="progress-track">
                <div
                  className="progress-fill"
                  style={{ width: `${progressPct}%`, background: 'var(--accent)' }}
                />
              </div>
              <p className="onora-body-s" style={{ margin: '8px 0 0' }}>
                Every lesson is unlocked freely — follow the sequence or jump straight to a clinic
                bottleneck you want to rehearse.
              </p>
            </div>

            {nextRecommended && (
              <button
                type="button"
                className="btn-primary"
                onClick={() => {
                  onSelectMission(nextRecommended.id);
                  onClose();
                }}
              >
                <span>
                  {completedScoredCount === 0 ? 'Start' : 'Next Recommended'}:{' '}
                  {nextRecommended.code} · {nextRecommended.title}
                </span>
                <IconArrowRight size={14} />
              </button>
            )}
          </div>

          {/* Grouped Act Sections */}
          {ACT_SECTIONS.map((section) => {
            const actMissions = sortedMissions.filter((m) => m.act === section.act);
            if (actMissions.length === 0) return null;
            return (
              <section key={section.act} style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
                <div>
                  <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    {section.kicker}
                  </div>
                  <h3 className="onora-display-s" style={{ marginTop: 2 }}>
                    {section.title}
                  </h3>
                  <p className="onora-body-s" style={{ margin: '2px 0 0' }}>
                    {section.subtitle}
                  </p>
                </div>

                <div
                  style={{
                    display: 'grid',
                    gridTemplateColumns: 'repeat(auto-fill, minmax(290px, 1fr))',
                    gap: 'var(--space-3)',
                  }}
                >
                  {actMissions.map((mission) => {
                    const isCurrent = mission.id === currentMissionId;
                    const isDone = completedSet.has(mission.id);
                    const hasBudget = mission.act !== 'sandbox' && mission.budgetPerHour < 9000;
                    return (
                      <button
                        key={mission.id}
                        type="button"
                        onClick={() => {
                          onSelectMission(mission.id);
                          onClose();
                        }}
                        className="onora-card"
                        style={{
                          padding: 'var(--space-4)',
                          textAlign: 'left',
                          display: 'flex',
                          flexDirection: 'column',
                          gap: 6,
                          borderColor: isCurrent ? 'var(--accent)' : 'var(--border)',
                          borderLeftWidth: isCurrent ? 3 : 1,
                          borderLeftColor: isCurrent
                            ? 'var(--accent)'
                            : isDone
                              ? 'var(--success)'
                              : 'var(--border)',
                        }}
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
                          <span className="onora-mono" style={{ color: 'var(--accent)', fontWeight: 500 }}>
                            {mission.code} · {mission.tier}
                          </span>
                          <div style={{ display: 'flex', gap: 4 }}>
                            {isCurrent && <span className="onora-pill onora-pill-accent">Active</span>}
                            {isDone && (
                              <span className="onora-pill onora-pill-success">
                                <IconCheck size={10} />
                                <span>Done</span>
                              </span>
                            )}
                          </div>
                        </div>

                        <div className="onora-display-s" style={{ fontSize: 19 }}>
                          {mission.title}
                        </div>

                        <p className="onora-body-s" style={{ margin: 0 }}>
                          {mission.subtitle}
                        </p>

                        <div
                          className="onora-mono"
                          style={{
                            marginTop: 'auto',
                            paddingTop: 6,
                            fontSize: 11,
                            color: 'var(--muted)',
                            display: 'flex',
                            justifyContent: 'space-between',
                            width: '100%',
                          }}
                        >
                          <span>{mission.domainTag || mission.ddiaReference}</span>
                          <span>{hasBudget ? formatHourlyCost(mission.budgetPerHour) : 'Open Budget'}</span>
                        </div>
                      </button>
                    );
                  })}
                </div>
              </section>
            );
          })}
        </div>

        <div className="modal-footer">
          {!confirmReset ? (
            <button
              type="button"
              className="btn-ghost"
              onClick={() => setConfirmReset(true)}
            >
              <IconRefresh size={14} />
              <span>Reset App State</span>
            </button>
          ) : (
            <div className="confirm-destructive" style={{ flex: 1 }}>
              <span>Clear all saved lesson boards and completion progress?</span>
              <div style={{ display: 'flex', gap: 'var(--space-2)' }}>
                <button
                  type="button"
                  className="btn-ghost"
                  onClick={() => setConfirmReset(false)}
                >
                  Cancel
                </button>
                <button
                  type="button"
                  className="btn-danger-solid"
                  onClick={() => {
                    setConfirmReset(false);
                    onResetAppState();
                    onClose();
                  }}
                >
                  Confirm Full Reset
                </button>
              </div>
            </div>
          )}

          <button type="button" className="btn-primary" onClick={onClose}>
            <span>Return to Studio</span>
          </button>
        </div>
      </div>
    </div>
  );
}

export default CampaignModal;
