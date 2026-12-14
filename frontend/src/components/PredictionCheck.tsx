import React, { useId, useReducer, useRef, type KeyboardEvent } from 'react';
import type { MissionPrediction } from '../types/game';
import { IconAlert, IconCheck, IconChevronRight, IconRefresh } from './Icons';

export interface PredictionCheckProps {
  missionId: string;
  prediction?: MissionPrediction;
}

export interface PredictionCheckState {
  selectedByMission: Record<string, string | null>;
  collapsedByMission: Record<string, boolean>;
}

export type PredictionCheckAction =
  | { type: 'select'; missionId: string; optionId: string }
  | { type: 'retry'; missionId: string }
  | { type: 'toggle_collapse'; missionId: string };

export const INITIAL_PREDICTION_CHECK_STATE: PredictionCheckState = {
  selectedByMission: {},
  collapsedByMission: {},
};

const OPTION_LETTERS = ['A', 'B', 'C', 'D'] as const;

export function predictionCheckReducer(
  state: PredictionCheckState,
  action: PredictionCheckAction,
): PredictionCheckState {
  switch (action.type) {
    case 'select':
      return {
        selectedByMission: {
          ...state.selectedByMission,
          [action.missionId]: action.optionId,
        },
        collapsedByMission: {
          ...state.collapsedByMission,
          [action.missionId]: false,
        },
      };
    case 'retry':
      return {
        ...state,
        selectedByMission: {
          ...state.selectedByMission,
          [action.missionId]: null,
        },
      };
    case 'toggle_collapse':
      return {
        ...state,
        collapsedByMission: {
          ...state.collapsedByMission,
          [action.missionId]: !(state.collapsedByMission[action.missionId] ?? false),
        },
      };
  }
}

