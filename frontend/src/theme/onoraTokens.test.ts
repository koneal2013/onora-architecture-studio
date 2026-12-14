import { describe, expect, it } from 'vitest';
import {
  darkTokens,
  formatCurrencyWhole,
  formatHourlyCost,
  lightTokens,
  providerPaletteList,
  resolveOnoraColor,
  statusDark,
  statusLight,
  vitalityBand,
} from './onoraTokens';

describe('Onora Design System tokens', () => {
  it('enforces the Two-Golds Law and deep forest onAccent', () => {
    expect(lightTokens.accent).toBe('#B8932E');
    expect(darkTokens.accent).toBe('#C9A24A');
    expect(lightTokens.onAccent).toBe('#13241C');
    expect(darkTokens.onAccent).toBe('#13241C');
    expect(lightTokens.bg).toBe('#F6F1E7');
    expect(darkTokens.bg).toBe('#13241C');
  });

  it('uses the locked warm-retuned status palette', () => {
    expect(statusLight.success).toBe('#38714E');
    expect(statusLight.warning).toBe('#9E5A1C');
    expect(statusLight.danger).toBe('#A23A2C');
    expect(statusLight.info).toBe('#4A6B8C');
    expect(statusDark.success).toBe('#86BD97');
    expect(statusDark.warning).toBe('#DFA36A');
    expect(statusDark.danger).toBe('#DE8D7E');
    expect(statusDark.info).toBe('#93B2CE');
  });

  it('exports all 6 provider slots and resolves color tokens by surface mode', () => {
    expect(providerPaletteList).toHaveLength(6);
    expect(resolveOnoraColor('accent', 'light')).toBe('#B8932E');
    expect(resolveOnoraColor('accent', 'dark')).toBe('#C9A24A');
    expect(resolveOnoraColor('provider-physician', 'light')).toBe('#7E9BB8');
  });

  it('formats currency and vitality bands per Onora brand law', () => {
    expect(vitalityBand(44)).toBe('danger');
    expect(vitalityBand(52)).toBe('accent');
    expect(vitalityBand(64)).toBe('success');
    expect(formatHourlyCost(60)).toBe('$60/hr');
    expect(formatHourlyCost(60.5)).toBe('$60.50/hr');
    expect(formatHourlyCost(null)).toBe('—');
    expect(formatCurrencyWhole(1499)).toBe('$1,499');
  });
});
