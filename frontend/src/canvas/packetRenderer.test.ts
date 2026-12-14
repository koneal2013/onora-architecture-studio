import { describe, expect, it } from 'vitest';
import type { CityEdge, CityNode, SimEvent } from '../types/game';
import { getCanvasPalette } from './canvasTheme';
import { MAX_VISUAL_PACKETS, PacketParticleSystem } from './packetRenderer';

function makeNode(id: string, kind: CityNode['kind'], gridX: number, gridY: number, status: CityNode['status'] = 'healthy'): CityNode {
  return {
    id,
    kind,
    gridX,
    gridY,
    tier: 1,
    health: status === 'down' ? 0 : 100,
    status,
    loadRatio: 0.3,
    acceptRatio: 1,
    offeredQps: 100,
    effectiveCapQps: 400,
    effectiveLatMs: 12,
    queueDepth: 0,
    processedCount: 0,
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

describe('PacketParticleSystem', () => {
  it('spawns deterministic packets from Go edge telemetry and enforces the 220 cap', () => {
    const sys = new PacketParticleSystem();
    const nodes: CityNode[] = [
      makeNode('src', 'internet', 0, 2),
      makeNode('api', 'app_server', 3, 2),
      makeNode('db', 'sql_db', 6, 2),
    ];
    const edges: CityEdge[] = [
      {
        id: 'e1',
        from: 'src',
        to: 'api',
        utilization: 0.5,
        edgeQps: 420,
        activePackets: 12,
        packetBreakdown: { read: 240, write: 120, attack: 60 },
      },
      {
        id: 'e2',
        from: 'api',
        to: 'db',
        utilization: 0.4,
        edgeQps: 300,
        activePackets: 8,
        dominantPacketKind: 'write',
      },
    ];

    for (let i = 0; i < 40; i += 1) {
      sys.step(0.05, true, 1, nodes, edges, {});
    }

    expect(sys.packets.length).toBeGreaterThan(0);
    expect(sys.packets.length).toBeLessThanOrEqual(MAX_VISUAL_PACKETS);

    const kinds = new Set(sys.packets.map((p) => p.kind));
    expect(kinds.has('read')).toBe(true);
    expect(kinds.has('write')).toBe(true);
    expect(kinds.has('attack')).toBe(true);
  });

  it('freezes packet positions when paused and prunes severed routes', () => {
    const sys = new PacketParticleSystem();
    const nodes: CityNode[] = [
      makeNode('src', 'internet', 0, 2),
      makeNode('api', 'app_server', 3, 2),
    ];
    const edges: CityEdge[] = [
      { id: 'e1', from: 'src', to: 'api', utilization: 0.4, edgeQps: 150, activePackets: 4 },
    ];

    for (let i = 0; i < 15; i += 1) {
      sys.step(0.05, true, 1, nodes, edges, {});
    }
    const snapshot = sys.packets.map((p) => ({ id: p.id, progress: p.progress }));
    expect(snapshot.length).toBeGreaterThan(0);

    // Paused step does not advance particles
    sys.step(0.05, false, 1, nodes, edges, {});
    expect(sys.packets.map((p) => ({ id: p.id, progress: p.progress }))).toEqual(snapshot);

    // Severed edge prunes particles immediately
    sys.step(0.05, true, 1, nodes, [{ ...edges[0], severed: true }], {});
    expect(sys.packets).toHaveLength(0);
  });

  it('deduplicates SimEvent bursts by event ID and ages them out cleanly', () => {
    const sys = new PacketParticleSystem();
    const palette = getCanvasPalette('light');
    const events: SimEvent[] = [
      { id: 'ev1', kind: 'split', gridX: 2, gridY: 3, label: '4x SPLIT', timestampMs: 1000 },
      { id: 'ev2', kind: 'repair', gridX: 4, gridY: 3, label: 'AUTO-HEAL', timestampMs: 1001 },
    ];

    sys.ingestEvents(events, palette);
    sys.ingestEvents(events, palette); // Duplicate frame resend
    expect(sys.bursts).toHaveLength(2);
    expect(sys.bursts[0].label).toBe('4x SPLIT');
    expect(sys.bursts[1].label).toBe('AUTO-HEAL');

    // Age past maxAge
    for (let i = 0; i < 40; i += 1) {
      sys.step(0.05, true, 1, [], [], {});
    }
    expect(sys.bursts).toHaveLength(0);
  });
});
