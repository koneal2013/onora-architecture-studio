import React, { useMemo, useRef, useState } from 'react';
import type {
  CityNode,
  DockDragState,
  EditorTool,
  MissionDefinition,
  NodeCatalogEntry,
  NodeCategory,
  NodeEducationEntry,
  NodeKind,
  StackProfile,
  ThemeMode,
} from '../types/game';
import { formatHourlyCost, resolveOnoraColor } from '../theme/onoraTokens';
import { classifyDockDragIntent } from '../canvas/movement';
import {
  IconBook,
  IconClose,
  IconCursor,
  IconLink,
  IconTrash,
  IconZap,
} from './Icons';

export interface BuildDockProps {
  mission: MissionDefinition;
  nodes: CityNode[];
  nodeCatalog: Record<NodeKind, NodeCatalogEntry>;
  componentGuides: Record<NodeKind, NodeEducationEntry>;
  stackProfile: StackProfile;
  theme: ThemeMode;
  tool: EditorTool;
  showChaosDeck: boolean;
  activeChaosCount: number;
  onChangeTool: (tool: EditorTool) => void;
  onStartDockDrag: (drag: DockDragState | null) => void;
  onToggleChaosDeck: () => void;
  onCapHit: (kind: NodeKind) => void;
}

const CATEGORY_ORDER: Array<{ id: NodeCategory; label: string }> = [
  { id: 'edge', label: 'Edge' },
  { id: 'compute', label: 'Compute' },
  { id: 'async', label: 'Async' },
  { id: 'data', label: 'Data' },
  { id: 'reliability', label: 'Reliability' },
];

