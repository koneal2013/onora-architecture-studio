import React from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import type { InterviewPracticeDrill } from '../types/game';
import { InterviewPracticeCard } from './InterviewPracticeCard';

const SAMPLE_DRILL: InterviewPracticeDrill = {
  missionId: 'L5',
  stepNumber: 5,
  skill: 'schema-index',
  focusLabel: 'Read Model & Replicas',
  productAction: 'Dr. Elena Vasquez opens the morning 80-member Vitality Roster in Care Portal.',
  prompt: 'How do you prevent stale replica lag from confusing a coach immediately after updating a member chart?',
  thinkingPrompt: 'Consider read-your-writes routing or session LSN tracking…',
  concreteSpec: 'SET LOCAL app.current_tenant_id = $1; -- route writer session to primary for 3s window',
  workedAnswer: 'Pin write-actor sessions to primary Postgres for a short read-your-writes window while offloading roster reads to replicas.',
  tradeoff: 'Primary takes slightly more read load after writes, trading a small primary cost for deterministic clinical UX.',
};

describe('InterviewPracticeCard', () => {
  it('hides the worked answer initially, tracks scratchpad notes, and reveals on click', () => {
    const onNoteChange = vi.fn();
    render(<InterviewPracticeCard drill={SAMPLE_DRILL} totalSteps={15} onNoteChange={onNoteChange} />);

    expect(screen.getByText('05/15')).toBeTruthy();
    expect(screen.queryByText(/^Worked Answer$/i)).toBeNull();
    expect(screen.queryByText(/SET LOCAL app\.current_tenant_id/i)).toBeNull();

    const textarea = screen.getByRole('textbox');
    fireEvent.change(textarea, { target: { value: 'Route writer to primary for 3s' } });
    expect(onNoteChange).toHaveBeenLastCalledWith('Route writer to primary for 3s');
    expect(screen.getByText(/Ready to compare/i)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /Reveal Worked Answer/i }));
    expect(screen.getByText(/^Worked Answer$/i)).toBeTruthy();
    expect(screen.getByText(/SET LOCAL app.current_tenant_id/i)).toBeTruthy();
    expect(screen.getByText(/Key Trade-Off/i)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /Clear Note/i }));
    expect((textarea as HTMLTextAreaElement).value).toBe('');
  });

  it('renders LAB badge when stepNumber is omitted', () => {
    render(<InterviewPracticeCard drill={{ ...SAMPLE_DRILL, stepNumber: undefined }} />);
    expect(screen.getByText('LAB')).toBeTruthy();
  });
});
