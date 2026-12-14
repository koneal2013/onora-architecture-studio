import { describe, expect, it } from 'vitest';
import { createSoundEngine } from './sound';

describe('soundEngine', () => {
  it('toggles enabled state and safely no-ops in headless/jsdom environments without throwing', () => {
    const engine = createSoundEngine();
    expect(engine.isEnabled()).toBe(true);

    expect(() => engine.play('place')).not.toThrow();
    expect(() => engine.play('connect')).not.toThrow();
    expect(() => engine.play('delete')).not.toThrow();
    expect(() => engine.play('split')).not.toThrow();
    expect(() => engine.play('repair')).not.toThrow();
    expect(() => engine.play('fault')).not.toThrow();
    expect(() => engine.play('complete')).not.toThrow();
    expect(() => engine.play('mission_complete')).not.toThrow();
    expect(() => engine.play('toggle')).not.toThrow();

    engine.setEnabled(false);
    expect(engine.isEnabled()).toBe(false);
    expect(() => engine.playPlace()).not.toThrow();
  });
});
