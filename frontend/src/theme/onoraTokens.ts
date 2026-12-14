/**
 * Self-contained Onora Design System tokens for Canvas2D, SVG charts, and TS logic.
 * Mirrors docs/design-system/tokens/{colors,typography,spacing}.css verbatim.
 */

export type ThemeTokens = {
  bg: string;
  card: string;
  text: string;
  muted: string;
  accent: string;     // Two-Golds Law: #B8932E on cream, #C9A24A on forest
  onAccent: string;   // Always deep forest (#13241C), never white-on-gold
  accent2: string;    // Rose-gold: admin identity & 2nd chart series only
  track: string;
  border: string;
  accentSoft: string;
  accentLine: string;
};

export const lightTokens: ThemeTokens = {
  bg: '#F6F1E7',
  card: '#FFFFFF',
  text: '#13241C',
  muted: '#6E7D6F',
  accent: '#B8932E',
  onAccent: '#13241C',
  accent2: '#C98F77',
  track: '#E3E7DC',
  border: '#E6E2D2',
  accentSoft: 'rgba(184, 147, 46, 0.10)',
  accentLine: 'rgba(184, 147, 46, 0.30)',
};

export const darkTokens: ThemeTokens = {
  bg: '#13241C',
  card: '#1A3026',
  text: '#EFE7D3',
  muted: '#9DAE9E',
  accent: '#C9A24A',
  onAccent: '#13241C',
  accent2: '#C98F77',
  track: '#284536',
  border: '#223A2B',
  accentSoft: 'rgba(201, 162, 74, 0.12)',
  accentLine: 'rgba(201, 162, 74, 0.30)',
};

export const themes = { light: lightTokens, dark: darkTokens } as const;
export type OnoraThemeMode = keyof typeof themes;

export type StatusTokens = {
  success: string;
  warning: string;
  danger: string;
  info: string;
  onStatus: string;
  successSoft: string;
  warningSoft: string;
  dangerSoft: string;
  infoSoft: string;
};

export const statusLight: StatusTokens = {
  success: '#38714E',
  warning: '#9E5A1C',
  danger: '#A23A2C',
  info: '#4A6B8C',
  onStatus: '#F6F1E7',
  successSoft: 'rgba(56, 113, 78, 0.10)',
  warningSoft: 'rgba(158, 90, 28, 0.10)',
  dangerSoft: 'rgba(162, 58, 44, 0.08)',
  infoSoft: 'rgba(74, 107, 140, 0.10)',
};

export const statusDark: StatusTokens = {
  success: '#86BD97',
  warning: '#DFA36A',
  danger: '#DE8D7E',
  info: '#93B2CE',
  onStatus: '#13241C',
  successSoft: 'rgba(134, 189, 151, 0.12)',
  warningSoft: 'rgba(223, 163, 106, 0.12)',
  dangerSoft: 'rgba(222, 141, 126, 0.10)',
  infoSoft: 'rgba(147, 178, 206, 0.12)',
};

export const statusTokens = { light: statusLight, dark: statusDark } as const;

export const providerPalette = {
  coach: '#C9A24A',
  physician: '#7E9BB8',
  admin: '#C4838E',
  desk: '#7FA98C',
  slot5: '#A48BC0',
  slot6: '#C98F77',
} as const;

export const providerPaletteList = [
  providerPalette.coach,
  providerPalette.physician,
  providerPalette.admin,
  providerPalette.desk,
  providerPalette.slot5,
  providerPalette.slot6,
] as const;

export const scrim = {
  light: 'rgba(9, 24, 16, 0.45)',
  dark: 'rgba(4, 12, 8, 0.55)',
} as const;

export const shadow = {
  hover: '0 4px 16px rgba(9, 24, 16, 0.16)',
  popover: '0 8px 28px rgba(9, 24, 16, 0.22)',
  plaque: '0 12px 32px rgba(9, 24, 16, 0.35)',
} as const;

export const motion = {
  fast: 160,
  base: 280,
  slow: 600,
  count: 900,
  riseS: 14,
  riseL: 30,
} as const;

export const radius = {
  badge: 6,
  controlWeb: 8,
  surfaceWeb: 10,
  control: 12,
  surface: 16,
  sheet: 20,
  pill: 999,
} as const;

export const spacing = {
  1: 4,
  2: 8,
  3: 12,
  4: 16,
  5: 20,
  6: 24,
  8: 32,
  10: 40,
  12: 48,
} as const;

/** Vitality / health band alias: <45 danger · 45–59 accent · >=60 success */
export function vitalityBand(score: number): 'danger' | 'accent' | 'success' {
  if (score < 45) return 'danger';
  if (score < 60) return 'accent';
  return 'success';
}

/** Resolves a semantic token name (e.g. "accent", "provider-physician", "success") for Canvas2D rendering. */
export function resolveOnoraColor(tokenName: string, mode: OnoraThemeMode): string {
  const base = themes[mode];
  const st = statusTokens[mode];
  switch (tokenName) {
    case 'accent':
      return base.accent;
    case 'accent2':
      return base.accent2;
    case 'text':
      return base.text;
    case 'muted':
      return base.muted;
    case 'success':
      return st.success;
    case 'warning':
      return st.warning;
    case 'danger':
      return st.danger;
    case 'info':
      return st.info;
    case 'provider-coach':
      return providerPalette.coach;
    case 'provider-physician':
      return providerPalette.physician;
    case 'provider-admin':
      return providerPalette.admin;
    case 'provider-desk':
      return providerPalette.desk;
    case 'provider-5':
      return providerPalette.slot5;
    case 'provider-6':
      return providerPalette.slot6;
    default:
      return base.accent;
  }
}

/** Format hourly cost per Onora Brand Law (drop cents when whole; em-dash when invalid). */
export function formatHourlyCost(amount: number | null | undefined): string {
  if (amount == null || !Number.isFinite(amount)) return '—';
  const rounded = Math.round(amount * 100) / 100;
  if (Math.abs(rounded - Math.round(rounded)) < 0.005) {
    return `$${Math.round(rounded).toLocaleString('en-US')}/hr`;
  }
  return `$${rounded.toFixed(2)}/hr`;
}

export function formatCurrencyWhole(amount: number | null | undefined): string {
  if (amount == null || !Number.isFinite(amount)) return '—';
  return `$${Math.round(amount).toLocaleString('en-US')}`;
}
