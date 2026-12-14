import { describe, expect, it } from 'vitest';
import { statusDark, statusLight } from '../theme/onoraTokens';
import { routeTraffic, trafficColors } from './traffic';

describe('traffic routing severity & Onora palette compliance', () => {
  it('uses Onora warm-retuned status tokens in both themes', () => {
    expect(trafficColors.light.clear).toBe(statusLight.success);
    expect(trafficColors.light.busy).toBe(statusLight.warning);
    expect(trafficColors.light.jam).toBe(statusLight.danger);
    expect(trafficColors.light.broken).toBe(statusLight.danger);

    expect(trafficColors.dark.clear).toBe(statusDark.success);
    expect(trafficColors.dark.busy).toBe(statusDark.warning);
    expect(trafficColors.dark.jam).toBe(statusDark.danger);
    expect(trafficColors.dark.broken).toBe(statusDark.danger);
  });

  it('returns broken when edge is severed or either endpoint is down', () => {
    expect(
      routeTraffic(
        { utilization: 0.5, activePackets: 4, severed: true },
        { status: 'healthy' },
        { status: 'healthy', loadRatio: 0.4 },
      ),
    ).toEqual({ road: 'broken', arrival: 'broken' });

    expect(
      routeTraffic(
        { utilization: 0.5, activePackets: 4 },
        { status: 'down' },
        { status: 'healthy', loadRatio: 0.4 },
      ),
    ).toEqual({ road: 'broken', arrival: 'broken' });

    expect(
      routeTraffic(
        { utilization: 0.5, activePackets: 4 },
        { status: 'healthy' },
        { status: 'down', loadRatio: 1 },
      ),
    ).toEqual({ road: 'broken', arrival: 'broken' });
  });

  it('returns idle when an edge carries zero traffic', () => {
    expect(
      routeTraffic(
        { utilization: 0, activePackets: 0, edgeQps: 0 },
        { status: 'healthy' },
        { status: 'healthy', loadRatio: 0 },
      ),
    ).toEqual({ road: 'idle', arrival: 'idle' });
  });

  it('distinguishes clear link segments from receiving-end target bottlenecks', () => {
    // Low edge utilization feeding an overloaded target -> clear road, jam arrival
    expect(
      routeTraffic(
        { utilization: 0.35, activePackets: 3, edgeQps: 90 },
        { status: 'healthy' },
        { status: 'stressed', loadRatio: 1.05 },
      ),
    ).toEqual({ road: 'clear', arrival: 'jam' });

    // Busy edge feeding a healthy target
    expect(
      routeTraffic(
        { utilization: 0.72, activePackets: 6, edgeQps: 210 },
        { status: 'healthy' },
        { status: 'healthy', loadRatio: 0.45 },
      ),
    ).toEqual({ road: 'busy', arrival: 'busy' });

    // Degraded target forces slow arrival even if loadRatio is moderate
    expect(
      routeTraffic(
        { utilization: 0.3, activePackets: 2 },
        { status: 'healthy' },
        { status: 'degraded', loadRatio: 0.5 },
      ),
    ).toEqual({ road: 'clear', arrival: 'slow' });

    // Low target acceptRatio signals backpressure at receiving end
    expect(
      routeTraffic(
        { utilization: 0.4, activePackets: 3, edgeQps: 120 },
        { status: 'healthy' },
        { status: 'stressed', loadRatio: 0.6, acceptRatio: 0.4 },
      ),
    ).toEqual({ road: 'clear', arrival: 'jam' });
  });
});
