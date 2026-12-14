import React from 'react';
import { describe, expect, it } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import type { GlossaryTerm } from '../types/game';
import {
  LessonTerms,
  RichText,
  computeLessonTipPosition,
} from './LessonTerms';

const SAMPLE_GLOSSARY: GlossaryTerm[] = [
  {
    name: 'Cache-Aside',
    aliases: ['cache aside'],
    meaning: 'Application checks fast memory first, then loads PostgreSQL on a miss.',
    example: 'Onora Care Portal reads member vitality summaries from Valkey before querying PG16.',
    onoraNote: 'Pair with Go singleflight to prevent morning stampedes.',
  },
  {
    name: 'p99',
    aliases: ['p99 latency'],
    meaning: '99 out of 100 requests finish faster than this duration.',
    example: 'Care Portal schedule queries target p99 under 125ms.',
  },
];

describe('computeLessonTipPosition', () => {
  it('places tooltip below anchor when vertical room exists and clamps horizontally', () => {
    const pos = computeLessonTipPosition(
      { left: 6, top: 40, right: 86, bottom: 60, width: 80, height: 20 },
      { width: 300, height: 120 },
      { width: 1024, height: 768 },
    );
    expect(pos.placement).toBe('bottom');
    expect(pos.left).toBe(12);
    expect(pos.top).toBe(70);
    expect(pos.arrowLeft).toBeGreaterThanOrEqual(18);
  });

  it('flips tooltip above anchor when near the bottom viewport edge', () => {
    const pos = computeLessonTipPosition(
      { left: 300, top: 700, right: 420, bottom: 724, width: 120, height: 24 },
      { width: 280, height: 140 },
      { width: 1024, height: 768 },
    );
    expect(pos.placement).toBe('top');
    expect(pos.top).toBe(550);
  });
});

describe('LessonTerms & RichText', () => {
  it('parses bold markers and highlights only the first occurrence per paragraph', () => {
    render(
      <LessonTerms glossary={SAMPLE_GLOSSARY}>
        <p>
          <RichText text="Use **Cache-Aside** to keep p99 low. Repeated cache aside mentions stay plain." />
        </p>
      </LessonTerms>,
    );

    const termButtons = screen.getAllByRole('button');
    expect(termButtons).toHaveLength(2);
    expect(termButtons[0].textContent).toBe('Cache-Aside');
    expect(termButtons[1].textContent).toBe('p99');
  });

  it('opens a portal tooltip with Onora example on click and closes on Escape', () => {
    render(
      <LessonTerms glossary={SAMPLE_GLOSSARY}>
        <p>
          <RichText text="Enable Cache-Aside for fast vitality chart reads." />
        </p>
      </LessonTerms>,
    );

    const trigger = screen.getByRole('button', { name: 'Cache-Aside' });
    fireEvent.click(trigger);

    const tooltip = screen.getByRole('tooltip');
    expect(tooltip.textContent).toContain('Cache-Aside');
    expect(tooltip.textContent).toContain('Onora Care Portal reads member vitality summaries');
    expect(tooltip.textContent).toContain('singleflight');

    fireEvent.keyDown(window, { key: 'Escape' });
    expect(screen.queryByRole('tooltip')).toBeNull();
  });
});
