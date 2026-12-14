import { darkTokens, lightTokens, statusDark, statusLight } from '../theme/onoraTokens';
import type { CityEdge, CityNode } from '../types/game';
import { mixHex } from './canvasTheme';

/**
 * Map-style route traffic severity colors sourced strictly from Onora warm-retuned status tokens.
 * - idle: quiet muted slate-sage (no traffic)
 * - clear: warm-retuned success green
 * - busy: warm copper warning
 * - slow: copper-to-brick transition
 * - jam / broken: warm brick danger
 */
export const trafficColors = {
  light: {
    idle: mixHex(lightTokens.muted, lightTokens.border, 0.25),
    clear: statusLight.success,
    busy: statusLight.warning,
    slow: mixHex(statusLight.warning, statusLight.danger, 0.55),
    jam: statusLight.danger,
    broken: statusLight.danger,
  },
  dark: {
    idle: mixHex(darkTokens.muted, darkTokens.track, 0.35),
    clear: statusDark.success,
    busy: statusDark.warning,
    slow: mixHex(statusDark.warning, statusDark.danger, 0.55),
    jam: statusDark.danger,
    broken: statusDark.danger,
  },
} as const;

export type Flow = keyof typeof trafficColors.light;

function severity(load: number): Flow {
  if (load >= 1) return 'jam';
  if (load >= 0.9) return 'slow';
  if (load >= 0.65) return 'busy';
  return 'clear';
}

/**
 * Computes independent segment (`road`) vs receiving-end (`arrival`) traffic severity
 * so learners immediately spot whether congestion is on the link or at the receiving node.
 */
export function routeTraffic(
  edge: Pick<CityEdge, 'utilization' | 'activePackets' | 'severed'> & {
    edgeQps?: number;
  },
  source: Pick<CityNode, 'status'>,
  target: Pick<CityNode, 'status' | 'loadRatio'> & {
    acceptRatio?: number;
  },
): { road: Flow; arrival: Flow } {
  if (edge.severed || source.status === 'down' || target.status === 'down') {
    return { road: 'broken', arrival: 'broken' };
  }
  const hasTraffic =
    edge.utilization > 0 ||
    edge.activePackets > 0 ||
    (typeof edge.edgeQps === 'number' && edge.edgeQps > 0);
  if (!hasTraffic) {
    return { road: 'idle', arrival: 'idle' };
  }

  const load = Math.max(edge.utilization, source.status === 'degraded' ? 0.9 : 0);
  const rejectPressure =
    typeof target.acceptRatio === 'number' && target.acceptRatio < 0.85
      ? target.acceptRatio < 0.55
        ? 1.0
        : 0.92
      : 0;

  return {
    road: severity(load),
    arrival: severity(
      Math.max(load, target.loadRatio, target.status === 'degraded' ? 0.9 : 0, rejectPressure),
    ),
  };
}
