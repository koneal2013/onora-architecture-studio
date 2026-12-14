import React, { useCallback, useEffect, useRef, useState } from 'react';
import type {
  GlossaryTerm,
  LessonGuideBullet,
  LessonGuideContent,
  MissionDefinition,
  MissionPrediction,
  ObjectiveEvaluation,
  SimulationState,
} from '../types/game';
import { formatHourlyCost } from '../theme/onoraTokens';
import {
  IconArrowRight,
  IconBook,
  IconCheck,
  IconChevronLeft,
  IconChevronRight,
  IconClose,
  IconExternalLink,
  IconEye,
  IconEyeOff,
  IconPanelClose,
  IconPlay,
  IconRefresh,
} from './Icons';
import { LessonTerms, RichText } from './LessonTerms';
import { PredictionCheck } from './PredictionCheck';

export const MIN_RAIL_WIDTH = 300;
export const MAX_RAIL_WIDTH_CAP = 820;
const RAIL_WIDTH_STORAGE_KEY = 'onora.sdg.railWidth.v1';

export function clampRailWidth(widthPx: number, viewportWidth: number): number {
  const safeViewport = Number.isFinite(viewportWidth) && viewportWidth > 0 ? viewportWidth : 1280;
  const maxWidth = Math.max(
    MIN_RAIL_WIDTH + 120,
    Math.min(MAX_RAIL_WIDTH_CAP, Math.round(safeViewport * 0.65)),
  );
  const safeWidth = Number.isFinite(widthPx) ? Math.round(widthPx) : 390;
  return Math.max(MIN_RAIL_WIDTH, Math.min(maxWidth, safeWidth));
}

function loadSavedRailWidth(): number | null {
  try {
    const raw = window.localStorage.getItem(RAIL_WIDTH_STORAGE_KEY);
    if (!raw) return null;
    const parsed = Number(raw);
    return Number.isFinite(parsed) && parsed >= MIN_RAIL_WIDTH ? parsed : null;
  } catch {
    return null;
  }
}

function saveRailWidth(width: number | null): void {
  try {
    if (width === null) {
      window.localStorage.removeItem(RAIL_WIDTH_STORAGE_KEY);
    } else {
      window.localStorage.setItem(RAIL_WIDTH_STORAGE_KEY, String(Math.round(width)));
    }
  } catch {
    // ignore storage failures
  }
}

export interface LearningRailProps {
  mission: MissionDefinition;
  guide?: LessonGuideContent;
  prediction?: MissionPrediction;
  glossary: GlossaryTerm[];
  state: SimulationState;
  objectives: ObjectiveEvaluation[];
  lessonNumber: number;
  totalLessons: number;
  completedMissionIds: string[];
  inSolution: boolean;
  showGhostBlueprint: boolean;
  collapsed: boolean;
  isOverlayMode: boolean;
  hasPrevMission: boolean;
  hasNextMission: boolean;
  nextMissionTitle?: string;
  onToggleCollapse: () => void;
  onToggleSolution: () => void;
  onToggleRunning: () => void;
  onToggleGhostBlueprint: () => void;
  onOpenCampaignModal: () => void;
  onOpenPlaybook: () => void;
  onOpenDebrief: () => void;
  onOpenScaleLab: () => void;
  onResetMission: () => void;
  onPrevMission: () => void;
  onNextMission: () => void;
}

function GuidePoints({ points }: { points?: LessonGuideBullet[] }): React.ReactElement | null {
  if (!points || points.length === 0) return null;
  return (
    <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-3)' }}>
      {points.map((item) => (
        <div key={item.lead}>
          <div style={{ fontWeight: 600, color: 'var(--text)', font: 'var(--body-s)' }}>
            <RichText text={item.lead} />
          </div>
          {item.details && item.details.length > 0 && (
            <ul
              style={{
                margin: '4px 0 0',
                paddingLeft: 'var(--space-5)',
                display: 'flex',
                flexDirection: 'column',
                gap: 4,
                font: 'var(--body-s)',
                color: 'var(--muted)',
              }}
            >
              {item.details.map((detail) => (
                <li key={detail}>
                  <RichText text={detail} />
                </li>
              ))}
            </ul>
          )}
        </div>
      ))}
    </div>
  );
}

