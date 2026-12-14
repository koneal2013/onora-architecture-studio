import React from 'react';
import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import type {
  CityNode,
  NodeCatalogEntry,
  NodeKind,
  StackProfile,
} from '../types/game';
import { NodeInspector } from './NodeInspector';

function makeNode(kind: NodeKind, overrides: Partial<CityNode> = {}): CityNode {
  return {
    id: `node-${kind}`,
    kind,
    gridX: 10,
    gridY: 10,
    tier: 1,
    health: 100,
    status: 'healthy',
    loadRatio: 0.4,
    acceptRatio: 1,
    offeredQps: 120,
    effectiveCapQps: 300,
    effectiveLatMs: 18,
    queueDepth: 4,
    processedCount: 1500,
    droppedCount: 0,
    blockedCount: 0,
    cacheHits: 0,
    cacheMisses: 0,
    chunksCreated: 0,
    repairProgress: 0,
    pulseIntensity: 0,
    config: {},
    ...overrides,
  };
}

function makeCatalog(kind: NodeKind, name: string, shortName: string): NodeCatalogEntry {
  return {
    kind,
    category: 'compute',
    name,
    shortName,
    accentToken: 'accent',
    heightUnits: 1,
    baseCapacityQps: 200,
    baseLatencyMs: 20,
    costPerHour: 12,
    maxQueue: 100,
    description: `${name} description`,
    ddiaConcept: 'DDIA concept',
    onoraAnchor: 'services/api',
    handles: ['read', 'write'],
    typicalDownstream: ['sql_db'],
  };
}

const MOCK_STACK: StackProfile = {
  id: 'onora-lightsail',
  name: 'Onora Real Stack',
  shortName: 'Onora',
  badgeToken: 'accent',
  philosophy: 'Lean Go + React + PG16',
  strengths: ['Simple'],
  caveat: 'Single region',
  services: new Proxy(
    {},
    {
      get: (_target, prop) => ({
        serviceName: `Onora ${String(prop)}`,
        shortLabel: String(prop),
        tagline: 'Onora tier',
        costMultiplier: 1,
        latencyBonusMs: 0,
        staffNote: 'Tuned for Onora.',
      }),
    },
  ) as StackProfile['services'],
};

