import { describe, expect, it } from 'vitest';
import type { CityEdge, CityNode } from '../types/game';
import { computeDnsHandoffSignals, hitTestDnsClientBadge, type PolylineLike } from './dnsHandoff';
import { buildOrthogonalBeltRoute } from './packetRenderer';

function makeNode(id: string, kind: CityNode['kind'], gridX: number, gridY: number, status: CityNode['status'] = 'healthy'): CityNode {
  return {
    id,
    kind,
    gridX,
    gridY,
    tier: 1,
    health: status === 'down' ? 0 : 100,
    status,
    loadRatio: 0.2,
    acceptRatio: 1,
    offeredQps: 50,
    effectiveCapQps: 500,
    effectiveLatMs: 8,
    queueDepth: 0,
    processedCount: 100,
    droppedCount: 0,
    blockedCount: 0,
    cacheHits: 0,
    cacheMisses: 0,
    chunksCreated: 0,
    repairProgress: 0,
    pulseIntensity: 0,
    config: {},
  };
}

describe('dnsHandoff', () => {
  const cam = { originX: 40, originY: 40, zoom: 1 };

  it('places incoming ⇄ IP lookup badge and post-DNS CLIENT → IP handoff badge', () => {
    const nodes: CityNode[] = [
      makeNode('inet', 'internet', 0, 2),
      makeNode('dns', 'dns', 3, 2),
      makeNode('lb', 'load_balancer', 6, 2),
      makeNode('cdn', 'cdn', 6, 0),
    ];
    const edges: CityEdge[] = [
      { id: 'e1', from: 'inet', to: 'dns', utilization: 0.2, edgeQps: 120, activePackets: 2 },
      { id: 'e2', from: 'dns', to: 'lb', utilization: 0.2, edgeQps: 80, activePackets: 2 },
      { id: 'e3', from: 'dns', to: 'cdn', utilization: 0.2, edgeQps: 40, activePackets: 1 },
    ];

    const occupied = new Set(nodes.map((n) => `${n.gridX},${n.gridY}`));
    const routes = new Map<string, PolylineLike>();
    for (const edge of edges) {
      const f = nodes.find((n) => n.id === edge.from)!;
      const t = nodes.find((n) => n.id === edge.to)!;
      routes.set(
        edge.id,
        buildOrthogonalBeltRoute(f.gridX, f.gridY, t.gridX, t.gridY, cam, occupied, 12, 24, 0, 1, 0),
      );
    }

    const signals = computeDnsHandoffSignals(nodes, edges, routes, cam);
    expect(signals.lookupBadges).toHaveLength(1);
    expect(signals.lookupBadges[0].edgeId).toBe('e1');
    expect(signals.lookupBadges[0].label).toBe('⇄ IP');
    expect(signals.lookupBadges[0].isDown).toBe(false);

    expect(signals.clientBadges).toHaveLength(1);
    expect(signals.clientBadges[0].dnsNodeId).toBe('dns');
    expect(signals.clientBadges[0].label).toBe('CLIENT → IP');
    expect(signals.clientBadges[0].targetCount).toBe(2);

    const hit = hitTestDnsClientBadge(
      signals.clientBadges[0].x,
      signals.clientBadges[0].y,
      signals.clientBadges,
    );
    expect(hit?.dnsNodeId).toBe('dns');
    expect(hitTestDnsClientBadge(-999, -999, signals.clientBadges)).toBeNull();
  });

  it('lifts CLIENT badge with stem anchor on tight 1-tile adjacent DNS -> LB link', () => {
    const nodes: CityNode[] = [
      makeNode('dns', 'dns', 3, 3),
      makeNode('lb', 'load_balancer', 4, 3),
    ];
    const edges: CityEdge[] = [
      { id: 'e_tight', from: 'dns', to: 'lb', utilization: 0.3, edgeQps: 100, activePackets: 2 },
    ];
    const occupied = new Set(nodes.map((n) => `${n.gridX},${n.gridY}`));
    const routes = new Map<string, PolylineLike>([
      ['e_tight', buildOrthogonalBeltRoute(3, 3, 4, 3, cam, occupied, 12, 24, 0, 1, 0)],
    ]);

    const signals = computeDnsHandoffSignals(nodes, edges, routes, cam);
    expect(signals.clientBadges).toHaveLength(1);
    expect(signals.clientBadges[0].label).toBe('CLIENT');
    expect(signals.clientBadges[0].anchorX).toBeDefined();
    expect(signals.clientBadges[0].anchorY).toBeDefined();
  });

  it('suppresses DNS badges below minimum readable zoom', () => {
    const nodes: CityNode[] = [
      makeNode('inet', 'internet', 0, 2),
      makeNode('dns', 'dns', 3, 2),
      makeNode('lb', 'load_balancer', 6, 2),
    ];
    const edges: CityEdge[] = [
      { id: 'e1', from: 'inet', to: 'dns', utilization: 0.2, edgeQps: 100, activePackets: 2 },
      { id: 'e2', from: 'dns', to: 'lb', utilization: 0.2, edgeQps: 100, activePackets: 2 },
    ];
    const lowZoomCam = { originX: 10, originY: 10, zoom: 0.3 };
    const routes = new Map<string, PolylineLike>();
    for (const edge of edges) {
      const f = nodes.find((n) => n.id === edge.from)!;
      const t = nodes.find((n) => n.id === edge.to)!;
      routes.set(
        edge.id,
        buildOrthogonalBeltRoute(f.gridX, f.gridY, t.gridX, t.gridY, lowZoomCam, new Set(), 12, 24, 0, 1, 0),
      );
    }

    const signals = computeDnsHandoffSignals(nodes, edges, routes, lowZoomCam);
    expect(signals.lookupBadges).toHaveLength(0);
    expect(signals.clientBadges).toHaveLength(0);
  });
});
