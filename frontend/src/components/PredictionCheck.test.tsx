import React from 'react';
import { describe, expect, it } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import type { MissionPrediction } from '../types/game';
import {
  INITIAL_PREDICTION_CHECK_STATE,
  PredictionCheck,
  predictionCheckReducer,
} from './PredictionCheck';

const SAMPLE_PREDICTION: MissionPrediction = {
  missionId: 'L3',
  prompt: 'Before adding Valkey Cache-Aside, what happens to PostgreSQL 16 under 320 read req/s?',
  correctOptionId: 'opt-b',
  options: [
    {
      id: 'opt-a',
      label: 'The Go API tier drops requests before they reach Postgres.',
      feedback: 'Four Go API instances can accept 360 req/s; the bottleneck is downstream.',
    },
    {
      id: 'opt-b',
      label: 'A single Lv1 PostgreSQL primary saturates at ~130 req/s and spikes p99 latency.',
      feedback: 'Correct. Repeated vitality chart reads saturate Postgres until Cache-Aside absorbs 75%+.',
    },
    {
      id: 'opt-c',
      label: 'Load balancer throughput caps out at 200 req/s.',
      feedback: 'The L7 reverse proxy handles 1,000 req/s easily.',
    },
  ],
};

describe('predictionCheckReducer', () => {
  it('tracks selection and retry independently per mission', () => {
    const s1 = predictionCheckReducer(INITIAL_PREDICTION_CHECK_STATE, {
      type: 'select',
      missionId: 'L3',
      optionId: 'opt-a',
    });
    expect(s1.selectedByMission.L3).toBe('opt-a');

    const s2 = predictionCheckReducer(s1, { type: 'retry', missionId: 'L3' });
    expect(s2.selectedByMission.L3).toBeNull();

    const s3 = predictionCheckReducer(s2, { type: 'toggle_collapse', missionId: 'L3' });
    expect(s3.collapsedByMission.L3).toBe(true);
  });
});

describe('PredictionCheck', () => {
  it('shows diagnostic feedback for wrong and right answers and supports retry', () => {
    render(<PredictionCheck missionId="L3" prediction={SAMPLE_PREDICTION} />);

    const optA = screen.getByRole('button', { name: /Go API tier drops/i });
    const optB = screen.getByRole('button', { name: /Lv1 PostgreSQL primary saturates/i });

    fireEvent.click(optA);
    expect(screen.getByText(/Revisit Trade-Off/i)).toBeTruthy();
    expect(screen.getByText(/bottleneck is downstream/i)).toBeTruthy();

    fireEvent.click(screen.getByRole('button', { name: /Retry/i }));
    expect(screen.queryByText(/Revisit Trade-Off/i)).toBeNull();

    fireEvent.click(optB);
    expect(screen.getByText(/Sound Reasoning/i)).toBeTruthy();
    expect(screen.getByText(/^Correct$/)).toBeTruthy();
  });

  it('supports keyboard arrow navigation between options', () => {
    render(<PredictionCheck missionId="L3" prediction={SAMPLE_PREDICTION} />);
    const optA = screen.getByRole('button', { name: /Go API tier drops/i });
    const optB = screen.getByRole('button', { name: /Lv1 PostgreSQL primary saturates/i });
    optA.focus();
    fireEvent.keyDown(optA, { key: 'ArrowDown' });
    expect(document.activeElement).toBe(optB);
  });
});