export function PredictionCheck({
  missionId,
  prediction,
}: PredictionCheckProps): React.ReactElement | null {
  const baseId = useId();
  const [state, dispatch] = useReducer(predictionCheckReducer, INITIAL_PREDICTION_CHECK_STATE);
  const optionRefs = useRef<Array<HTMLButtonElement | null>>([]);

  if (!prediction) return null;

  const headingId = `${baseId}-heading`;
  const promptId = `${baseId}-prompt`;
  const bodyId = `${baseId}-body`;

  const selectedOptionId = state.selectedByMission[missionId] ?? null;
  const isCollapsed = state.collapsedByMission[missionId] ?? false;

  const selectedOption = selectedOptionId
    ? (prediction.options.find((opt) => opt.id === selectedOptionId) ?? null)
    : null;
  const isSelectedCorrect = selectedOption
    ? selectedOption.id === prediction.correctOptionId
    : false;

  const handleRetry = () => {
    dispatch({ type: 'retry', missionId });
    optionRefs.current[0]?.focus();
  };

  const handleOptionKeyDown = (event: KeyboardEvent<HTMLButtonElement>, index: number) => {
    const count = prediction.options.length;
    let nextIndex: number | null = null;
    if (event.key === 'ArrowDown') nextIndex = (index + 1) % count;
    else if (event.key === 'ArrowUp') nextIndex = (index - 1 + count) % count;
    else if (event.key === 'Home') nextIndex = 0;
    else if (event.key === 'End') nextIndex = count - 1;

    if (nextIndex !== null) {
      event.preventDefault();
      optionRefs.current[nextIndex]?.focus();
    }
  };

  return (
    <section aria-labelledby={headingId} className="prediction-card">
      <div
        style={{
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'space-between',
          gap: 'var(--space-2)',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 'var(--space-2)', flexWrap: 'wrap' }}>
          <span
            id={headingId}
            className="onora-kicker"
            style={{ color: 'var(--accent)' }}
          >
            PREDICT FIRST
          </span>
          {selectedOption && isSelectedCorrect ? (
            <span className="onora-pill onora-pill-success">
              <IconCheck size={11} />
              <span>Correct</span>
            </span>
          ) : (
            <span
              className="onora-pill"
              style={{ background: 'var(--bg)', color: 'var(--muted)', border: '1px solid var(--border)' }}
            >
              Optional
            </span>
          )}
        </div>

        <button
          type="button"
          onClick={() => dispatch({ type: 'toggle_collapse', missionId })}
          aria-expanded={!isCollapsed}
          aria-controls={bodyId}
          aria-label={isCollapsed ? 'Show prediction check' : 'Hide prediction check'}
          style={{
            display: 'inline-flex',
            alignItems: 'center',
            justifyContent: 'center',
            width: 28,
            height: 28,
            border: '1px solid var(--border)',
            borderRadius: 'var(--radius-badge)',
            background: 'var(--bg)',
            color: 'var(--muted)',
          }}
        >
          <IconChevronRight
            size={15}
            style={{
              transform: isCollapsed ? 'rotate(0deg)' : 'rotate(90deg)',
              transition: 'transform var(--duration-fast) var(--ease-standard)',
            }}
          />
        </button>
      </div>

      {!isCollapsed && (
        <div id={bodyId} style={{ marginTop: 'var(--space-2)' }}>
          <p
            id={promptId}
            style={{
              margin: '0 0 var(--space-2)',
              font: 'var(--body-s)',
              fontWeight: 600,
              color: 'var(--text)',
            }}
          >
            {prediction.prompt}
          </p>

          <div
            role="group"
            aria-labelledby={promptId}
            style={{ display: 'flex', flexDirection: 'column', gap: 'var(--space-2)' }}
          >
            {prediction.options.map((option, index) => {
              const isSelected = selectedOption?.id === option.id;
              const isCorrectChoice = isSelected && option.id === prediction.correctOptionId;
              const isWrongChoice = isSelected && !isCorrectChoice;

              return (
                <button
                  key={option.id}
                  ref={(el) => {
                    optionRefs.current[index] = el;
                  }}
                  type="button"
                  aria-pressed={isSelected}
                  onClick={() => dispatch({ type: 'select', missionId, optionId: option.id })}
                  onKeyDown={(ev) => handleOptionKeyDown(ev, index)}
                  className={`prediction-option ${
                    isCorrectChoice ? 'is-correct' : isWrongChoice ? 'is-wrong' : ''
                  }`}
                >
                  <span aria-hidden="true" className="prediction-letter">
                    {isCorrectChoice ? (
                      <IconCheck size={12} />
                    ) : isWrongChoice ? (
                      <IconAlert size={12} />
                    ) : (
                      OPTION_LETTERS[index] ?? String(index + 1)
                    )}
                  </span>
                  <span style={{ flex: 1 }}>{option.label}</span>
                </button>
              );
            })}
          </div>

          <div
            role="status"
            aria-live="polite"
            aria-atomic="true"
            style={
              selectedOption
                ? {
                    marginTop: 'var(--space-3)',
                    padding: 'var(--space-2) var(--space-3)',
                    borderRadius: 'var(--radius-control-web)',
                    border: `1px solid ${isSelectedCorrect ? 'var(--success)' : 'var(--warning)'}`,
                    borderLeftWidth: 3,
                    background: isSelectedCorrect ? 'var(--success-soft)' : 'var(--warning-soft)',
                  }
                : undefined
            }
          >
            {selectedOption && (
              <>
                <div
                  style={{
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'space-between',
                    gap: 'var(--space-2)',
                    marginBottom: 4,
                  }}
                >
                  <span
                    className="onora-kicker"
                    style={{
                      display: 'inline-flex',
                      alignItems: 'center',
                      gap: 4,
                      color: isSelectedCorrect ? 'var(--success)' : 'var(--warning)',
                    }}
                  >
                    {isSelectedCorrect ? <IconCheck size={12} /> : <IconAlert size={12} />}
                    <span>{isSelectedCorrect ? 'Sound Reasoning' : 'Revisit Trade-Off'}</span>
                  </span>
                  <button
                    type="button"
                    onClick={handleRetry}
                    className="btn-ghost"
                    style={{ padding: '3px 8px', font: 'var(--label-xs)' }}
                  >
                    <IconRefresh size={11} />
                    <span>Retry</span>
                  </button>
                </div>
                <p style={{ margin: 0, font: 'var(--body-s)', color: 'var(--text)' }}>
                  {selectedOption.feedback}
                </p>
              </>
            )}
          </div>
        </div>
      )}
    </section>
  );
}

export default PredictionCheck;
