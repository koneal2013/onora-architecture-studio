import React, { useLayoutEffect, useRef } from 'react';
import type { CityEdge, CityNode, NodeCatalogEntry, NodeKind } from '../types/game';

export interface BoardTarget {
  x: number;
  y: number;
  nodeId: string | null;
  edgeId: string | null;
}

export interface BoardMenuProps {
  target: BoardTarget;
  nodes: readonly CityNode[];
  edges: readonly CityEdge[];
  nodeCatalog: Partial<Record<NodeKind, NodeCatalogEntry>>;
  onClose: () => void;
  onSelectNode: (nodeId: string | null) => void;
  onStartConnect: (fromNodeId: string) => void;
  onUpgradeNode: (nodeId: string) => void;
  onRepairNode: (nodeId: string) => void;
  onDeleteNode: (nodeId: string) => void;
  onDeleteEdge: (edgeId: string) => void;
}

const iconProps = {
  width: 15,
  height: 15,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.6,
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
  'aria-hidden': true as const,
};

function SlidersIcon(): React.ReactElement {
  return (
    <svg {...iconProps}>
      <line x1="4" y1="6" x2="20" y2="6" />
      <circle cx="9" cy="6" r="2" />
      <line x1="4" y1="12" x2="20" y2="12" />
      <circle cx="15" cy="12" r="2" />
      <line x1="4" y1="18" x2="20" y2="18" />
      <circle cx="11" cy="18" r="2" />
    </svg>
  );
}

function WireIcon(): React.ReactElement {
  return (
    <svg {...iconProps}>
      <path d="M10 13a5 5 0 0 0 7.54.54l2.92-2.92a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
      <path d="M14 11a5 5 0 0 0-7.54-.54l-2.92 2.92a5 5 0 0 0 7.07 7.07l1.71-1.71" />
    </svg>
  );
}

function UpgradeIcon(): React.ReactElement {
  return (
    <svg {...iconProps}>
      <circle cx="12" cy="12" r="9" />
      <polyline points="16 12 12 8 8 12" />
      <line x1="12" y1="16" x2="12" y2="8" />
    </svg>
  );
}

function WrenchIcon(): React.ReactElement {
  return (
    <svg {...iconProps}>
      <path d="M14.7 6.3a4 4 0 0 0-5.4 5.4l-5.6 5.6a1.5 1.5 0 0 0 2.1 2.1l5.6-5.6a4 4 0 0 0 5.4-5.4l-2.2 2.2-2.1-2.1 2.2-2.2z" />
    </svg>
  );
}

function TrashIcon(): React.ReactElement {
  return (
    <svg {...iconProps}>
      <polyline points="3 6 5 6 21 6" />
      <path d="M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2" />
      <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" />
      <line x1="10" y1="11" x2="10" y2="17" />
      <line x1="14" y1="11" x2="14" y2="17" />
    </svg>
  );
}

