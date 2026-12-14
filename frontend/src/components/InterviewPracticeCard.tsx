import React, { useEffect, useId, useRef, useState } from 'react';
import type { InterviewPracticeDrill } from '../types/game';
import { IconCompass, IconEye, IconEyeOff, IconRefresh } from './Icons';

export interface InterviewPracticeCardProps {
  drill: InterviewPracticeDrill;
  totalSteps?: number;
  defaultRevealed?: boolean;
  onNoteChange?: (note: string) => void;
}

function formatStepBadge(stepNumber: number | undefined, totalSteps: number): string {
  if (typeof stepNumber !== 'number' || !Number.isFinite(stepNumber) || stepNumber <= 0) {
    return 'LAB';
  }
  return `${String(stepNumber).padStart(2, '0')}/${String(totalSteps).padStart(2, '0')}`;
}

export function InterviewPracticeCard({
  drill,
  totalSteps = 15,
  defaultRevealed = false,
  onNoteChange,
}: InterviewPracticeCardProps): React.ReactElement {
  const [revealed, setRevealed] = useState<boolean>(defaultRevealed);
  const [note, setNote] = useState<string>('');
  const onNoteChangeRef = useRef(onNoteChange);
  onNoteChangeRef.current = onNoteChange;

  const headingId = useId();
  const noteId = useId();
  const answerId = useId();

  useEffect(() => {
    setRevealed(defaultRevealed);
    setNote('');
    onNoteChangeRef.current?.('');
  }, [drill.missionId, defaultRevealed]);

  const handleNoteChange = (nextValue: string) => {
    setNote(nextValue);
    onNoteChangeRef.current?.(nextValue);
  };

  const handleClearNote = () => {
    setNote('');
    onNoteChangeRef.current?.('');
  };

  const hasNote = note.trim().length > 0;
  const stepBadge = formatStepBadge(drill.stepNumber, totalSteps);

  return (
    <section
      aria-labelledby={headingId}
      className="onora-card"
      style={{
        padding: 'var(--space-4)',
        borderLeft: '3px solid var(--accent)',
        display: 'flex',
        flexDirection: 'column',
        gap: 'var(--space-3)',
      }}
    >
      <div
        style={{
          display: 'flex',
          flexWrap: 'wrap',
          alignItems: 'flex-start',
          justifyContent: 'space-between',
          gap: 'var(--space-2)',
          paddingBottom: 'var(--space-3)',
          borderBottom: '1px solid var(--border)',
        }}
      >
        <div style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
          <div
            style={{
              width: 32,
              height: 32,
              borderRadius: 'var(--radius-control-web)',
              border: '1px solid var(--border)',
              background: 'var(--bg)',
              color: 'var(--accent)',
              display: 'inline-flex',
              alignItems: 'center',
              justifyContent: 'center',
              flex: 'none',
            }}
          >
            <IconCompass size={17} />
          </div>
          <div>
            <h3 id={headingId} className="onora-display-s" style={{ fontSize: 20 }}>
              Think-Before-Reveal Drill
            </h3>
            <div className="onora-kicker" style={{ marginTop: 2 }}>
              DEFEND ONE GO + REACT DESIGN DECISION FIRST
            </div>
          </div>
        </div>

        <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexWrap: 'wrap' }}>
          <span className="onora-pill onora-pill-info">{drill.focusLabel}</span>
          <span className="onora-pill onora-pill-accent">{stepBadge}</span>
        </div>
      </div>

      <div
        style={{
          padding: 'var(--space-2) var(--space-3)',
          background: 'var(--bg)',
          border: '1px solid var(--border)',
          borderRadius: 'var(--radius-control-web)',
        }}
      >
        <div className="onora-kicker">ONORA PRODUCT ACTION</div>
        <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
          {drill.productAction}
        </p>
      </div>

      <p style={{ margin: 0, font: 'var(--body-m)', fontWeight: 600, color: 'var(--text)' }}>
        {drill.prompt}
      </p>

      <div>
        <label
          htmlFor={noteId}
          style={{
            display: 'flex',
            justifyContent: 'space-between',
            alignItems: 'center',
            gap: 8,
            marginBottom: 6,
          }}
        >
          <span className="onora-kicker">YOUR QUICK STANCE (OPTIONAL)</span>
          <span
            className="onora-kicker"
            style={{ color: hasNote ? 'var(--success)' : 'var(--muted)' }}
          >
            {hasNote ? 'Ready to compare' : 'Pause 30s, then reveal'}
          </span>
        </label>
        <textarea
          id={noteId}
          rows={3}
          value={note}
          onChange={(ev) => handleNoteChange(ev.target.value)}
          placeholder={drill.thinkingPrompt}
          className="onora-textarea"
        />
      </div>

      <div style={{ display: 'flex', flexWrap: 'wrap', alignItems: 'center', gap: 'var(--space-2)' }}>
        <button
          type="button"
          onClick={() => setRevealed((prev) => !prev)}
          aria-expanded={revealed}
          aria-controls={answerId}
          className={revealed ? 'btn-ghost' : 'btn-primary'}
        >
          {revealed ? <IconEyeOff size={14} /> : <IconEye size={14} />}
          <span>{revealed ? 'Hide Worked Answer' : 'Reveal Worked Answer'}</span>
        </button>

        {note.length > 0 && (
          <button type="button" className="btn-ghost" onClick={handleClearNote}>
            <IconRefresh size={13} />
            <span>Clear Note</span>
          </button>
        )}
      </div>

      {revealed && (
        <div
          id={answerId}
          style={{
            padding: 'var(--space-3) var(--space-4)',
            background: 'var(--bg)',
            border: '1px solid var(--border)',
            borderLeft: '3px solid var(--success)',
            borderRadius: 'var(--radius-control-web)',
            display: 'flex',
            flexDirection: 'column',
            gap: 'var(--space-3)',
          }}
        >
          <div
            style={{
              padding: 'var(--space-2) var(--space-3)',
              background: 'var(--header-bg)',
              color: 'var(--header-text)',
              borderRadius: 'var(--radius-badge)',
              overflowX: 'auto',
            }}
          >
            <code className="onora-mono" style={{ color: 'var(--header-accent)' }}>
              {drill.concreteSpec}
            </code>
          </div>

          <div>
            <div className="onora-kicker" style={{ color: 'var(--success)' }}>
              WORKED ANSWER
            </div>
            <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
              {drill.workedAnswer}
            </p>
          </div>

          <div style={{ paddingTop: 'var(--space-2)', borderTop: '1px solid var(--border)' }}>
            <div className="onora-kicker" style={{ color: 'var(--warning)' }}>
              KEY TRADE-OFF
            </div>
            <p className="onora-body-s" style={{ margin: '4px 0 0', color: 'var(--text)' }}>
              {drill.tradeoff}
            </p>
          </div>
        </div>
      )}
    </section>
  );
}

export default InterviewPracticeCard;