export function LearningRail(props: LearningRailProps): React.ReactElement | null {
  const {
    mission,
    guide,
    prediction,
    glossary,
    state,
    objectives,
    inSolution,
    collapsed,
    isOverlayMode,
  } = props;

  const [railWidth, setRailWidth] = useState<number | null>(() =>
    typeof window !== 'undefined' ? loadSavedRailWidth() : null,
  );
  const [resizing, setResizing] = useState(false);
  const [confirmRestart, setConfirmRestart] = useState(false);
  const asideRef = useRef<HTMLElement | null>(null);
  const headingRef = useRef<HTMLHeadingElement | null>(null);

  useEffect(() => {
    setConfirmRestart(false);
  }, [mission.id, inSolution]);

  useEffect(() => {
    if (typeof window === 'undefined' || railWidth === null) return;
    const onResize = () => {
      setRailWidth((prev) => (prev === null ? null : clampRailWidth(prev, window.innerWidth)));
    };
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, [railWidth]);

  useEffect(() => {
    if (!collapsed) {
      headingRef.current?.focus({ preventScroll: true });
    }
  }, [collapsed, inSolution, mission.id]);

  const handleResizePointerDown = useCallback((event: React.PointerEvent<HTMLDivElement>) => {
    if (event.pointerType === 'mouse' && event.button !== 0) return;
    event.preventDefault();
    const asideEl = asideRef.current;
    if (!asideEl) return;

    const startX = event.clientX;
    const startWidth = asideEl.getBoundingClientRect().width;
    const prevCursor = document.body.style.cursor;
    const prevSelect = document.body.style.userSelect;
    document.body.style.cursor = 'col-resize';
    document.body.style.userSelect = 'none';
    setResizing(true);

    let lastWidth = startWidth;
    const onMove = (moveEvent: PointerEvent) => {
      const next = clampRailWidth(startWidth + (moveEvent.clientX - startX), window.innerWidth);
      lastWidth = next;
      setRailWidth(next);
    };
    const cleanup = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onUp);
      window.removeEventListener('pointercancel', onUp);
      document.body.style.cursor = prevCursor;
      document.body.style.userSelect = prevSelect;
      setResizing(false);
    };
    const onUp = () => {
      cleanup();
      saveRailWidth(lastWidth);
    };

    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
    window.addEventListener('pointercancel', onUp);
  }, []);

  const handleResizeKeyDown = useCallback((event: React.KeyboardEvent<HTMLDivElement>) => {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight' && event.key !== 'Home') return;
    event.preventDefault();
    if (event.key === 'Home') {
      setRailWidth(null);
      saveRailWidth(null);
      return;
    }
    const current = asideRef.current?.getBoundingClientRect().width ?? 390;
    const delta = event.key === 'ArrowRight' ? 28 : -28;
    const next = clampRailWidth(current + delta, window.innerWidth);
    setRailWidth(next);
    saveRailWidth(next);
  }, []);

  if (collapsed) return null;

  const isLab = mission.act === 'sandbox';
  const isCompleted = props.completedMissionIds.includes(mission.id);
  const passedCount = objectives.filter((obj) => obj.passed).length;
  const totalChecks = objectives.length;
  const hasBudget = !isLab && mission.budgetPerHour > 0 && mission.budgetPerHour < 9000;
  const sustainPct =
    mission.sustainSeconds > 0
      ? Math.min(100, Math.round((state.sustainProgressSec / mission.sustainSeconds) * 100))
      : 0;
  const terms = inSolution ? (guide?.calledOutTerms ?? []) : (guide?.guideTerms ?? []);

  const effectiveWidth =
    !isOverlayMode && railWidth !== null
      ? clampRailWidth(railWidth, typeof window !== 'undefined' ? window.innerWidth : 1280)
      : undefined;

  return (
    <aside
      ref={asideRef}
      aria-label={inSolution ? 'Worked solution guide' : 'Lesson guide'}
      className={`learning-rail ${isOverlayMode ? 'is-overlay' : ''}`}
      style={effectiveWidth !== undefined ? { width: `${effectiveWidth}px` } : undefined}
    >
      <div className="learning-rail-topbar">
        <button
          type="button"
          onClick={props.onOpenCampaignModal}
          style={{
            border: 0,
            background: 'transparent',
            padding: 0,
            color: 'var(--muted)',
            textAlign: 'left',
          }}
        >
          <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
            {inSolution
              ? `WORKED SOLUTION · ${mission.code}`
              : isLab
                ? 'CLINIC SCALE LAB · OPTIONAL'
                : `LESSON ${props.lessonNumber} OF ${props.totalLessons} · ${mission.tier.toUpperCase()}`}
          </span>
          {!inSolution && isCompleted && !isLab && (
            <span className="onora-pill onora-pill-success" style={{ marginLeft: 8 }}>
              <IconCheck size={10} />
              <span>Done</span>
            </span>
          )}
        </button>

        <button
          type="button"
          onClick={props.onToggleCollapse}
          aria-label={isOverlayMode ? 'Return to canvas' : 'Collapse lesson rail'}
          title={isOverlayMode ? 'Return to canvas' : 'Collapse lesson rail'}
          className="btn-ghost"
          style={{ padding: '6px 8px' }}
        >
          {isOverlayMode ? <IconClose size={16} /> : <IconPanelClose size={16} />}
        </button>
      </div>

      <LessonTerms key={`${mission.id}-${inSolution}`} glossary={glossary}>
        <div className="learning-rail-body">
          <div>
            <h1
              ref={headingRef}
              tabIndex={-1}
              className="onora-display-m"
              style={{ outline: 'none' }}
            >
              {inSolution ? (guide?.solutionHeadline || `Why ${mission.title} Works`) : mission.title}
            </h1>
            <p className="onora-body-s" style={{ margin: 'var(--space-2) 0 0', color: 'var(--text)' }}>
              <RichText
                text={
                  inSolution
                    ? (guide?.solutionIntro || mission.conceptBrief)
                    : (guide?.guideIntro || mission.subtitle)
                }
              />
            </p>
          </div>

          {/* Coach Taylor Reed's voice — Lora italic + 3px gold left rule strictly reserved here */}
          {mission.taylorNote && (
            <blockquote className="taylor-voice">
              <span>{mission.taylorNote}</span>
              <span className="taylor-voice-byline">Taylor Reed · Longevity Coach</span>
            </blockquote>
          )}

          {/* Study Playbook & Print HTML */}
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: 'var(--space-2)' }}>
            <button type="button" className="btn-ghost" onClick={props.onOpenPlaybook}>
              <IconBook size={14} />
              <span>Study Playbook</span>
            </button>
            <a
              href={`/api/playbooks/${encodeURIComponent(mission.id)}?format=html`}
              target="_blank"
              rel="noopener noreferrer"
              className="btn-ghost"
              style={{ textDecoration: 'none' }}
            >
              <IconExternalLink size={14} />
              <span>Print / Export HTML</span>
            </a>
          </div>

          {inSolution ? (
            <>
              {/* Disposable Solution Exploration Banner */}
              <div className="calibrated-notice" style={{ flexDirection: 'column', alignItems: 'stretch' }}>
                <div>
                  <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    DISPOSABLE EXPLORATION SANDBOX
                  </div>
                  <p style={{ margin: '4px 0 0' }}>
                    You are inspecting the reference Go + React architecture. Experiment freely —
                    your own build and undo history remain safely preserved.
                  </p>
                </div>
                <div>
                  <button type="button" className="btn-primary" onClick={props.onToggleSolution}>
                    <span>Try It Yourself</span>
                  </button>
                </div>
              </div>

              <div className="rail-section-card">
                <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                  SOLUTION BREAKDOWN
                </div>
                <GuidePoints points={guide?.solutionPoints} />
                {guide?.solutionParagraphs?.map((para) => (
                  <p
                    key={para}
                    style={{ margin: 'var(--space-2) 0 0', font: 'var(--body-s)', color: 'var(--text)' }}
                  >
                    <RichText text={para} />
                  </p>
                ))}
              </div>
            </>
          ) : (
            <>
              {/* Status Banners: Lab Complete / Paused / Scale Lab Jump */}
              {state.missionComplete && (
                <div
                  className="rail-section-card"
                  style={{
                    borderColor: 'var(--success)',
                    background: 'var(--success-soft)',
                    display: 'flex',
                    flexDirection: 'column',
                    gap: 'var(--space-2)',
                  }}
                >
                  <div
                    className="onora-kicker"
                    style={{ display: 'inline-flex', alignItems: 'center', gap: 6, color: 'var(--success)' }}
                  >
                    <IconCheck size={14} />
                    <span>{isLab ? 'SCALE LAB TARGET REACHED' : 'LESSON COMPLETE'}</span>
                  </div>
                  <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--text)' }}>
                    {guide?.whatsNextTeaser ||
                      'Every clinical SLO held steady. Review your architecture debrief or advance to the next tier.'}
                  </p>
                  <div style={{ display: 'flex', flexWrap: 'wrap', gap: 'var(--space-2)' }}>
                    {props.hasNextMission && (
                      <button type="button" className="btn-primary" onClick={props.onNextMission}>
                        <span>Next: {props.nextMissionTitle || 'Continue'}</span>
                        <IconArrowRight size={14} />
                      </button>
                    )}
                    <button type="button" className="btn-ghost" onClick={props.onOpenDebrief}>
                      <span>Debrief Report</span>
                    </button>
                  </div>
                </div>
              )}

              {!state.running && (
                <div className="calibrated-notice">
                  <div>
                    <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                      SIMULATION PAUSED
                    </div>
                    <span>Resume traffic to verify live throughput and pass checks.</span>
                  </div>
                  <button type="button" className="btn-primary" onClick={props.onToggleRunning}>
                    <IconPlay size={13} />
                    <span>Resume</span>
                  </button>
                </div>
              )}

              {!isLab && props.completedMissionIds.length >= props.totalLessons && (
                <div className="calibrated-notice">
                  <span>All 14 lessons complete. Ready to model 1M daily clinic sessions?</span>
                  <button type="button" className="btn-primary" onClick={props.onOpenScaleLab}>
                    <span>Scale Lab</span>
                  </button>
                </div>
              )}

              {/* Objective + Budget Card */}
              <div className="rail-section-card">
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 'var(--space-2)',
                    marginBottom: 'var(--space-2)',
                  }}
                >
                  <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    OBJECTIVE
                  </span>
                  {hasBudget && (
                    <span className="onora-pill onora-pill-accent">
                      Budget {formatHourlyCost(mission.budgetPerHour)}
                    </span>
                  )}
                </div>
                <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--text)' }}>
                  <RichText text={guide?.challengeSummary || mission.conceptBrief} />
                </p>
              </div>

              {/* Numbered Lab Procedure */}
              {guide?.labProcedure && guide.labProcedure.length > 0 && (
                <div className="rail-section-card">
                  <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                    LAB PROCEDURE
                  </div>
                  <ol className="rail-procedure-list">
                    {guide.labProcedure.map((step) => (
                      <li key={step}>
                        <RichText text={step} />
                      </li>
                    ))}
                  </ol>
                </div>
              )}

              {/* Config Trade-Offs */}
              {guide?.configConsiderations && guide.configConsiderations.length > 0 && (
                <div className="rail-section-card">
                  <div className="onora-kicker" style={{ color: 'var(--accent)', marginBottom: 'var(--space-2)' }}>
                    CONFIG TRADE-OFFS
                  </div>
                  <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
                    {guide.configConsiderations.map((item) => (
                      <div
                        key={item.setting}
                        style={{
                          padding: 'var(--space-2) var(--space-3)',
                          borderRadius: 'var(--radius-control-web)',
                          background: 'var(--card)',
                          border: '1px solid var(--border)',
                        }}
                      >
                        <div className="onora-mono" style={{ color: 'var(--accent)', fontWeight: 500 }}>
                          {item.setting}
                        </div>
                        <p style={{ margin: '2px 0 0', font: 'var(--body-s)', color: 'var(--text)' }}>
                          <RichText text={item.consideration} />
                        </p>
                      </div>
                    ))}
                  </div>
                </div>
              )}

              {/* Collapsible: How It Works */}
              <details className="rail-details">
                <summary>
                  <span>How It Works</span>
                  <span className="onora-kicker">{mission.ddiaReference}</span>
                </summary>
                <div className="rail-details-body">
                  <GuidePoints points={guide?.guidePoints} />
                  {guide?.guideParagraphs?.map((para) => (
                    <p key={para} style={{ margin: 0, font: 'var(--body-s)', color: 'var(--text)' }}>
                      <RichText text={para} />
                    </p>
                  ))}
                  {mission.onoraCodeAnchor && (
                    <div
                      style={{
                        padding: 'var(--space-2) var(--space-3)',
                        background: 'var(--card)',
                        border: '1px solid var(--border)',
                        borderRadius: 'var(--radius-control-web)',
                      }}
                    >
                      <div className="onora-kicker">ONORA PRODUCTION ANCHOR</div>
                      <div className="onora-mono" style={{ marginTop: 4, color: 'var(--text)' }}>
                        {mission.onoraCodeAnchor}
                      </div>
                    </div>
                  )}
                </div>
              </details>

              {/* Collapsible: Hints & Ghost Outline */}
              <details className="rail-details">
                <summary>
                  <span>Hints &amp; Ghost Outline</span>
                  <span className="onora-kicker">{mission.hints.length} hints</span>
                </summary>
                <div className="rail-details-body">
                  <button
                    type="button"
                    className={props.showGhostBlueprint ? 'btn-primary' : 'btn-ghost'}
                    onClick={props.onToggleGhostBlueprint}
                  >
                    {props.showGhostBlueprint ? <IconEyeOff size={14} /> : <IconEye size={14} />}
                    <span>
                      {props.showGhostBlueprint
                        ? 'Hide Ghost Blueprint (G)'
                        : 'Show Ghost Blueprint (G)'}
                    </span>
                  </button>
                  <ul
                    style={{
                      margin: 0,
                      paddingLeft: 'var(--space-5)',
                      display: 'flex',
                      flexDirection: 'column',
                      gap: 'var(--space-2)',
                      font: 'var(--body-s)',
                    }}
                  >
                    {mission.hints.map((hint) => (
                      <li key={hint}>
                        <RichText text={hint} />
                      </li>
                    ))}
                  </ul>
                </div>
              </details>

              {/* Collapsible: Live Checks */}
              <details className="rail-details" open>
                <summary>
                  <span>Live Checks</span>
                  <span
                    className={`onora-pill ${
                      totalChecks > 0 && passedCount === totalChecks
                        ? 'onora-pill-success'
                        : 'onora-pill-accent'
                    }`}
                  >
                    Passing {passedCount}/{totalChecks}
                  </span>
                </summary>
                <div className="rail-details-body">
                  {totalChecks > 0 && (
                    <div>
                      <div
                        style={{
                          display: 'flex',
                          justifyContent: 'space-between',
                          font: 'var(--label-xs)',
                          color: 'var(--muted)',
                          marginBottom: 4,
                        }}
                      >
                        <span>SUSTAIN WINDOW ({mission.sustainSeconds}S)</span>
                        <span className="onora-mono">
                          {state.missionComplete
                            ? 'VERIFIED'
                            : `${state.sustainProgressSec.toFixed(1)}s / ${mission.sustainSeconds}s`}
                        </span>
                      </div>
                      <div className="progress-track">
                        <div
                          className="progress-fill"
                          style={{
                            width: `${state.missionComplete ? 100 : sustainPct}%`,
                            background: state.missionComplete ? 'var(--success)' : 'var(--accent)',
                          }}
                        />
                      </div>
                    </div>
                  )}

                  {objectives.map((check) => (
                    <div
                      key={check.id}
                      className={`rail-check-row ${check.passed ? 'is-passed' : 'is-pending'}`}
                    >
                      <div
                        style={{
                          display: 'flex',
                          alignItems: 'center',
                          justifyContent: 'space-between',
                          gap: 8,
                        }}
                      >
                        <span style={{ font: 'var(--ui-s)', color: 'var(--text)' }}>
                          {check.label}
                        </span>
                        <span
                          className="onora-mono"
                          style={{
                            color: check.passed ? 'var(--success)' : 'var(--muted)',
                            flex: 'none',
                          }}
                        >
                          {check.currentText} / {check.targetText}
                        </span>
                      </div>
                      <span style={{ font: 'var(--body-s)', color: 'var(--muted)' }}>
                        {check.detail}
                      </span>
                    </div>
                  ))}
                </div>
              </details>

              {/* Collapsible: Key Terms */}
              {terms.length > 0 && (
                <details className="rail-details">
                  <summary>
                    <span>Key Terms</span>
                    <span className="onora-kicker">{terms.length} terms</span>
                  </summary>
                  <div className="rail-details-body">
                    {terms.map((item) => (
                      <div key={item.term} style={{ font: 'var(--body-s)' }}>
                        <strong style={{ color: 'var(--text)' }}>{item.term}: </strong>
                        <span style={{ color: 'var(--muted)' }}>{item.plainMeaning}</span>
                      </div>
                    ))}
                  </div>
                </details>
              )}

              {/* Collapsible: Predict First Quiz */}
              {prediction && (
                <details className="rail-details">
                  <summary>
                    <span>Predict First</span>
                    <span className="onora-kicker">3-Choice Check</span>
                  </summary>
                  <div className="rail-details-body">
                    <PredictionCheck missionId={mission.id} prediction={prediction} />
                  </div>
                </details>
              )}

              {/* Debrief & Interview Practice CTA */}
              <div style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}>
                <button type="button" className="btn-primary" onClick={props.onOpenDebrief}>
                  <span>Debrief &amp; Interview Practice</span>
                  <IconArrowRight size={14} />
                </button>

                {!confirmRestart ? (
                  <button
                    type="button"
                    className="btn-ghost"
                    onClick={() => setConfirmRestart(true)}
                  >
                    <IconRefresh size={14} />
                    <span>Restart Build</span>
                  </button>
                ) : (
                  <div className="confirm-destructive">
                    <span>Reset this lesson board to its starter graph?</span>
                    <div style={{ display: 'flex', gap: 'var(--space-2)' }}>
                      <button
                        type="button"
                        className="btn-ghost"
                        onClick={() => setConfirmRestart(false)}
                      >
                        Cancel
                      </button>
                      <button
                        type="button"
                        className="btn-danger-solid"
                        onClick={() => {
                          setConfirmRestart(false);
                          props.onResetMission();
                        }}
                      >
                        Confirm Reset
                      </button>
                    </div>
                  </div>
                )}
              </div>
            </>
          )}
        </div>
      </LessonTerms>

      {/* Previous / Next Lesson Footer */}
      <div className="learning-rail-footer">
        <button
          type="button"
          className="btn-ghost"
          disabled={!props.hasPrevMission}
          onClick={props.onPrevMission}
        >
          <IconChevronLeft size={14} />
          <span>Previous</span>
        </button>

        <button
          type="button"
          className="btn-primary"
          disabled={!props.hasNextMission}
          onClick={props.onNextMission}
        >
          <span>Next Lesson</span>
          <IconChevronRight size={14} />
        </button>
      </div>

      {!isOverlayMode && (
        <div
          role="separator"
          tabIndex={0}
          aria-orientation="vertical"
          aria-label="Resize lesson guide panel"
          aria-valuemin={MIN_RAIL_WIDTH}
          aria-valuemax={MAX_RAIL_WIDTH_CAP}
          aria-valuenow={effectiveWidth ?? 390}
          onPointerDown={handleResizePointerDown}
          onKeyDown={handleResizeKeyDown}
          className={`rail-resize-handle ${resizing ? 'is-active' : ''}`}
          title="Drag or use Left/Right arrows to resize (Home to reset)"
        />
      )}
    </aside>
  );
}

export default LearningRail;