export function BoardMenu({
  target,
  nodes,
  edges,
  nodeCatalog,
  onClose,
  onSelectNode,
  onStartConnect,
  onUpgradeNode,
  onRepairNode,
  onDeleteNode,
  onDeleteEdge,
}: BoardMenuProps): React.ReactElement | null {
  const menuRef = useRef<HTMLDivElement | null>(null);
  const closeRef = useRef(onClose);
  closeRef.current = onClose;

  const node = target.nodeId ? nodes.find((item) => item.id === target.nodeId) : undefined;
  const edge = target.edgeId ? edges.find((item) => item.id === target.edgeId) : undefined;
  const available = Boolean(node || edge);

  useLayoutEffect(() => {
    const menu = menuRef.current;
    if (!menu || !available) {
      closeRef.current();
      return;
    }
    const close = () => closeRef.current();
    const outside = (event: Event) => {
      if (event.target instanceof Node && !menu.contains(event.target)) {
        close();
      }
    };
    menu.querySelector('button')?.focus({ preventScroll: true });
    document.addEventListener('pointerdown', outside, true);
    document.addEventListener('focusin', outside);
    document.addEventListener('wheel', outside, true);
    window.addEventListener('blur', close);
    return () => {
      document.removeEventListener('pointerdown', outside, true);
      document.removeEventListener('focusin', outside);
      document.removeEventListener('wheel', outside, true);
      window.removeEventListener('blur', close);
    };
  }, [target, available]);

  if (!available) {
    return null;
  }

  const catalogEntry = node ? nodeCatalog[node.kind] : undefined;
  const isSource = Boolean(
    catalogEntry?.isSource || node?.kind === 'internet' || node?.kind === 'celebrity_source',
  );
  const needsRepair = node ? node.status === 'down' || node.status === 'repairing' : false;
  const label = node ? (node.label ?? catalogEntry?.name ?? node.kind) : 'Connection Wire';

  const renderItem = (
    text: string,
    icon: React.ReactElement,
    run: () => void,
    tone: 'default' | 'accent' | 'danger' = 'default',
  ) => (
    <button
      type="button"
      onClick={() => {
        onClose();
        run();
      }}
      style={{
        display: 'flex',
        width: '100%',
        alignItems: 'center',
        gap: '10px',
        padding: '8px 10px',
        border: '1px solid transparent',
        borderRadius: 'var(--radius-badge)',
        background: tone === 'accent' ? 'var(--accent-soft)' : 'transparent',
        color:
          tone === 'danger'
            ? 'var(--danger)'
            : tone === 'accent'
              ? 'var(--accent)'
              : 'var(--text)',
        font: 'var(--ui-s)',
        textAlign: 'left',
        cursor: 'pointer',
      }}
    >
      <span style={{ display: 'inline-flex', flex: 'none' }}>{icon}</span>
      <span>{text}</span>
    </button>
  );

  const estimatedHeight = edge ? 88 : needsRepair ? 268 : 228;

  return (
    <div
      ref={menuRef}
      role="group"
      aria-label={`${label} actions`}
      data-board-menu=""
      className="onora-floating"
      style={{
        position: 'absolute',
        zIndex: 45,
        width: '216px',
        maxWidth: 'calc(100% - 16px)',
        maxHeight: 'calc(100% - 16px)',
        overflow: 'auto',
        padding: '6px',
        left: `clamp(8px, ${Math.round(target.x)}px, calc(100% - 224px))`,
        top: `clamp(8px, ${Math.round(target.y)}px, calc(100% - ${estimatedHeight}px))`,
      }}
      onContextMenu={(event) => event.preventDefault()}
      onKeyDown={(event) => {
        if (event.key === 'Escape') {
          event.stopPropagation();
          onClose();
        }
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
          event.preventDefault();
          const buttons = Array.from(event.currentTarget.querySelectorAll('button'));
          if (buttons.length === 0) return;
          const index = buttons.indexOf(document.activeElement as HTMLButtonElement);
          const next = (index + (event.key === 'ArrowDown' ? 1 : -1) + buttons.length) % buttons.length;
          buttons[next]?.focus();
        }
      }}
    >
      <div
        className="onora-kicker"
        style={{
          padding: '6px 10px 7px',
          borderBottom: '1px solid var(--border)',
          marginBottom: '4px',
          overflow: 'hidden',
          textOverflow: 'ellipsis',
          whiteSpace: 'nowrap',
        }}
      >
        {label}
      </div>

      {node && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
          {renderItem('Inspect', <SlidersIcon />, () => onSelectNode(node.id))}
          {node.kind !== 'monitor' &&
            renderItem('Wire from here', <WireIcon />, () => onStartConnect(node.id))}
          {!isSource &&
            node.tier < 3 &&
            renderItem(`Upgrade Lv ${node.tier + 1}`, <UpgradeIcon />, () => onUpgradeNode(node.id))}
          {needsRepair &&
            renderItem('Repair Now', <WrenchIcon />, () => onRepairNode(node.id), 'accent')}
          {!node.locked &&
            renderItem('Delete', <TrashIcon />, () => onDeleteNode(node.id), 'danger')}
        </div>
      )}

      {edge && (
        <div style={{ display: 'flex', flexDirection: 'column', gap: '2px' }}>
          {renderItem('Delete wire', <TrashIcon />, () => onDeleteEdge(edge.id), 'danger')}
        </div>
      )}
    </div>
  );
}