export function BuildDock({
  mission,
  nodes,
  nodeCatalog,
  componentGuides,
  stackProfile,
  theme,
  tool,
  showChaosDeck,
  activeChaosCount,
  onChangeTool,
  onStartDockDrag,
  onToggleChaosDeck,
  onCapHit,
}: BuildDockProps): React.ReactElement {
  const scrollRef = useRef<HTMLDivElement | null>(null);
  const dockRef = useRef<HTMLDivElement | null>(null);
  const [hoveredKind, setHoveredKind] = useState<NodeKind | null>(null);
  const [pinnedKind, setPinnedKind] = useState<NodeKind | null>(null);

  const countByKind = useMemo(() => {
    const counts: Partial<Record<NodeKind, number>> = {};
    for (const node of nodes) {
      counts[node.kind] = (counts[node.kind] ?? 0) + 1;
    }
    return counts;
  }, [nodes]);

  const groupedKinds = useMemo(() => {
    const unlocked = new Set(mission.unlockedKinds);
    return CATEGORY_ORDER.map((cat) => {
      const items = mission.unlockedKinds
        .filter((kind) => unlocked.has(kind))
        .map((kind) => nodeCatalog[kind])
        .filter((entry): entry is NodeCatalogEntry => Boolean(entry) && entry.category === cat.id && !entry.isSource);
      return { ...cat, items };
    }).filter((group) => group.items.length > 0);
  }, [mission.unlockedKinds, nodeCatalog]);

  const showStressButton =
    Boolean(mission.autoChaos) ||
    mission.act === 'onora-bosses' ||
    mission.act === 'sandbox' ||
    mission.order >= 9 ||
    activeChaosCount > 0;

  const previewKind = pinnedKind ?? hoveredKind ?? (tool.mode === 'place' ? tool.kind : null);
  const previewEntry = previewKind ? nodeCatalog[previewKind] : null;
  const previewGuide = previewKind ? componentGuides[previewKind] : null;
  const previewService = previewKind ? stackProfile.services[previewKind] : null;

  const handleWheelScroll = (event: React.WheelEvent<HTMLDivElement>) => {
    const el = scrollRef.current;
    if (!el) return;
    if (Math.abs(event.deltaY) > Math.abs(event.deltaX)) {
      el.scrollLeft += event.deltaY;
    }
  };

  const handleTilePointerDown = (
    event: React.PointerEvent<HTMLButtonElement>,
    kind: NodeKind,
    isMaxed: boolean,
  ) => {
    if (event.pointerType === 'mouse' && event.button !== 0) return;
    if (isMaxed) {
      onCapHit(kind);
      return;
    }

    const startX = event.clientX;
    const startY = event.clientY;
    const pointerType = event.pointerType;
    const dockTop = dockRef.current?.getBoundingClientRect().top ?? window.innerHeight - 96;
    let dragging = false;
    let cancelledToScroll = false;

    const onMove = (moveEvent: PointerEvent) => {
      if (cancelledToScroll) return;
      if (!dragging) {
        const intent = classifyDockDragIntent(
          pointerType,
          moveEvent.clientX - startX,
          moveEvent.clientY - startY,
          moveEvent.clientY,
          dockTop,
        );
        if (intent === 'scroll') {
          cancelledToScroll = true;
          return;
        }
        if (intent === 'drag') {
          dragging = true;
          onChangeTool({ mode: 'place', kind });
          onStartDockDrag({ kind, clientX: moveEvent.clientX, clientY: moveEvent.clientY });
        }
      } else {
        onStartDockDrag({ kind, clientX: moveEvent.clientX, clientY: moveEvent.clientY });
      }
    };

    const cleanup = () => {
      window.removeEventListener('pointermove', onMove);
      window.removeEventListener('pointerup', onUp);
      window.removeEventListener('pointercancel', onCancel);
    };

    const onUp = () => {
      cleanup();
      // Canvas handles final drop on pointerup; clear after a microtask if dropped outside canvas
      if (dragging) {
        window.setTimeout(() => onStartDockDrag(null), 0);
      }
    };

    const onCancel = () => {
      cleanup();
      if (dragging) onStartDockDrag(null);
    };

    window.addEventListener('pointermove', onMove);
    window.addEventListener('pointerup', onUp);
    window.addEventListener('pointercancel', onCancel);
  };

  return (
    <div className="build-dock-wrap">
      {/* Desktop Hover Preview or Pinned Component Quick-Reference Drawer */}
      {previewEntry && previewGuide && (pinnedKind !== null || hoveredKind !== null) && (
        <div
          className="dock-preview-drawer onora-enter"
          role="region"
          aria-label={`${previewEntry.name} quick reference`}
        >
          <div
            style={{
              display: 'flex',
              alignItems: 'flex-start',
              justifyContent: 'space-between',
              gap: 'var(--space-3)',
            }}
          >
            <div style={{ minWidth: 0 }}>
              <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
                <span className="onora-kicker" style={{ color: 'var(--accent)' }}>
                  {previewEntry.shortName} · {previewService?.serviceName || previewEntry.name}
                </span>
                <span className="onora-mono" style={{ color: 'var(--muted)' }}>
                  {previewEntry.baseCapacityQps} req/s · {previewEntry.baseLatencyMs}ms ·{' '}
                  {formatHourlyCost(previewEntry.costPerHour * (previewService?.costMultiplier ?? 1))}
                </span>
              </div>
              <p style={{ margin: '4px 0 0', font: 'var(--body-s)', color: 'var(--text)' }}>
                {previewGuide.whatIsIt}
              </p>
              <p style={{ margin: '4px 0 0', font: 'var(--body-s)', color: 'var(--muted)' }}>
                <strong style={{ color: 'var(--text)' }}>When to use: </strong>
                {previewGuide.whenToUse}
              </p>
              {pinnedKind && (
                <p style={{ margin: '4px 0 0', font: 'var(--mono-s)', color: 'var(--muted)' }}>
                  Cap: {previewGuide.maxCount} · {previewGuide.scalingRule}
                </p>
              )}
            </div>
            {pinnedKind && (
              <button
                type="button"
                className="btn-ghost"
                style={{ padding: '4px 6px' }}
                aria-label="Close component reference"
                onClick={() => setPinnedKind(null)}
              >
                <IconClose size={14} />
              </button>
            )}
          </div>
        </div>
      )}

      <div ref={dockRef} className="build-dock-bar" role="toolbar" aria-label="Architecture build dock">
        <div className="dock-tool-group">
          <button
            type="button"
            className={`dock-tool-btn ${tool.mode === 'select' ? 'is-active' : ''}`}
            aria-pressed={tool.mode === 'select'}
            title="Select and inspect (V)"
            onClick={() => onChangeTool({ mode: 'select' })}
          >
            <IconCursor size={16} />
            <span>Select</span>
          </button>

          <button
            type="button"
            className={`dock-tool-btn ${tool.mode === 'connect' ? 'is-active' : ''}`}
            aria-pressed={tool.mode === 'connect'}
            title="Wire components together (W)"
            onClick={() => onChangeTool({ mode: 'connect', fromNodeId: null })}
          >
            <IconLink size={16} />
            <span>Wire</span>
          </button>

          <button
            type="button"
            className={`dock-tool-btn ${tool.mode === 'delete' ? 'is-danger-active' : ''}`}
            aria-pressed={tool.mode === 'delete'}
            title="Delete component or wire (X)"
            onClick={() => onChangeTool({ mode: 'delete' })}
          >
            <IconTrash size={16} />
            <span>Delete</span>
          </button>

          {tool.mode === 'place' && (
            <button
              type="button"
              className={`dock-tool-btn ${pinnedKind === tool.kind ? 'is-active' : ''}`}
              title="Toggle component quick-reference drawer"
              onClick={() =>
                setPinnedKind((cur) => (cur === tool.kind ? null : tool.kind))
              }
            >
              <IconBook size={16} />
              <span>Guide</span>
            </button>
          )}
        </div>

        <div
          ref={scrollRef}
          className="dock-palette-scroll"
          onWheel={handleWheelScroll}
        >
          {groupedKinds.map((group) => (
            <div key={group.id} className="dock-category-group">
              <span className="dock-category-label">{group.label}</span>
              {group.items.map((entry) => {
                const guide = componentGuides[entry.kind];
                const placed = countByKind[entry.kind] ?? 0;
                const maxCount = guide?.maxCount ?? 4;
                const isMaxed = placed >= maxCount;
                const isSelected = tool.mode === 'place' && tool.kind === entry.kind;
                const service = stackProfile.services[entry.kind];
                const stripeColor = resolveOnoraColor(entry.accentToken, theme);

                return (
                  <button
                    key={entry.kind}
                    type="button"
                    className={`dock-node-tile ${isSelected ? 'is-selected' : ''} ${
                      isMaxed ? 'is-maxed' : ''
                    }`}
                    style={{ borderTopColor: stripeColor }}
                    aria-pressed={isSelected}
                    title={`${entry.name} (${service?.shortLabel ?? entry.shortName}) — Drag onto canvas or click to place. Right-click to pin guide.`}
                    onPointerDown={(ev) => handleTilePointerDown(ev, entry.kind, isMaxed)}
                    onClick={() => {
                      if (isMaxed) {
                        onCapHit(entry.kind);
                        return;
                      }
                      onChangeTool(
                        isSelected ? { mode: 'select' } : { mode: 'place', kind: entry.kind },
                      );
                    }}
                    onContextMenu={(ev) => {
                      ev.preventDefault();
                      setPinnedKind((cur) => (cur === entry.kind ? null : entry.kind));
                    }}
                    onMouseEnter={() => setHoveredKind(entry.kind)}
                    onMouseLeave={() =>
                      setHoveredKind((cur) => (cur === entry.kind ? null : cur))
                    }
                  >
                    <div
                      style={{
                        width: '100%',
                        display: 'flex',
                        alignItems: 'center',
                        justifyContent: 'space-between',
                        gap: 4,
                      }}
                    >
                      <span
                        className="onora-kicker"
                        style={{ color: 'var(--text)', letterSpacing: '0.6px' }}
                      >
                        {entry.shortName}
                      </span>
                      {placed > 0 && (
                        <span
                          className="onora-mono"
                          style={{
                            fontSize: 10,
                            padding: '0 4px',
                            borderRadius: 'var(--radius-badge)',
                            background: isMaxed ? 'var(--warning-soft)' : 'var(--accent-soft)',
                            color: isMaxed ? 'var(--warning)' : 'var(--accent)',
                          }}
                        >
                          {isMaxed ? 'MAX' : `×${placed}`}
                        </span>
                      )}
                    </div>
                    <div
                      style={{
                        width: '100%',
                        font: 'var(--ui-s)',
                        fontSize: 11,
                        overflow: 'hidden',
                        textOverflow: 'ellipsis',
                        whiteSpace: 'nowrap',
                        color: 'var(--text)',
                      }}
                    >
                      {service?.shortLabel || entry.name}
                    </div>
                    <div
                      className="onora-mono"
                      style={{ fontSize: 10, color: 'var(--muted)', lineHeight: 1 }}
                    >
                      {formatHourlyCost(entry.costPerHour * (service?.costMultiplier ?? 1))}
                    </div>
                  </button>
                );
              })}
            </div>
          ))}
        </div>

        {showStressButton && (
          <div
            style={{
              paddingLeft: 'var(--space-2)',
              borderLeft: '1px solid var(--border)',
              flex: 'none',
            }}
          >
            <button
              type="button"
              className={`dock-tool-btn ${showChaosDeck ? 'is-active' : ''}`}
              aria-pressed={showChaosDeck}
              title="Open stress tests and live traffic controls"
              onClick={onToggleChaosDeck}
              style={{ minWidth: 62 }}
            >
              <IconZap size={16} />
              <span>{activeChaosCount > 0 ? `Stress (${activeChaosCount})` : 'Stress'}</span>
            </button>
          </div>
        )}
      </div>
    </div>
  );
}

export default BuildDock;