describe('NodeInspector numeric knobs & controls', () => {
  it('exposes rateLimitRps slider on gateway and emits config updates', () => {
    const onUpdateConfig = vi.fn();
    render(
      <NodeInspector
        node={makeNode('gateway', { config: { rateLimitRps: 750 } })}
        catalog={makeCatalog('gateway', 'Auth Gateway & PHI Shield', 'GW')}
        stackProfile={MOCK_STACK}
        isOverlayMode={false}
        onClose={vi.fn()}
        onUpdateConfig={onUpdateConfig}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onWireFromNode={vi.fn()}
        onDeleteNode={vi.fn()}
      />,
    );

    const slider = screen.getByRole('slider', { name: /Rate Limit Ceiling/i });
    expect((slider as HTMLInputElement).value).toBe('750');
    fireEvent.change(slider, { target: { value: '1200' } });
    expect(onUpdateConfig).toHaveBeenCalledWith('node-gateway', { rateLimitRps: 1200 });
  });

  it('exposes shardCount and dbPoolSize sliders on sharded_db', () => {
    const onUpdateConfig = vi.fn();
    render(
      <NodeInspector
        node={makeNode('sharded_db', { config: { shardCount: 6, dbPoolSize: 120 } })}
        catalog={makeCatalog('sharded_db', 'Partitioned Telemetry DB', 'SHARD')}
        stackProfile={MOCK_STACK}
        isOverlayMode={false}
        onClose={vi.fn()}
        onUpdateConfig={onUpdateConfig}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onWireFromNode={vi.fn()}
        onDeleteNode={vi.fn()}
      />,
    );

    const shardSlider = screen.getByRole('slider', { name: /Partition Shard Count/i });
    const poolSlider = screen.getByRole('slider', { name: /Database Connection Pool/i });
    expect((shardSlider as HTMLInputElement).value).toBe('6');
    expect((poolSlider as HTMLInputElement).value).toBe('120');

    fireEvent.change(shardSlider, { target: { value: '10' } });
    expect(onUpdateConfig).toHaveBeenCalledWith('node-sharded_db', { shardCount: 10 });

    fireEvent.change(poolSlider, { target: { value: '200' } });
    expect(onUpdateConfig).toHaveBeenCalledWith('node-sharded_db', { dbPoolSize: 200 });
  });

  it('exposes chunkFactor slider on chunker', () => {
    const onUpdateConfig = vi.fn();
    render(
      <NodeInspector
        node={makeNode('chunker', { config: { chunkFactor: 4 } })}
        catalog={makeCatalog('chunker', 'Ingestion Splitter', 'SPLIT')}
        stackProfile={MOCK_STACK}
        isOverlayMode={false}
        onClose={vi.fn()}
        onUpdateConfig={onUpdateConfig}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onWireFromNode={vi.fn()}
        onDeleteNode={vi.fn()}
      />,
    );

    const slider = screen.getByRole('slider', { name: /Batch Chunk Factor/i });
    expect((slider as HTMLInputElement).value).toBe('4');
    fireEvent.change(slider, { target: { value: '6' } });
    expect(onUpdateConfig).toHaveBeenCalledWith('node-chunker', { chunkFactor: 6 });
  });

  it('exposes dbPoolSize on app_server with deadlock warning at 1 and supports Repair Now + 2-step delete', () => {
    const onUpdateConfig = vi.fn();
    const onRepairNode = vi.fn();
    const onDeleteNode = vi.fn();
    render(
      <NodeInspector
        node={makeNode('app_server', { status: 'down', health: 0, config: { dbPoolSize: 1 } })}
        catalog={makeCatalog('app_server', 'Go API Service', 'GO-API')}
        stackProfile={MOCK_STACK}
        isOverlayMode={false}
        onClose={vi.fn()}
        onUpdateConfig={onUpdateConfig}
        onUpgradeNode={vi.fn()}
        onRepairNode={onRepairNode}
        onWireFromNode={vi.fn()}
        onDeleteNode={onDeleteNode}
      />,
    );

    expect(screen.getByText(/Session-lock deadlock hazard/i)).toBeTruthy();

    const poolSlider = screen.getByRole('slider', { name: /Go sql\.DB \/ pgxpool Size/i });
    fireEvent.change(poolSlider, { target: { value: '30' } });
    expect(onUpdateConfig).toHaveBeenCalledWith('node-app_server', { dbPoolSize: 30 });

    fireEvent.click(screen.getByRole('button', { name: /Repair Now/i }));
    expect(onRepairNode).toHaveBeenCalledWith('node-app_server');

    // Two-step destructive delete
    fireEvent.click(screen.getByRole('button', { name: /^Delete$/i }));
    expect(onDeleteNode).not.toHaveBeenCalled();
    fireEvent.click(screen.getByRole('button', { name: /Confirm Delete/i }));
    expect(onDeleteNode).toHaveBeenCalledWith('node-app_server');
  });

  it('toggles SQL Async/Sync replication mode and disables Delete on locked traffic sources', () => {
    const onUpdateConfig = vi.fn();
    const { rerender } = render(
      <NodeInspector
        node={makeNode('sql_db', { config: { replicationMode: 'async', dbPoolSize: 100 } })}
        catalog={makeCatalog('sql_db', 'PostgreSQL 16 (RLS)', 'PG-16')}
        stackProfile={MOCK_STACK}
        isOverlayMode={false}
        onClose={vi.fn()}
        onUpdateConfig={onUpdateConfig}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onWireFromNode={vi.fn()}
        onDeleteNode={vi.fn()}
      />,
    );

    fireEvent.click(screen.getByRole('button', { name: /^Sync$/i }));
    expect(onUpdateConfig).toHaveBeenCalledWith('node-sql_db', { replicationMode: 'sync' });

    rerender(
      <NodeInspector
        node={makeNode('internet', { locked: true })}
        catalog={makeCatalog('internet', 'Members & Care Portal', 'CLIENTS')}
        stackProfile={MOCK_STACK}
        isOverlayMode={false}
        onClose={vi.fn()}
        onUpdateConfig={onUpdateConfig}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onWireFromNode={vi.fn()}
        onDeleteNode={vi.fn()}
      />,
    );

    const deleteBtn = screen.getByRole('button', { name: /^Delete$/i });
    expect((deleteBtn as HTMLButtonElement).disabled).toBe(true);
  });
});
