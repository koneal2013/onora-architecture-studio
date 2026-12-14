import {
  darkTokens,
  lightTokens,
  providerPalette,
  resolveOnoraColor,
  scrim,
  statusDark,
  statusLight,
} from '../theme/onoraTokens';
import type { NodeCategory, PacketKind, PacketSpecMeta, ThemeMode } from '../types/game';

export interface RgbColor {
  r: number;
  g: number;
  b: number;
}

export function parseHexRgb(hex: string): RgbColor {
  const clean = hex.trim().replace(/^#/, '');
  if (clean.length === 3) {
    const r = Number.parseInt(clean[0] + clean[0], 16);
    const g = Number.parseInt(clean[1] + clean[1], 16);
    const b = Number.parseInt(clean[2] + clean[2], 16);
    if (!Number.isNaN(r) && !Number.isNaN(g) && !Number.isNaN(b)) {
      return { r, g, b };
    }
  } else if (clean.length >= 6) {
    const r = Number.parseInt(clean.slice(0, 2), 16);
    const g = Number.parseInt(clean.slice(2, 4), 16);
    const b = Number.parseInt(clean.slice(4, 6), 16);
    if (!Number.isNaN(r) && !Number.isNaN(g) && !Number.isNaN(b)) {
      return { r, g, b };
    }
  }
  return { r: 19, g: 36, b: 28 };
}

function toHexByte(n: number): string {
  return Math.max(0, Math.min(255, Math.round(n)))
    .toString(16)
    .padStart(2, '0')
    .toUpperCase();
}

export function mixHex(hexA: string, hexB: string, ratioB: number): string {
  const t = Math.max(0, Math.min(1, ratioB));
  const a = parseHexRgb(hexA);
  const b = parseHexRgb(hexB);
  const r = a.r + (b.r - a.r) * t;
  const g = a.g + (b.g - a.g) * t;
  const bl = a.b + (b.b - a.b) * t;
  return `#${toHexByte(r)}${toHexByte(g)}${toHexByte(bl)}`;
}

export function hexWithAlpha(hex: string, alpha: number): string {
  const { r, g, b } = parseHexRgb(hex);
  const clamped = Math.max(0, Math.min(1, alpha));
  return `rgba(${r}, ${g}, ${b}, ${clamped.toFixed(3)})`;
}

export interface CanvasThemePalette {
  mode: ThemeMode;
  isLight: boolean;
  voidBg: string;
  floor: string;
  gridLine: string;
  boardBorder: string;
  axisText: string;
  groundShadow: string;
  outline: string;

  gold: string;
  goldOnSolid: string;
  goldSoft: string;
  goldLine: string;
  roseGold: string;

  success: string;
  warning: string;
  danger: string;
  dangerHover: string;
  info: string;
  onStatus: string;

  providerCoach: string;
  providerPhysician: string;
  providerAdmin: string;
  providerDesk: string;
  providerSlot5: string;
  providerSlot6: string;

  roadCasing: string;
  packetSpecular: string;
  packetRib: string;

  chipTop: string;
  chipBase: string;
  chipShadow: string;
  chipBorder: string;
  sourceTop: string;
  downTop: string;
  downIconInk: string;
  iconInk: string;
  iconMuted: string;
  iconMutedDown: string;
  queueSlotFill: string;
  cacheBoltFill: string;
  cacheBoltFillDown: string;
  mutedText: string;
  track: string;

  hoverGuideFill: string;
  ghostWire: string;
  placeValidFill: string;
  placeInvalidFill: string;
  selectTileHoverFill: string;
  wirePreviewCore: string;

  plaqueBg: string;
  plaqueBorder: string;
  plaqueInk: string;
  plaqueShadow: string;
  scrim: string;
}

const LIGHT_CANVAS_PALETTE: CanvasThemePalette = {
  mode: 'light',
  isLight: true,
  voidBg: mixHex(lightTokens.bg, lightTokens.border, 0.55),
  floor: lightTokens.bg,
  gridLine: lightTokens.border,
  boardBorder: mixHex(lightTokens.border, lightTokens.muted, 0.35),
  axisText: lightTokens.muted,
  groundShadow: hexWithAlpha(lightTokens.text, 0.14),
  outline: lightTokens.card,

  gold: lightTokens.accent,
  goldOnSolid: lightTokens.onAccent,
  goldSoft: lightTokens.accentSoft,
  goldLine: lightTokens.accentLine,
  roseGold: lightTokens.accent2,

  success: statusLight.success,
  warning: statusLight.warning,
  danger: statusLight.danger,
  dangerHover: mixHex(statusLight.danger, lightTokens.text, 0.14),
  info: statusLight.info,
  onStatus: statusLight.onStatus,

  providerCoach: providerPalette.coach,
  providerPhysician: providerPalette.physician,
  providerAdmin: providerPalette.admin,
  providerDesk: providerPalette.desk,
  providerSlot5: providerPalette.slot5,
  providerSlot6: providerPalette.slot6,

  roadCasing: lightTokens.card,
  packetSpecular: lightTokens.card,
  packetRib: hexWithAlpha(lightTokens.text, 0.28),

  chipTop: lightTokens.card,
  chipBase: mixHex(lightTokens.card, lightTokens.bg, 0.4),
  chipShadow: hexWithAlpha(lightTokens.text, 0.11),
  chipBorder: lightTokens.border,
  sourceTop: mixHex(lightTokens.card, lightTokens.bg, 0.52),
  downTop: mixHex(lightTokens.card, statusLight.danger, 0.09),
  downIconInk: lightTokens.muted,
  iconInk: lightTokens.text,
  iconMuted: lightTokens.muted,
  iconMutedDown: mixHex(lightTokens.muted, lightTokens.border, 0.35),
  queueSlotFill: lightTokens.track,
  cacheBoltFill: lightTokens.accentSoft,
  cacheBoltFillDown: hexWithAlpha(lightTokens.muted, 0.16),
  mutedText: lightTokens.muted,
  track: lightTokens.track,

  hoverGuideFill: hexWithAlpha(lightTokens.accent, 0.045),
  ghostWire: lightTokens.accent,
  placeValidFill: hexWithAlpha(lightTokens.accent, 0.1),
  placeInvalidFill: statusLight.dangerSoft,
  selectTileHoverFill: hexWithAlpha(lightTokens.text, 0.03),
  wirePreviewCore: lightTokens.card,

  plaqueBg: lightTokens.card,
  plaqueBorder: lightTokens.border,
  plaqueInk: lightTokens.text,
  plaqueShadow: hexWithAlpha(lightTokens.text, 0.16),
  scrim: scrim.light,
};

const DARK_CANVAS_PALETTE: CanvasThemePalette = {
  mode: 'dark',
  isLight: false,
  voidBg: mixHex(darkTokens.bg, darkTokens.onAccent, 0.25),
  floor: darkTokens.bg,
  gridLine: darkTokens.border,
  boardBorder: darkTokens.track,
  axisText: darkTokens.muted,
  groundShadow: hexWithAlpha(darkTokens.onAccent, 0.65),
  outline: darkTokens.bg,

  gold: darkTokens.accent,
  goldOnSolid: darkTokens.onAccent,
  goldSoft: darkTokens.accentSoft,
  goldLine: darkTokens.accentLine,
  roseGold: darkTokens.accent2,

  success: statusDark.success,
  warning: statusDark.warning,
  danger: statusDark.danger,
  dangerHover: mixHex(statusDark.danger, darkTokens.text, 0.14),
  info: statusDark.info,
  onStatus: statusDark.onStatus,

  providerCoach: providerPalette.coach,
  providerPhysician: providerPalette.physician,
  providerAdmin: providerPalette.admin,
  providerDesk: providerPalette.desk,
  providerSlot5: providerPalette.slot5,
  providerSlot6: providerPalette.slot6,

  roadCasing: mixHex(darkTokens.bg, darkTokens.card, 0.35),
  packetSpecular: darkTokens.text,
  packetRib: hexWithAlpha(darkTokens.onAccent, 0.42),

  chipTop: darkTokens.card,
  chipBase: mixHex(darkTokens.card, darkTokens.bg, 0.45),
  chipShadow: hexWithAlpha(darkTokens.onAccent, 0.52),
  chipBorder: darkTokens.border,
  sourceTop: mixHex(darkTokens.card, darkTokens.track, 0.35),
  downTop: mixHex(darkTokens.card, statusDark.danger, 0.16),
  downIconInk: darkTokens.muted,
  iconInk: darkTokens.text,
  iconMuted: darkTokens.muted,
  iconMutedDown: mixHex(darkTokens.muted, darkTokens.bg, 0.35),
  queueSlotFill: darkTokens.track,
  cacheBoltFill: darkTokens.accentSoft,
  cacheBoltFillDown: hexWithAlpha(darkTokens.muted, 0.16),
  mutedText: darkTokens.muted,
  track: darkTokens.track,

  hoverGuideFill: hexWithAlpha(darkTokens.accent, 0.04),
  ghostWire: darkTokens.accent,
  placeValidFill: hexWithAlpha(darkTokens.accent, 0.12),
  placeInvalidFill: statusDark.dangerSoft,
  selectTileHoverFill: hexWithAlpha(darkTokens.text, 0.03),
  wirePreviewCore: darkTokens.text,

  plaqueBg: darkTokens.card,
  plaqueBorder: darkTokens.track,
  plaqueInk: darkTokens.text,
  plaqueShadow: hexWithAlpha(darkTokens.onAccent, 0.65),
  scrim: scrim.dark,
};

export const CANVAS_PALETTES: Readonly<Record<ThemeMode, CanvasThemePalette>> = {
  light: LIGHT_CANVAS_PALETTE,
  dark: DARK_CANVAS_PALETTE,
};

export function getCanvasPalette(theme: ThemeMode): CanvasThemePalette {
  return CANVAS_PALETTES[theme];
}

const CATEGORY_FALLBACK_TOKEN: Readonly<Record<NodeCategory, string>> = {
  source: 'accent',
  edge: 'provider-physician',
  compute: 'provider-coach',
  async: 'provider-6',
  data: 'provider-5',
  reliability: 'provider-desk',
};

/**
 * Resolves a node's accent color strictly through Onora tokens.
 * Respects Two-Golds law: if a token maps to gold on cream, returns light accent (#B8932E);
 * on forest, returns dark accent (#C9A24A).
 */
export function resolveNodeAccentColor(
  accentToken: string | undefined,
  category: NodeCategory,
  theme: ThemeMode,
): string {
  const token = accentToken && accentToken.trim().length > 0
    ? accentToken.trim()
    : CATEGORY_FALLBACK_TOKEN[category];
  if (token === 'provider-coach' && theme === 'light') {
    return lightTokens.accent;
  }
  return resolveOnoraColor(token, theme);
}

/**
 * Resolves a packet kind's primary fill color using curriculum PacketSpecMeta when present,
 * falling back to Onora's categorical + warm-retuned status palette.
 */
export function resolvePacketColor(
  kind: PacketKind,
  theme: ThemeMode,
  packetSpecs?: Partial<Record<PacketKind, PacketSpecMeta>>,
): string {
  const specToken = packetSpecs?.[kind]?.colorToken;
  if (specToken) {
    if (specToken === 'provider-coach' && theme === 'light') {
      return lightTokens.accent;
    }
    return resolveOnoraColor(specToken, theme);
  }
  const palette = CANVAS_PALETTES[theme];
  switch (kind) {
    case 'read':
      return palette.providerPhysician;
    case 'write':
      return palette.providerSlot6;
    case 'static':
      return palette.providerDesk;
    case 'freight_truck':
      return palette.warning;
    case 'chunk':
      return palette.gold;
    case 'realtime':
      return palette.info;
    case 'celebrity':
      return palette.providerAdmin;
    case 'payment':
      return palette.gold;
    case 'attack':
      return palette.danger;
  }
}

export function getTrafficLoadColor(loadRatio: number, palette: CanvasThemePalette): string {
  if (loadRatio >= 0.9) return palette.danger;
  if (loadRatio >= 0.65) return palette.warning;
  return palette.success;
}

export const CANVAS_FONTS = {
  ui: '"Montserrat", "Helvetica Neue", sans-serif',
  mono: '"IBM Plex Mono", ui-monospace, monospace',
  display: '"Cormorant Garamond", Georgia, serif',
  body: '"Lora", Georgia, serif',
} as const;
