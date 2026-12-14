import { describe, expect, it, vi } from 'vitest';
import { fireEvent, render, screen } from '@testing-library/react';
import type { CityNode, NodeCatalogEntry, NodeKind } from '../types/game';
import { BoardMenu } from './BoardMenu';

function makeNode(overrides: Partial<CityNode>): CityNode {
  return {
    id: 'n1',
    kind: 'app_server',
    gridX: 4,
    gridY: 4,
    tier: 1,
    health: 100,
    status: 'healthy',
    loadRatio: 0.25,
    acceptRatio: 1,
    offeredQps: 50,
    effectiveCapQps: 140,
    effectiveLatMs: 28,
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
    ...overrides,
  };
}

const catalog: Partial<Record<NodeKind, NodeCatalogEntry>> = {
  app_server: {
    kind: 'app_server',
    category: 'compute',
    name: 'Go API Service',
    shortName: 'GO-API',
    accentToken: 'accent',
    heightUnits: 1,
    baseCapacityQps: 140,
    baseLatencyMs: 28,
    costPerHour: 12,
    maxQueue: 60,
    description: '',
    ddiaConcept: '',
    onoraAnchor: '',
    handles: ['read', 'write'],
    typicalDownstream: ['sql_db'],
  },
  monitor: {
    kind: 'monitor',
    category: 'reliability',
    name: 'Watchdog & Telemetry',
    shortName: 'WATCH',
    accentToken: 'provider-desk',
    heightUnits: 1,
    baseCapacityQps: 500,
    baseLatencyMs: 0,
    costPerHour: 10,
    maxQueue: 120,
    description: '',
    ddiaConcept: '',
    onoraAnchor: '',
    handles: [],
    typicalDownstream: [],
  },
  internet: {
    kind: 'internet',
    category: 'source',
    name: 'Members & Care Portal',
    shortName: 'CLIENTS',
    accentToken: 'accent',
    heightUnits: 1,
    baseCapacityQps: 9999,
    baseLatencyMs: 0,
    costPerHour: 0,
    maxQueue: 500,
    description: '',
    ddiaConcept: '',
    onoraAnchor: '',
    handles: ['read'],
    typicalDownstream: ['dns'],
    isSource: true,
  },
};

describe('BoardMenu', () => {
  it('shows Repair Now on down nodes and triggers callbacks', () => {
    const onRepairNode = vi.fn();
    const onUpgradeNode = vi.fn();
    const onClose = vi.fn();
    const node = makeNode({ id: 'api_1', status: 'down', tier: 1 });

    render(
      <BoardMenu
        target={{ x: 100, y: 100, nodeId: 'api_1', edgeId: null }}
        nodes={[node]}
        edges={[]}
        nodeCatalog={catalog}
        onClose={onClose}
        onSelectNode={vi.fn()}
        onStartConnect={vi.fn()}
        onUpgradeNode={onUpgradeNode}
        onRepairNode={onRepairNode}
        onDeleteNode={vi.fn()}
        onDeleteEdge={vi.fn()}
      />,
    );

    expect(screen.getByText('Repair Now')).toBeTruthy();
    expect(screen.getByText('Upgrade Lv 2')).toBeTruthy();
    expect(screen.getByText('Wire from here')).toBeTruthy();
    expect(screen.getByText('Delete')).toBeTruthy();

    fireEvent.click(screen.getByText('Repair Now'));
    expect(onRepairNode).toHaveBeenCalledWith('api_1');
    expect(onClose).toHaveBeenCalled();
  });

  it('hides Wire on monitor and hides Delete & Upgrade on locked source nodes', () => {
    const monitor = makeNode({ id: 'mon_1', kind: 'monitor' });
    const source = makeNode({ id: 'inet_1', kind: 'internet', locked: true });

    const { rerender } = render(
      <BoardMenu
        target={{ x: 100, y: 100, nodeId: 'mon_1', edgeId: null }}
        nodes={[monitor, source]}
        edges={[]}
        nodeCatalog={catalog}
        onClose={vi.fn()}
        onSelectNode={vi.fn()}
        onStartConnect={vi.fn()}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onDeleteNode={vi.fn()}
        onDeleteEdge={vi.fn()}
      />,
    );

    expect(screen.queryByText('Wire from here')).toBeNull();
    expect(screen.getByText('Delete')).toBeTruthy();

    rerender(
      <BoardMenu
        target={{ x: 100, y: 100, nodeId: 'inet_1', edgeId: null }}
        nodes={[monitor, source]}
        edges={[]}
        nodeCatalog={catalog}
        onClose={vi.fn()}
        onSelectNode={vi.fn()}
        onStartConnect={vi.fn()}
        onUpgradeNode={vi.fn()}
        onRepairNode={vi.fn()}
        onDeleteNode={vi.fn()}
        onDeleteEdge={vi.fn()}
      />,
    );

    expect(screen.getByText('Wire from here')).toBeTruthy();
    expect(screen.queryByText('Delete')).toBeNull();
    expect(screen.queryByText(/Upgrade/)).toBeNull();
  });
});
