import React, { useCallback, useEffect, useRef, useState } from 'react';
import type {
  BlueprintNodeSpec,
  CityEdge,
  CityNode,
  DockDragState,
  EditorTool,
  MissionDefinition,
  NodeCatalogEntry,
  NodeEducationEntry,
  NodeKind,
  PacketKind,
  PacketSpecMeta,
  SimEvent,
  StackProfile,
  ThemeMode,
} from '../types/game';
import {
  GRID_SIZE_PRESETS,
  MAX_GRID_COLS,
  MAX_GRID_ROWS,
  MAX_ZOOM,
  MIN_GRID_COLS,
  MIN_GRID_ROWS,
  MIN_ZOOM,
  NODE_H,
  NODE_HALF_H,
  NODE_HALF_W,
  NODE_W,
  TILE_SIZE,
  computeSmartFitCamera,
  gridToScreen,
  isBulkTopologySwap,
  isInsideGrid,
  preserveCameraOnContainerResize,
  screenToGrid,
  screenToTile,
  zoomCameraAround,
  type CameraTransform,
  type GridPoint,
} from './boardMath';
import {
  CANVAS_FONTS,
  getCanvasPalette,
  hexWithAlpha,
  resolveNodeAccentColor,
  type CanvasThemePalette,
} from './canvasTheme';
import {
  computeDnsHandoffSignals,
  type DnsClientBadge,
  type DnsLookupBadge,
} from './dnsHandoff';
import {
  canMoveBuilding,
  canPlaceNodeAt,
  resolveCanvasDropTile,
} from './movement';
import {
  drawRoundedRectPath,
  drawSolidArrowhead,
  drawTileCornerBrackets,
  renderClientDeviceIcon,
  renderMachineTile,
  renderTileFace,
} from './nodeSprites';
import {
  PacketParticleSystem,
  buildOrthogonalBeltRoute,
  bevelPolylineCorners,
  createPolyline,
  renderPacketOnBelt,
  renderVisualBursts,
  samplePolyline,
  samplePolylineAtDist,
  strokePolylinePath,
  type BeltPolyline,
} from './packetRenderer';
import { routeTraffic, trafficColors, type Flow } from './traffic';
import { BoardMenu, type BoardTarget } from './BoardMenu';

export interface BoardCanvasProps {
  nodes: CityNode[];
  edges: CityEdge[];
  events: SimEvent[];
  mission: MissionDefinition;
  stackProfile: StackProfile;
  nodeCatalog: Record<NodeKind, NodeCatalogEntry>;
  componentGuides: Record<NodeKind, NodeEducationEntry>;
  packetSpecs: Record<PacketKind, PacketSpecMeta>;
  gridCols: number;
  gridRows: number;
  onChangeGridSize: (cols: number, rows: number) => void;
  theme: ThemeMode;
  running: boolean;
  speed: 1 | 2 | 4;
  tool: EditorTool;
  onChangeTool: (tool: EditorTool) => void;
  selectedNodeId: string | null;
  onSelectNode: (id: string | null) => void;
  showGhostBlueprint: boolean;
  dockDrag: DockDragState | null;
  onClearDockDrag: () => void;
  onPlaceNode: (kind: NodeKind, gridX: number, gridY: number) => void;
  onMoveNode: (nodeId: string, gridX: number, gridY: number) => void;
  onConnectNodes: (fromId: string, toId: string) => void;
  onDeleteNode: (nodeId: string) => void;
  onDeleteEdge: (edgeId: string) => void;
  onUpgradeNode: (nodeId: string) => void;
  onRepairNode: (nodeId: string) => void;
  bottleneckNodeId?: string;
  totalTrucksJammed?: number;
  minGridSize?: { cols: number; rows: number };
  dropTileResolverRef?: React.MutableRefObject<
    ((clientX: number, clientY: number) => { gx: number; gy: number } | null) | null
  >;
}

interface RectBox {
  x: number;
  y: number;
  w: number;
  h: number;
}

interface NodeHitArea {
  nodeId: string;
  cx: number;
  cy: number;
  box: RectBox;
  repairPill?: RectBox;
  wireHandle?: { x: number; y: number; r: number };
}

interface EdgeHitSegment {
  edgeId: string;
  ax: number;
  ay: number;
  bx: number;
  by: number;
}

interface ActivePointer {
  x: number;
  y: number;
  pointerType: string;
}

interface PinchState {
  active: boolean;
  pointerIds: [number, number];
  startDist: number;
  startZoom: number;
  startWorldX: number;
  startWorldY: number;
}

interface DragState {
  active: boolean;
  mode: 'pan' | 'wire' | 'move';
  movingId?: string;
  button: number;
  pointerId: number;
  startX: number;
  startY: number;
  startOriginX: number;
  startOriginY: number;
  wireFromId: string | null;
  wireOrigin: 'handle' | 'connect' | null;
  moved: boolean;
}

interface HoverState {
  mouseX: number;
  mouseY: number;
  insideCanvas: boolean;
  tile: GridPoint | null;
  nodeId: string | null;
  edgeId: string | null;
  repairPillNodeId: string | null;
  wireHandleNodeId: string | null;
  clientBadgeDnsId: string | null;
}

interface ClientBadgeHitArea {
  dnsNodeId: string;
  badge: DnsClientBadge;
  box: RectBox;
}

interface PointerArrowSpec {
  level: 'success' | 'warning' | 'danger';
  label: string;
  isRepairButton: boolean;
}

function pointToSegmentDistance(
  px: number,
  py: number,
  ax: number,
  ay: number,
  bx: number,
  by: number,
): number {
  const dx = bx - ax;
  const dy = by - ay;
  const lenSq = dx * dx + dy * dy;
  if (lenSq < 0.001) {
    return Math.hypot(px - ax, py - ay);
  }
  const t = Math.max(0, Math.min(1, ((px - ax) * dx + (py - ay) * dy) / lenSq));
  return Math.hypot(px - (ax + t * dx), py - (ay + t * dy));
}

function pointInRect(px: number, py: number, box: RectBox): boolean {
  return px >= box.x && px <= box.x + box.w && py >= box.y && py <= box.y + box.h;
}

function expandRectToMinSize(box: RectBox, minW: number, minH: number): RectBox {
  const w = Math.max(box.w, minW);
  const h = Math.max(box.h, minH);
  const cx = box.x + box.w * 0.5;
  const cy = box.y + box.h * 0.5;
  return {
    x: cx - w * 0.5,
    y: cy - h * 0.5,
    w,
    h,
  };
}

function clampPlaquePos(
  rawX: number,
  rawY: number,
  pw: number,
  ph: number,
  viewW: number,
  viewH: number,
): { x: number; y: number } {
  const maxX = Math.max(8, viewW - pw - 8);
  const maxY = Math.max(52, viewH - 88 - ph);
  return {
    x: Math.max(8, Math.min(maxX, rawX)),
    y: Math.max(52, Math.min(maxY, rawY)),
  };
}

function renderTrafficRoad(
  ctx: CanvasRenderingContext2D,
  poly: BeltPolyline,
  traffic: { road: Flow; arrival: Flow },
  isHoveredDelete: boolean,
  selected: boolean,
  zoom: number,
  palette: CanvasThemePalette,
): void {
  const colors = palette.isLight ? trafficColors.light : trafficColors.dark;
  const casing = palette.roadCasing;
  const width = Math.max(3.4, Math.min(10.5, 6.2 * zoom)) + (selected ? 1.4 : 0);
  const broken = traffic.road === 'broken';
  const road = isHoveredDelete ? colors.jam : colors[traffic.road];
  const arrival = isHoveredDelete ? colors.jam : colors[traffic.arrival];
  const split = road !== arrival && poly.totalLen > width * 6;

  ctx.save();
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';
  strokePolylinePath(ctx, poly.points);
  ctx.lineWidth = width + Math.max(2, width * 0.45);
  ctx.strokeStyle = selected ? palette.gold : casing;
  ctx.stroke();

  ctx.lineWidth = width;
  ctx.strokeStyle = arrival;
  if (broken) {
    ctx.setLineDash([width * 1.4, width * 1.75]);
  }
  ctx.stroke();

  if (split) {
    ctx.strokeStyle = road;
    ctx.lineCap = 'butt';
    ctx.setLineDash([poly.totalLen - Math.min(70 * zoom, poly.totalLen * 0.35), poly.totalLen]);
    ctx.stroke();
  }
  ctx.restore();

  if (!broken && poly.totalLen > width * 2) {
    const head = samplePolylineAtDist(poly, poly.totalLen - width * 1.25);
    drawSolidArrowhead(ctx, head.x, head.y, head.angle, width * 1.25, arrival, casing);
  }

  if (isHoveredDelete) {
    const mid = samplePolyline(poly, 0.5);
    const badgeR = Math.max(7.5, 8.5 * zoom);
    ctx.beginPath();
    ctx.arc(mid.x, mid.y, badgeR, 0, Math.PI * 2);
    ctx.fillStyle = palette.plaqueBg;
    ctx.fill();
    ctx.strokeStyle = palette.danger;
    ctx.lineWidth = 1.6;
    ctx.stroke();

    const xR = Math.max(3, 3.5 * zoom);
    ctx.beginPath();
    ctx.moveTo(mid.x - xR, mid.y - xR);
    ctx.lineTo(mid.x + xR, mid.y + xR);
    ctx.moveTo(mid.x + xR, mid.y - xR);
    ctx.lineTo(mid.x - xR, mid.y + xR);
    ctx.strokeStyle = palette.danger;
    ctx.lineWidth = 1.6;
    ctx.stroke();
  }
}

function renderDnsHandoffBadges(
  ctx: CanvasRenderingContext2D,
  lookupBadges: readonly DnsLookupBadge[],
  clientBadges: readonly DnsClientBadge[],
  zoom: number,
  palette: CanvasThemePalette,
  hoveredDeleteEdgeId: string | null,
  hoveredClientDnsId: string | null,
  selectedNodeId: string | null,
): ClientBadgeHitArea[] {
  const scale = Math.max(0.74, Math.min(1.12, zoom));
  const nextClientHits: ClientBadgeHitArea[] = [];

  // 1. Incoming `⇄ IP` lookup micro-pills on wires entering DNS
  for (let i = 0; i < lookupBadges.length; i += 1) {
    const b = lookupBadges[i];
    if (hoveredDeleteEdgeId && b.edgeId === hoveredDeleteEdgeId) {
      continue;
    }
    const px = b.x - b.width * 0.5;
    const py = b.y - b.height * 0.5;
    const accent = b.isDown ? palette.danger : palette.info;

    ctx.save();
    drawRoundedRectPath(ctx, px, py + 1.5, b.width, b.height, 4 * scale);
    ctx.fillStyle = palette.plaqueShadow;
    ctx.fill();

    drawRoundedRectPath(ctx, px, py, b.width, b.height, 4 * scale);
    ctx.fillStyle = palette.plaqueBg;
    ctx.fill();
    ctx.strokeStyle = hexWithAlpha(accent, palette.isLight ? 0.72 : 0.68);
    ctx.lineWidth = Math.max(1, 1.15 * scale);
    ctx.stroke();

    ctx.font = `600 ${8.8 * scale}px ${CANVAS_FONTS.mono}`;
    ctx.fillStyle = accent;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(b.label, b.x, b.y + 0.5 * scale, b.width - 4 * scale);
    ctx.restore();
  }

  // 2. Post-DNS Client handoff chips (`CLIENT` / `CLIENT → IP`)
  for (let i = 0; i < clientBadges.length; i += 1) {
    const b = clientBadges[i];
    const isHovered = hoveredClientDnsId === b.dnsNodeId;
    const isDnsSelected = selectedNodeId === b.dnsNodeId;
    const accent = b.isDown ? palette.danger : isHovered || isDnsSelected ? palette.gold : palette.info;

    ctx.save();
    if (b.anchorX !== undefined && b.anchorY !== undefined) {
      const stemStartY = b.y < b.anchorY ? b.y + b.height * 0.5 : b.y - b.height * 0.5;
      ctx.beginPath();
      ctx.moveTo(b.anchorX, stemStartY);
      ctx.lineTo(b.anchorX, b.anchorY);
      ctx.strokeStyle = hexWithAlpha(accent, 0.8);
      ctx.lineWidth = Math.max(1.1, 1.35 * scale);
      ctx.setLineDash([3 * scale, 2.5 * scale]);
      ctx.stroke();
      ctx.setLineDash([]);

      ctx.beginPath();
      ctx.arc(b.anchorX, b.anchorY, Math.max(2.5, 3 * scale), 0, Math.PI * 2);
      ctx.fillStyle = accent;
      ctx.fill();
    }

    const px = b.x - b.width * 0.5;
    const py = b.y - b.height * 0.5;
    const radius = 5 * scale;

    drawRoundedRectPath(ctx, px, py + 1.8, b.width, b.height, radius);
    ctx.fillStyle = palette.plaqueShadow;
    ctx.fill();

    drawRoundedRectPath(ctx, px, py, b.width, b.height, radius);
    ctx.fillStyle = palette.plaqueBg;
    ctx.fill();
    ctx.strokeStyle = accent;
    ctx.lineWidth = Math.max(1.1, (isHovered || isDnsSelected ? 1.6 : 1.2) * scale);
    ctx.stroke();

    const iconCenterX = px + 11 * scale;
    renderClientDeviceIcon(ctx, iconCenterX, b.y, scale, accent, palette);

    ctx.font = `600 ${8.8 * scale}px ${CANVAS_FONTS.mono}`;
    ctx.fillStyle = palette.plaqueInk;
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';
    const textX = px + 19.5 * scale;
    ctx.fillText(b.label, textX, b.y + 0.5 * scale, Math.max(16, b.width - 24 * scale));
    ctx.restore();

    nextClientHits.push({
      dnsNodeId: b.dnsNodeId,
      badge: b,
      box: { x: px - 2, y: py - 2, w: b.width + 4, h: b.height + 4 },
    });
  }

  return nextClientHits;
}

function getPointerArrowSpec(
  node: CityNode,
  catalog: NodeCatalogEntry | undefined,
  bottleneckNodeId?: string,
  totalTrucksJammed = 0,
): PointerArrowSpec | null {
  const maxQueue = catalog?.maxQueue ?? 100;
  const pct = Math.round(node.loadRatio * 100);
  const queueRatio = maxQueue > 0 ? Math.min(1, node.queueDepth / maxQueue) : 0;

  if (node.status === 'down') {
    return {
      level: 'danger',
      label: 'REPAIR',
      isRepairButton: true,
    };
  }

  if (node.status === 'repairing') {
    return {
      level: 'success',
      label: `${Math.round(node.repairProgress * 100)}%`,
      isRepairButton: true,
    };
  }

  if (node.status === 'degraded') {
    return {
      level: 'danger',
      label: 'SLOW',
      isRepairButton: false,
    };
  }

  const isPrimaryBottleneck = bottleneckNodeId === node.id;
  const isTruckJam =
    node.kind === 'app_server' &&
    totalTrucksJammed > 0 &&
    node.droppedCount > 0 &&
    node.loadRatio >= 0.72;

  if (isTruckJam) {
    return {
      level: 'danger',
      label: 'JAM',
      isRepairButton: false,
    };
  }

  if (node.loadRatio >= 0.9 || (isPrimaryBottleneck && node.loadRatio >= 0.78)) {
    return {
      level: 'danger',
      label: `${pct}%`,
      isRepairButton: false,
    };
  }

  if (node.loadRatio >= 0.65 || queueRatio >= 0.65) {
    const label =
      queueRatio >= 0.65 && node.loadRatio < 0.72
        ? `Q ${Math.round(queueRatio * 100)}%`
        : `${pct}%`;
    return {
      level: 'warning',
      label,
      isRepairButton: false,
    };
  }

  return null;
}

function renderPointerArrowBadge(
  ctx: CanvasRenderingContext2D,
  spec: PointerArrowSpec,
  cx: number,
  chassisTopY: number,
  zoom: number,
  wallTime: number,
  isRepairHovered: boolean,
  stacked: boolean,
  palette: CanvasThemePalette,
): RectBox | undefined {
  const bob = spec.level === 'danger' ? Math.abs(Math.sin(wallTime * 6.5)) * 2.2 : 0;

  const bgColor =
    spec.level === 'danger'
      ? isRepairHovered
        ? palette.dangerHover
        : palette.danger
      : spec.level === 'warning'
        ? palette.warning
        : palette.success;
  const textColor = palette.onStatus;

  ctx.font = `700 8.5px ${CANVAS_FONTS.mono}`;
  const textW = ctx.measureText(spec.label).width;
  const pillW = Math.min(68, Math.max(30, textW + 12));
  const pillH = 16;
  const arrowH = stacked ? 0 : 4.5;
  const arrowHalfW = 4;
  const gap = (TILE_SIZE - NODE_H) * zoom;
  const tipY = stacked
    ? chassisTopY + (pillH - gap) * 0.5
    : chassisTopY - Math.max(3.5, 4.5 * zoom) - bob;

  const px = cx - pillW * 0.5;
  const py = tipY - arrowH - pillH;
  const r = 5;

  ctx.save();
  ctx.fillStyle = palette.groundShadow;
  drawRoundedRectPath(ctx, px + 1.2, py + 1.4, pillW, pillH, r);
  ctx.fill();

  ctx.beginPath();
  ctx.moveTo(px + r, py);
  ctx.lineTo(px + pillW - r, py);
  ctx.quadraticCurveTo(px + pillW, py, px + pillW, py + r);
  ctx.lineTo(px + pillW, py + pillH - r);
  ctx.quadraticCurveTo(px + pillW, py + pillH, px + pillW - r, py + pillH);
  ctx.lineTo(cx + arrowHalfW, py + pillH);
  ctx.lineTo(cx, tipY);
  ctx.lineTo(cx - arrowHalfW, py + pillH);
  ctx.lineTo(px + r, py + pillH);
  ctx.quadraticCurveTo(px, py + pillH, px, py + pillH - r);
  ctx.lineTo(px, py + r);
  ctx.quadraticCurveTo(px, py, px + r, py);
  ctx.closePath();

  ctx.fillStyle = bgColor;
  ctx.fill();
  ctx.strokeStyle = isRepairHovered ? palette.gold : palette.outline;
  ctx.lineWidth = isRepairHovered ? 1.5 : 1.1;
  ctx.lineJoin = 'round';
  ctx.stroke();

  ctx.fillStyle = textColor;
  ctx.textAlign = 'center';
  ctx.textBaseline = 'middle';
  ctx.fillText(spec.label, cx, py + pillH * 0.5 + 0.4, pillW - 4);
  ctx.restore();

  if (spec.isRepairButton) {
    return {
      x: px - 4,
      y: py - 3,
      w: pillW + 8,
      h: pillH + arrowH + 6,
    };
  }
  return undefined;
}

const ctrlSvgProps = {
  width: 14,
  height: 14,
  viewBox: '0 0 24 24',
  fill: 'none',
  stroke: 'currentColor',
  strokeWidth: 1.6,
  strokeLinecap: 'round' as const,
  strokeLinejoin: 'round' as const,
  'aria-hidden': true as const,
};

function GridIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <rect x="3" y="3" width="7" height="7" rx="1" />
      <rect x="14" y="3" width="7" height="7" rx="1" />
      <rect x="14" y="14" width="7" height="7" rx="1" />
      <rect x="3" y="14" width="7" height="7" rx="1" />
    </svg>
  );
}

function MinusIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <line x1="5" y1="12" x2="19" y2="12" />
    </svg>
  );
}

function PlusIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <line x1="12" y1="5" x2="12" y2="19" />
      <line x1="5" y1="12" x2="19" y2="12" />
    </svg>
  );
}

function FitIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <polyline points="15 3 21 3 21 9" />
      <polyline points="9 21 3 21 3 15" />
      <line x1="21" y1="3" x2="14" y2="10" />
      <line x1="3" y1="21" x2="10" y2="14" />
    </svg>
  );
}

function CloseIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <line x1="18" y1="6" x2="6" y2="18" />
      <line x1="6" y1="6" x2="18" y2="18" />
    </svg>
  );
}

function PauseIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <rect x="6" y="4" width="4" height="16" rx="1" />
      <rect x="14" y="4" width="4" height="16" rx="1" />
    </svg>
  );
}

function LayersIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <polygon points="12 2 2 7 12 12 22 7 12 2" />
      <polyline points="2 12 12 17 22 12" />
      <polyline points="2 17 12 22 22 17" />
    </svg>
  );
}

function LinkIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <path d="M10 13a5 5 0 0 0 7.54.54l2.92-2.92a5 5 0 0 0-7.07-7.07l-1.72 1.71" />
      <path d="M14 11a5 5 0 0 0-7.54-.54l-2.92 2.92a5 5 0 0 0 7.07 7.07l1.71-1.71" />
    </svg>
  );
}

function TrashSmallIcon(): React.ReactElement {
  return (
    <svg {...ctrlSvgProps}>
      <polyline points="3 6 5 6 21 6" />
      <path d="M19 6l-1 14a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2L5 6" />
      <path d="M8 6V4a1 1 0 0 1 1-1h6a1 1 0 0 1 1 1v2" />
    </svg>
  );
}

export const BoardCanvas: React.FC<BoardCanvasProps> = ({
  nodes,
  edges,
  events,
  mission,
  stackProfile,
  nodeCatalog,
  componentGuides,
  packetSpecs,
  gridCols,
  gridRows,
  onChangeGridSize,
  theme,
  running,
  speed,
  tool,
  onChangeTool,
  selectedNodeId,
  onSelectNode,
  showGhostBlueprint,
  dockDrag,
  onClearDockDrag,
  onPlaceNode,
  onMoveNode,
  onConnectNodes,
  onDeleteNode,
  onDeleteEdge,
  onUpgradeNode,
  onRepairNode,
  bottleneckNodeId,
  totalTrucksJammed = 0,
  minGridSize,
  dropTileResolverRef,
}) => {
  const safeCols = Math.max(MIN_GRID_COLS, Math.min(MAX_GRID_COLS, gridCols || mission.gridCols || 50));
  const safeRows = Math.max(MIN_GRID_ROWS, Math.min(MAX_GRID_ROWS, gridRows || mission.gridRows || 20));

  const containerRef = useRef<HTMLDivElement | null>(null);
  const canvasRef = useRef<HTMLCanvasElement | null>(null);
  const gridControlRef = useRef<HTMLDivElement | null>(null);

  const [menu, setMenu] = useState<BoardTarget | null>(null);
  const [gridMenuOpen, setGridMenuOpen] = useState(false);
  const [draftCols, setDraftCols] = useState<string>(String(safeCols));
  const [draftRows, setDraftRows] = useState<string>(String(safeRows));
  const [zoomPercent, setZoomPercent] = useState<number>(100);
  const [cursorStyle, setCursorStyle] = useState<string>('grab');
  const [connectPromptFromId, setConnectPromptFromId] = useState<string | null>(
    tool.mode === 'connect' ? tool.fromNodeId : null,
  );

  const particleSystemRef = useRef<PacketParticleSystem>(new PacketParticleSystem());
  const localConnectFromRef = useRef<string | null>(
    tool.mode === 'connect' ? tool.fromNodeId : null,
  );

  const propsRef = useRef({
    nodes,
    edges,
    events,
    mission,
    stackProfile,
    nodeCatalog,
    componentGuides,
    packetSpecs,
    gridCols: safeCols,
    gridRows: safeRows,
    theme,
    running,
    speed,
    tool,
    onChangeTool,
    selectedNodeId,
    onSelectNode,
    showGhostBlueprint,
    dockDrag,
    onClearDockDrag,
    onPlaceNode,
    onMoveNode,
    onConnectNodes,
    onDeleteNode,
    onDeleteEdge,
    onUpgradeNode,
    onRepairNode,
    bottleneckNodeId,
    totalTrucksJammed,
  });

  propsRef.current = {
    nodes,
    edges,
    events,
    mission,
    stackProfile,
    nodeCatalog,
    componentGuides,
    packetSpecs,
    gridCols: safeCols,
    gridRows: safeRows,
    theme,
    running,
    speed,
    tool,
    onChangeTool,
    selectedNodeId,
    onSelectNode,
    showGhostBlueprint,
    dockDrag,
    onClearDockDrag,
    onPlaceNode,
    onMoveNode,
    onConnectNodes,
    onDeleteNode,
    onDeleteEdge,
    onUpgradeNode,
    onRepairNode,
    bottleneckNodeId,
    totalTrucksJammed,
  };

  // Ingest incoming Go simulation events into the 60fps visual burst queue
  useEffect(() => {
    if (events.length > 0) {
      particleSystemRef.current.ingestEvents(events, getCanvasPalette(theme));
    }
  }, [events, theme]);

  // Reset visual particles cleanly when switching missions
  useEffect(() => {
    particleSystemRef.current.reset();
    setMenu(null);
  }, [mission.id]);

  const sizeRef = useRef({ width: 0, height: 0, left: 0, top: 0 });
  const cameraRef = useRef<CameraTransform>({ originX: 80, originY: 88, zoom: 0.85 });
  const targetCameraRef = useRef<CameraTransform | null>(null);
  const hasAutoFitRef = useRef(false);

  const activePointersRef = useRef<Map<number, ActivePointer>>(new Map());
  const pinchRef = useRef<PinchState | null>(null);
  const suppressTapUntilIdleRef = useRef(false);
  const lastPointerTypeRef = useRef<string>('mouse');

  const hoverRef = useRef<HoverState>({
    mouseX: 0,
    mouseY: 0,
    insideCanvas: false,
    tile: null,
    nodeId: null,
    edgeId: null,
    repairPillNodeId: null,
    wireHandleNodeId: null,
    clientBadgeDnsId: null,
  });

  const dragRef = useRef<DragState>({
    active: false,
    mode: 'pan',
    button: 0,
    pointerId: -1,
    startX: 0,
    startY: 0,
    startOriginX: 0,
    startOriginY: 0,
    wireFromId: null,
    wireOrigin: null,
    moved: false,
  });

  const nodeHitsRef = useRef<NodeHitArea[]>([]);
  const edgeHitsRef = useRef<EdgeHitSegment[]>([]);
  const clientBadgeHitsRef = useRef<ClientBadgeHitArea[]>([]);

  useEffect(() => {
    setDraftCols(String(safeCols));
    setDraftRows(String(safeRows));
  }, [safeCols, safeRows]);

  useEffect(() => {
    if (!gridMenuOpen) return;
    const handleOutside = (event: PointerEvent) => {
      if (
        gridControlRef.current &&
        event.target instanceof Node &&
        !gridControlRef.current.contains(event.target)
      ) {
        setGridMenuOpen(false);
      }
    };
    const handleEsc = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setGridMenuOpen(false);
      }
    };
    window.addEventListener('pointerdown', handleOutside);
    window.addEventListener('keydown', handleEsc);
    return () => {
      window.removeEventListener('pointerdown', handleOutside);
      window.removeEventListener('keydown', handleEsc);
    };
  }, [gridMenuOpen]);

  const clearHoverState = useCallback(() => {
    hoverRef.current.insideCanvas = false;
    hoverRef.current.tile = null;
    hoverRef.current.nodeId = null;
    hoverRef.current.edgeId = null;
    hoverRef.current.repairPillNodeId = null;
    hoverRef.current.wireHandleNodeId = null;
    hoverRef.current.clientBadgeDnsId = null;
  }, []);

  const resolveDropAtClient = useCallback((clientX: number, clientY: number) => {
    const canvas = canvasRef.current;
    if (!canvas) return null;
    if (
      typeof document !== 'undefined' &&
      typeof document.elementFromPoint === 'function'
    ) {
      const topEl = document.elementFromPoint(clientX, clientY);
      if (topEl && topEl !== canvas && !canvas.contains(topEl)) {
        return null;
      }
    }
    const rect = canvas.getBoundingClientRect();
    return resolveCanvasDropTile(clientX, clientY, rect, cameraRef.current, {
      gridCols: propsRef.current.gridCols,
      gridRows: propsRef.current.gridRows,
    });
  }, []);

  useEffect(() => {
    if (!dropTileResolverRef) return;
    dropTileResolverRef.current = resolveDropAtClient;
    return () => {
      if (dropTileResolverRef.current === resolveDropAtClient) {
        dropTileResolverRef.current = null;
      }
    };
  }, [dropTileResolverRef, resolveDropAtClient]);

  // Handle drag-from-dock release directly when caller uses dockDrag + onClearDockDrag
  const isDockDragging = Boolean(dockDrag);
  useEffect(() => {
    if (!isDockDragging || dropTileResolverRef) {
      return;
    }
    const handleWindowPointerUp = (event: PointerEvent) => {
      const cur = propsRef.current;
      if (!cur.dockDrag) return;
      const tile = resolveDropAtClient(event.clientX, event.clientY);
      if (tile && canPlaceNodeAt(cur.nodes, cur.gridCols, cur.gridRows, tile.gx, tile.gy)) {
        cur.onPlaceNode(cur.dockDrag.kind, tile.gx, tile.gy);
        cur.onChangeTool({ mode: 'select' });
      }
      cur.onClearDockDrag();
    };
    const handleEscape = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        propsRef.current.onClearDockDrag();
      }
    };
    window.addEventListener('pointerup', handleWindowPointerUp);
    window.addEventListener('keydown', handleEscape);
    return () => {
      window.removeEventListener('pointerup', handleWindowPointerUp);
      window.removeEventListener('keydown', handleEscape);
    };
  }, [isDockDragging, dropTileResolverRef, resolveDropAtClient]);

  const startPinchFromActivePointers = useCallback(() => {
    const entries = Array.from(activePointersRef.current.entries());
    if (entries.length < 2) {
      pinchRef.current = null;
      return;
    }
    const [id1, p1] = entries[0];
    const [id2, p2] = entries[1];
    const midX = (p1.x + p2.x) * 0.5;
    const midY = (p1.y + p2.y) * 0.5;
    const startDist = Math.max(12, Math.hypot(p2.x - p1.x, p2.y - p1.y));
    const cam = cameraRef.current;
    const startWorld = screenToGrid(midX, midY, cam.originX, cam.originY, cam.zoom);

    pinchRef.current = {
      active: true,
      pointerIds: [id1, id2],
      startDist,
      startZoom: cam.zoom,
      startWorldX: startWorld.gx,
      startWorldY: startWorld.gy,
    };
  }, []);

  useEffect(() => {
    if (tool.mode === 'connect') {
      localConnectFromRef.current = tool.fromNodeId;
      setConnectPromptFromId(tool.fromNodeId);
    } else {
      localConnectFromRef.current = null;
      setConnectPromptFromId(null);
    }
  }, [tool]);

  useEffect(() => {
    if (connectPromptFromId && !nodes.some((n) => n.id === connectPromptFromId)) {
      localConnectFromRef.current = null;
      setConnectPromptFromId(null);
    }
  }, [connectPromptFromId, nodes]);

  const fitCameraToMission = useCallback((instant: boolean) => {
    const { width, height } = sizeRef.current;
    if (width < 40 || height < 40) {
      return;
    }
    const cur = propsRef.current;
    const isFoundation = cur.mission.act === 'foundations' || cur.mission.act === 'scale';
    const fitted = computeSmartFitCamera(
      cur.gridCols,
      cur.gridRows,
      cur.nodes,
      width,
      height,
      {
        minVisibleCols: isFoundation ? 12 : 14,
        minVisibleRows: isFoundation ? 8 : 9,
        minZoom: MIN_ZOOM,
      },
    );
    hasAutoFitRef.current = true;
    if (instant) {
      cameraRef.current = fitted;
      targetCameraRef.current = null;
      setZoomPercent(Math.round(fitted.zoom * 100));
    } else {
      targetCameraRef.current = fitted;
    }
  }, []);

  const prevMissionIdRef = useRef<string>(mission.id);
  const prevNodePositionsRef = useRef<Map<string, string>>(
    new Map(nodes.map((n) => [n.id, `${n.gridX},${n.gridY}`])),
  );

  // Auto-fit when switching missions, hydrating initial nodes, or swapping topology in bulk
  // (Show Solution / Try It Yourself / Reset / Snapshot import), never on single-node edits.
  useEffect(() => {
    const nextPositions = new Map<string, string>();
    for (let i = 0; i < nodes.length; i += 1) {
      const n = nodes[i];
      nextPositions.set(n.id, `${n.gridX},${n.gridY}`);
    }

    const missionChanged = prevMissionIdRef.current !== mission.id;
    const prevPositions = prevNodePositionsRef.current;
    const initialHydration = prevPositions.size === 0 && nextPositions.size > 0;
    const bulkSwapped = !missionChanged && isBulkTopologySwap(prevPositions, nextPositions);

    prevMissionIdRef.current = mission.id;
    prevNodePositionsRef.current = nextPositions;

    if (missionChanged || initialHydration || bulkSwapped) {
      hasAutoFitRef.current = false;
      fitCameraToMission(true);
    }
  }, [mission.id, nodes, fitCameraToMission]);

  // High-DPI ResizeObserver with camera lock on container resize
  useEffect(() => {
    const container = containerRef.current;
    const canvas = canvasRef.current;
    if (!container || !canvas) {
      return;
    }

    const applySize = (w: number, h: number) => {
      if (w < 2 || h < 2) {
        return;
      }
      const liveRect = container.getBoundingClientRect();
      const nextLeft = liveRect.left;
      const nextTop = liveRect.top;
      const maxDpr = w * h > 1_100_000 ? 2 : 2.5;
      const dpr = Math.min(window.devicePixelRatio || 1, maxDpr);
      const prev = sizeRef.current;
      const targetPixelW = Math.max(1, Math.round(w * dpr));
      const targetPixelH = Math.max(1, Math.round(h * dpr));

      if (
        hasAutoFitRef.current &&
        Math.abs(w - prev.width) < 0.5 &&
        Math.abs(h - prev.height) < 0.5 &&
        Math.abs(nextLeft - prev.left) < 0.5 &&
        Math.abs(nextTop - prev.top) < 0.5 &&
        canvas.width === targetPixelW &&
        canvas.height === targetPixelH
      ) {
        return;
      }

      const hadValidPrev = prev.width >= 40 && prev.height >= 40;
      sizeRef.current = { width: w, height: h, left: nextLeft, top: nextTop };

      if (canvas.width !== targetPixelW || canvas.height !== targetPixelH) {
        canvas.width = targetPixelW;
        canvas.height = targetPixelH;
      }

      if (!hasAutoFitRef.current || !hadValidPrev) {
        targetCameraRef.current = null;
        fitCameraToMission(true);
      } else {
        targetCameraRef.current = null;
        cameraRef.current = preserveCameraOnContainerResize(
          cameraRef.current,
          { left: prev.left, top: prev.top },
          { left: nextLeft, top: nextTop },
        );
      }
    };

    const rect = container.getBoundingClientRect();
    applySize(rect.width, rect.height);

    if (typeof ResizeObserver === 'function') {
      const observer = new ResizeObserver((entries) => {
        for (const entry of entries) {
          applySize(entry.contentRect.width, entry.contentRect.height);
        }
      });
      observer.observe(container);
      return () => observer.disconnect();
    }
    return undefined;
  }, [fitCameraToMission]);

  // Escape & window blur clean up canvas-local drag/pinch/wire states
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key !== 'Escape') {
        return;
      }
      if (dragRef.current.active) {
        suppressTapUntilIdleRef.current = true;
        dragRef.current.active = false;
        dragRef.current.moved = false;
        dragRef.current.wireFromId = null;
        dragRef.current.wireOrigin = null;
        dragRef.current.pointerId = -1;
        return;
      }
      if (localConnectFromRef.current) {
        localConnectFromRef.current = null;
        setConnectPromptFromId(null);
      }
    };

    const handleWindowBlur = () => {
      activePointersRef.current.clear();
      pinchRef.current = null;
      suppressTapUntilIdleRef.current = false;
      dragRef.current.active = false;
      dragRef.current.moved = false;
      dragRef.current.wireFromId = null;
      dragRef.current.wireOrigin = null;
      dragRef.current.pointerId = -1;
      clearHoverState();
    };

    window.addEventListener('keydown', handleKeyDown);
    window.addEventListener('blur', handleWindowBlur);
    return () => {
      window.removeEventListener('keydown', handleKeyDown);
      window.removeEventListener('blur', handleWindowBlur);
    };
  }, [clearHoverState]);

  const updateHoverAt = useCallback((sx: number, sy: number, isTouch = false, includeWires = false) => {
    const cam = cameraRef.current;
    const { gridCols: cols, gridRows: rows, nodes: curNodes, tool: curTool } = propsRef.current;
    const rawTile = screenToTile(sx, sy, cam.originX, cam.originY, cam.zoom);
    const tile = isInsideGrid(rawTile.gx, rawTile.gy, cols, rows) ? rawTile : null;

    let repairPillNodeId: string | null = null;
    let wireHandleNodeId: string | null = null;
    let nodeId: string | null = null;
    let edgeId: string | null = null;

    const hits = nodeHitsRef.current;

    // 1. Repair pills (min 44x44px touch target)
    if (curTool.mode !== 'delete') {
      let bestPillDistSq = Number.POSITIVE_INFINITY;
      for (let i = hits.length - 1; i >= 0; i -= 1) {
        const h = hits[i];
        if (!h.repairPill) continue;
        const pillBox = isTouch ? expandRectToMinSize(h.repairPill, 44, 44) : h.repairPill;
        if (pointInRect(sx, sy, pillBox)) {
          const pcx = h.repairPill.x + h.repairPill.w * 0.5;
          const pcy = h.repairPill.y + h.repairPill.h * 0.5;
          const distSq = (sx - pcx) * (sx - pcx) + (sy - pcy) * (sy - pcy);
          if (distSq < bestPillDistSq) {
            bestPillDistSq = distSq;
            repairPillNodeId = h.nodeId;
            nodeId = h.nodeId;
          }
        }
      }
    }

    // 2. Quick-wire '+' handle
    if (!nodeId) {
      let bestHandleDist = Number.POSITIVE_INFINITY;
      for (let i = hits.length - 1; i >= 0; i -= 1) {
        const h = hits[i];
        if (!h.wireHandle) continue;
        const handleRadius = isTouch ? Math.max(22, h.wireHandle.r + 12) : h.wireHandle.r + 4;
        const dist = Math.hypot(sx - h.wireHandle.x, sy - h.wireHandle.y);
        if (dist <= handleRadius && dist < bestHandleDist) {
          bestHandleDist = dist;
          wireHandleNodeId = h.nodeId;
          nodeId = h.nodeId;
        }
      }
    }

    // 3. Tight tile body hit
    if (!nodeId) {
      const tightHalfW = (NODE_HALF_W + (isTouch ? 1 : 3)) * cam.zoom;
      const tightHalfH = (NODE_HALF_H + (isTouch ? 1 : 3)) * cam.zoom;
      let bestNodeDistSq = Number.POSITIVE_INFINITY;
      for (let i = hits.length - 1; i >= 0; i -= 1) {
        const h = hits[i];
        if (Math.abs(sx - h.cx) <= tightHalfW && Math.abs(sy - h.cy) <= tightHalfH) {
          const distSq = (sx - h.cx) * (sx - h.cx) + (sy - h.cy) * (sy - h.cy);
          if (distSq < bestNodeDistSq) {
            bestNodeDistSq = distSq;
            nodeId = h.nodeId;
          }
        }
      }
    }

    // 4. Edge delete / right-click corridor
    if (!nodeId && (curTool.mode === 'delete' || includeWires)) {
      let bestDist = isTouch ? 24 : 12;
      const segs = edgeHitsRef.current;
      for (let i = 0; i < segs.length; i += 1) {
        const seg = segs[i];
        const d = pointToSegmentDistance(sx, sy, seg.ax, seg.ay, seg.bx, seg.by);
        if (d < bestDist) {
          bestDist = d;
          edgeId = seg.edgeId;
        }
      }
    }

    // 5. Expanded node fallback
    if (!nodeId && !edgeId) {
      const expHalfW = Math.max(22, (NODE_HALF_W + 4) * cam.zoom);
      const expHalfH = Math.max(isTouch ? 22 : 19, (NODE_HALF_H + 4) * cam.zoom);
      let bestNodeDistSq = Number.POSITIVE_INFINITY;
      for (let i = hits.length - 1; i >= 0; i -= 1) {
        const h = hits[i];
        if (Math.abs(sx - h.cx) <= expHalfW && Math.abs(sy - h.cy) <= expHalfH) {
          const distSq = (sx - h.cx) * (sx - h.cx) + (sy - h.cy) * (sy - h.cy);
          if (distSq < bestNodeDistSq) {
            bestNodeDistSq = distSq;
            nodeId = h.nodeId;
          }
        }
      }
    }

    // 6. Full-tile occupant fallback
    if (!nodeId && !edgeId && tile) {
      const tileNode = curNodes.find((n) => n.gridX === tile.gx && n.gridY === tile.gy);
      if (tileNode) {
        nodeId = tileNode.id;
      }
    }

    let clientBadgeDnsId: string | null = null;
    if (!nodeId && !edgeId) {
      const clientHits = clientBadgeHitsRef.current;
      for (let i = clientHits.length - 1; i >= 0; i -= 1) {
        if (pointInRect(sx, sy, clientHits[i].box)) {
          clientBadgeDnsId = clientHits[i].dnsNodeId;
          break;
        }
      }
    }

    hoverRef.current.mouseX = sx;
    hoverRef.current.mouseY = sy;
    hoverRef.current.tile = tile;
    hoverRef.current.nodeId = nodeId;
    hoverRef.current.edgeId = edgeId;
    hoverRef.current.repairPillNodeId = repairPillNodeId;
    hoverRef.current.wireHandleNodeId = wireHandleNodeId;
    hoverRef.current.clientBadgeDnsId = clientBadgeDnsId;

    const hoveredNode = nodeId ? curNodes.find((n) => n.id === nodeId) : undefined;
    const isRepairTarget =
      Boolean(repairPillNodeId) ||
      Boolean(hoveredNode && (hoveredNode.status === 'down' || hoveredNode.status === 'repairing'));

    let nextCursor = 'grab';
    if (dragRef.current.active) {
      nextCursor = dragRef.current.mode === 'wire' ? 'crosshair' : 'grabbing';
    } else if (wireHandleNodeId) {
      nextCursor = 'crosshair';
    } else if (isRepairTarget && curTool.mode === 'select') {
      nextCursor = 'pointer';
    } else if (curTool.mode === 'place') {
      nextCursor = tile ? 'crosshair' : 'not-allowed';
    } else if (curTool.mode === 'connect' || localConnectFromRef.current) {
      nextCursor = nodeId ? 'pointer' : 'crosshair';
    } else if (curTool.mode === 'delete') {
      nextCursor = nodeId || edgeId ? 'pointer' : 'crosshair';
    } else if (nodeId) {
      nextCursor = 'grab';
    } else if (clientBadgeDnsId) {
      nextCursor = 'help';
    }
    setCursorStyle((prev) => (prev === nextCursor ? prev : nextCursor));
  }, []);

  const applyZoomAround = useCallback((factor: number, anchorX: number, anchorY: number) => {
    targetCameraRef.current = null;
    const next = zoomCameraAround(cameraRef.current, factor, anchorX, anchorY, MIN_ZOOM, MAX_ZOOM);
    if (next === cameraRef.current) {
      return;
    }
    cameraRef.current = next;
    setZoomPercent(Math.round(next.zoom * 100));
  }, []);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const onWheel = (event: WheelEvent) => {
      event.preventDefault();
      const rect = canvas.getBoundingClientRect();
      const sx = event.clientX - rect.left;
      const sy = event.clientY - rect.top;
      const delta = Math.max(-120, Math.min(120, event.deltaY));
      const base = event.ctrlKey ? 1.01 : 1.0014;
      const factor = Math.pow(base, -delta);
      applyZoomAround(factor, sx, sy);
      updateHoverAt(sx, sy, false);
    };
    const preventSafariGesture = (event: Event) => {
      event.preventDefault();
    };
    canvas.addEventListener('wheel', onWheel, { passive: false });
    canvas.addEventListener('gesturestart', preventSafariGesture, { passive: false });
    canvas.addEventListener('gesturechange', preventSafariGesture, { passive: false });
    return () => {
      canvas.removeEventListener('wheel', onWheel);
      canvas.removeEventListener('gesturestart', preventSafariGesture);
      canvas.removeEventListener('gesturechange', preventSafariGesture);
    };
  }, [applyZoomAround, updateHoverAt]);

  const handlePointerDown = useCallback(
    (event: React.PointerEvent<HTMLCanvasElement>) => {
      const canvas = canvasRef.current;
      if (!canvas) return;
      const rect = canvas.getBoundingClientRect();
      const sx = event.clientX - rect.left;
      const sy = event.clientY - rect.top;
      const isTouch = event.pointerType === 'touch';
      lastPointerTypeRef.current = event.pointerType || 'mouse';

      activePointersRef.current.set(event.pointerId, {
        x: sx,
        y: sy,
        pointerType: event.pointerType || 'mouse',
      });

      if (isTouch) {
        try {
          canvas.setPointerCapture(event.pointerId);
        } catch {
          // Ignore synthetic pointer capture rejections
        }
      }

      if (activePointersRef.current.size >= 2) {
        suppressTapUntilIdleRef.current = true;
        targetCameraRef.current = null;
        if (dragRef.current.active) {
          dragRef.current.active = false;
          dragRef.current.moved = false;
          dragRef.current.wireFromId = null;
          dragRef.current.wireOrigin = null;
          dragRef.current.pointerId = -1;
        }
        clearHoverState();
        startPinchFromActivePointers();
        return;
      }

      hoverRef.current.insideCanvas = true;
      updateHoverAt(sx, sy, isTouch);

      const { tool: curTool } = propsRef.current;
      const hover = hoverRef.current;
      const isPrimaryButton = event.button === 0 || (isTouch && event.button <= 0);

      // Quick-wire '+' handle drag or click-to-arm
      if (isPrimaryButton && curTool.mode === 'select' && hover.wireHandleNodeId) {
        try {
          canvas.setPointerCapture(event.pointerId);
        } catch {
          // Ignore
        }
        dragRef.current = {
          active: true,
          mode: 'wire',
          button: event.button,
          pointerId: event.pointerId,
          startX: sx,
          startY: sy,
          startOriginX: cameraRef.current.originX,
          startOriginY: cameraRef.current.originY,
          wireFromId: hover.wireHandleNodeId,
          wireOrigin: 'handle',
          moved: false,
        };
        setCursorStyle('crosshair');
        return;
      }

      // Connect mode drag A -> B
      if (
        isPrimaryButton &&
        curTool.mode === 'connect' &&
        !localConnectFromRef.current &&
        hover.nodeId
      ) {
        try {
          canvas.setPointerCapture(event.pointerId);
        } catch {
          // Ignore
        }
        dragRef.current = {
          active: true,
          mode: 'wire',
          button: event.button,
          pointerId: event.pointerId,
          startX: sx,
          startY: sy,
          startOriginX: cameraRef.current.originX,
          startOriginY: cameraRef.current.originY,
          wireFromId: hover.nodeId,
          wireOrigin: 'connect',
          moved: false,
        };
        setCursorStyle('crosshair');
        return;
      }

      const movingId =
        isPrimaryButton &&
        curTool.mode === 'select' &&
        !localConnectFromRef.current &&
        !hover.repairPillNodeId
          ? hover.nodeId
          : null;
      const allowLeftPan =
        isPrimaryButton &&
        curTool.mode === 'select' &&
        !hover.nodeId &&
        !hover.repairPillNodeId;

      if (event.button === 1 || event.button === 2 || allowLeftPan || movingId) {
        targetCameraRef.current = null;
        try {
          canvas.setPointerCapture(event.pointerId);
        } catch {
          // Ignore
        }
        dragRef.current = {
          active: true,
          mode: movingId ? 'move' : 'pan',
          movingId: movingId ?? undefined,
          button: event.button,
          pointerId: event.pointerId,
          startX: sx,
          startY: sy,
          startOriginX: cameraRef.current.originX,
          startOriginY: cameraRef.current.originY,
          wireFromId: null,
          wireOrigin: null,
          moved: false,
        };
      }
    },
    [clearHoverState, startPinchFromActivePointers, updateHoverAt],
  );

  const handlePointerMove = useCallback(
    (event: React.PointerEvent<HTMLCanvasElement>) => {
      const canvas = canvasRef.current;
      if (!canvas) return;
      const rect = canvas.getBoundingClientRect();
      const sx = event.clientX - rect.left;
      const sy = event.clientY - rect.top;
      const isTouch = event.pointerType === 'touch';
      lastPointerTypeRef.current = event.pointerType || 'mouse';

      if (
        event.pointerType === 'mouse' &&
        event.buttons === 0 &&
        activePointersRef.current.has(event.pointerId)
      ) {
        activePointersRef.current.delete(event.pointerId);
      }

      if (activePointersRef.current.has(event.pointerId)) {
        activePointersRef.current.set(event.pointerId, {
          x: sx,
          y: sy,
          pointerType: event.pointerType || 'mouse',
        });
      } else if (isTouch) {
        return;
      }

      const pinch = pinchRef.current;
      if (pinch && pinch.active) {
        const p1 = activePointersRef.current.get(pinch.pointerIds[0]);
        const p2 = activePointersRef.current.get(pinch.pointerIds[1]);
        if (p1 && p2) {
          const midX = (p1.x + p2.x) * 0.5;
          const midY = (p1.y + p2.y) * 0.5;
          const dist = Math.max(12, Math.hypot(p2.x - p1.x, p2.y - p1.y));
          const nextZoom = Math.max(
            MIN_ZOOM,
            Math.min(MAX_ZOOM, pinch.startZoom * (dist / pinch.startDist)),
          );
          const step = TILE_SIZE * nextZoom;
          const cam = cameraRef.current;
          cam.zoom = nextZoom;
          cam.originX = midX - (pinch.startWorldX + 0.5) * step;
          cam.originY = midY - (pinch.startWorldY + 0.5) * step;
          targetCameraRef.current = null;
          const nextPct = Math.round(nextZoom * 100);
          setZoomPercent((prev) => (prev === nextPct ? prev : nextPct));
        }
        return;
      }

      if (suppressTapUntilIdleRef.current) {
        return;
      }

      hoverRef.current.insideCanvas = true;

      const drag = dragRef.current;
      if (drag.active && (drag.pointerId === -1 || drag.pointerId === event.pointerId)) {
        const dx = sx - drag.startX;
        const dy = sy - drag.startY;
        const dragSlop = isTouch ? 10 : 4;
        if (Math.hypot(dx, dy) > dragSlop) {
          drag.moved = true;
        }
        if (drag.mode === 'pan' && drag.moved) {
          cameraRef.current.originX = drag.startOriginX + dx;
          cameraRef.current.originY = drag.startOriginY + dy;
          setCursorStyle('grabbing');
        }
      }

      updateHoverAt(sx, sy, isTouch);
    },
    [updateHoverAt],
  );

  const handlePointerUp = useCallback(
    (event: React.PointerEvent<HTMLCanvasElement>) => {
      const canvas = canvasRef.current;
      if (!canvas) return;
      const rect = canvas.getBoundingClientRect();
      const sx = event.clientX - rect.left;
      const sy = event.clientY - rect.top;
      const isTouch = event.pointerType === 'touch';
      lastPointerTypeRef.current = event.pointerType || 'mouse';

      activePointersRef.current.delete(event.pointerId);
      if (canvas.hasPointerCapture && canvas.hasPointerCapture(event.pointerId)) {
        try {
          canvas.releasePointerCapture(event.pointerId);
        } catch {
          // Ignore
        }
      }

      if (
        pinchRef.current &&
        (pinchRef.current.pointerIds[0] === event.pointerId ||
          pinchRef.current.pointerIds[1] === event.pointerId)
      ) {
        pinchRef.current = null;
        if (activePointersRef.current.size >= 2) {
          startPinchFromActivePointers();
        }
      }

      if (suppressTapUntilIdleRef.current) {
        if (activePointersRef.current.size === 0) {
          suppressTapUntilIdleRef.current = false;
        }
        if (isTouch) clearHoverState();
        return;
      }

      updateHoverAt(sx, sy, isTouch, event.button === 2);

      const drag = dragRef.current;
      const matchesDrag = drag.active && (drag.pointerId === -1 || drag.pointerId === event.pointerId);
      const wasDragging = matchesDrag;
      const didMove = matchesDrag ? drag.moved : false;
      const dragMode = drag.mode;
      const wireFromId = drag.wireFromId;
      const wireOrigin = drag.wireOrigin;
      const movingId = drag.movingId;

      if (wasDragging) {
        drag.active = false;
        drag.moved = false;
        drag.wireFromId = null;
        drag.wireOrigin = null;
        drag.movingId = undefined;
        drag.pointerId = -1;
      }

      const cur = propsRef.current;
      const hover = hoverRef.current;

      try {
        // 1. Finish quick-wire / connect press-and-drag OR tap-to-arm
        if (wasDragging && dragMode === 'wire' && wireFromId) {
          if (didMove) {
            if (hover.nodeId && hover.nodeId !== wireFromId) {
              cur.onConnectNodes(wireFromId, hover.nodeId);
            }
            localConnectFromRef.current = null;
            setConnectPromptFromId(null);
          } else if (wireOrigin === 'handle') {
            if (localConnectFromRef.current === wireFromId) {
              localConnectFromRef.current = null;
              setConnectPromptFromId(null);
            } else {
              localConnectFromRef.current = wireFromId;
              setConnectPromptFromId(wireFromId);
            }
          } else if (wireOrigin === 'connect') {
            const activeFrom = localConnectFromRef.current;
            if (!activeFrom) {
              localConnectFromRef.current = wireFromId;
              setConnectPromptFromId(wireFromId);
            } else if (activeFrom === wireFromId) {
              localConnectFromRef.current = null;
              setConnectPromptFromId(null);
            } else {
              cur.onConnectNodes(activeFrom, wireFromId);
              localConnectFromRef.current = null;
              setConnectPromptFromId(null);
            }
          }
          if (!isTouch) updateHoverAt(sx, sy, false);
          return;
        }

        // 2. Finish node drag-move
        if (wasDragging && dragMode === 'move' && didMove && movingId) {
          const underCursor =
            typeof document !== 'undefined' && typeof document.elementFromPoint === 'function'
              ? document.elementFromPoint(event.clientX, event.clientY)
              : canvas;
          if (
            hover.tile &&
            (!underCursor || underCursor === canvas) &&
            canMoveBuilding(
              cur.nodes,
              { gridCols: cur.gridCols, gridRows: cur.gridRows },
              movingId,
              hover.tile.gx,
              hover.tile.gy,
            )
          ) {
            cur.onMoveNode(movingId, hover.tile.gx, hover.tile.gy);
          }
          setCursorStyle('grab');
          return;
        }

        // 3. Right-click context menu
        if (event.button === 2 && wasDragging && !didMove) {
          const targetNodeId = hover.nodeId ?? hover.wireHandleNodeId ?? hover.repairPillNodeId;
          if (targetNodeId || hover.edgeId) {
            setMenu({
              x: sx,
              y: sy,
              nodeId: targetNodeId,
              edgeId: targetNodeId ? null : hover.edgeId,
            });
          }
          if (localConnectFromRef.current) {
            localConnectFromRef.current = null;
            setConnectPromptFromId(null);
          }
          if (cur.tool.mode !== 'select') {
            cur.onChangeTool({ mode: 'select' });
          }
          if (!isTouch) updateHoverAt(sx, sy, false);
          return;
        }

        const isPrimaryAction = event.button === 0 || (isTouch && event.button <= 0);
        if (!isPrimaryAction || didMove) {
          if (!isTouch) updateHoverAt(sx, sy, false);
          return;
        }

        // 4. Click repair pointer pill above down/repairing node
        if (cur.tool.mode !== 'delete' && hover.repairPillNodeId) {
          cur.onRepairNode(hover.repairPillNodeId);
          cur.onSelectNode(hover.repairPillNodeId);
          return;
        }

        // 5. Place tool
        if (cur.tool.mode === 'place') {
          if (
            hover.nodeId &&
            cur.nodes.some(
              (node) =>
                node.id === hover.nodeId &&
                node.gridX === hover.tile?.gx &&
                node.gridY === hover.tile.gy,
            )
          ) {
            cur.onChangeTool({ mode: 'select' });
            cur.onSelectNode(hover.nodeId);
            return;
          }
          if (
            hover.tile &&
            canPlaceNodeAt(cur.nodes, cur.gridCols, cur.gridRows, hover.tile.gx, hover.tile.gy)
          ) {
            cur.onPlaceNode(cur.tool.kind, hover.tile.gx, hover.tile.gy);
          }
          return;
        }

        // 6. Connect tool
        if (cur.tool.mode === 'connect') {
          const activeFrom = localConnectFromRef.current;
          if (hover.nodeId) {
            if (!activeFrom) {
              localConnectFromRef.current = hover.nodeId;
              setConnectPromptFromId(hover.nodeId);
            } else if (activeFrom === hover.nodeId) {
              localConnectFromRef.current = null;
              setConnectPromptFromId(null);
            } else {
              cur.onConnectNodes(activeFrom, hover.nodeId);
              localConnectFromRef.current = null;
              setConnectPromptFromId(null);
            }
          } else {
            localConnectFromRef.current = null;
            setConnectPromptFromId(null);
          }
          return;
        }

        // 7. Delete tool
        if (cur.tool.mode === 'delete') {
          if (hover.nodeId) {
            const target = cur.nodes.find((n) => n.id === hover.nodeId);
            if (target && !target.locked) {
              cur.onDeleteNode(target.id);
              cur.onChangeTool({ mode: 'select' });
            }
          } else if (hover.edgeId) {
            cur.onDeleteEdge(hover.edgeId);
            cur.onChangeTool({ mode: 'select' });
          }
          return;
        }

        // 8. Select mode: finish armed quick-wire
        if (localConnectFromRef.current) {
          const armedFrom = localConnectFromRef.current;
          if (hover.nodeId && hover.nodeId !== armedFrom) {
            cur.onConnectNodes(armedFrom, hover.nodeId);
          }
          localConnectFromRef.current = null;
          setConnectPromptFromId(null);
          return;
        }

        // 9. Select mode: node click (repair if down/repairing, Shift+click to wire, else select)
        if (hover.nodeId) {
          if (event.shiftKey && cur.selectedNodeId && cur.selectedNodeId !== hover.nodeId) {
            cur.onConnectNodes(cur.selectedNodeId, hover.nodeId);
            return;
          }
          const clickedNode = cur.nodes.find((n) => n.id === hover.nodeId);
          if (
            clickedNode &&
            (clickedNode.status === 'down' || clickedNode.status === 'repairing')
          ) {
            cur.onRepairNode(clickedNode.id);
          }
          cur.onSelectNode(hover.nodeId);
        } else {
          cur.onSelectNode(null);
        }
      } finally {
        if (isTouch) clearHoverState();
      }
    },
    [clearHoverState, startPinchFromActivePointers, updateHoverAt],
  );

  const handlePointerCancel = useCallback(
    (event: React.PointerEvent<HTMLCanvasElement>) => {
      const canvas = canvasRef.current;
      activePointersRef.current.delete(event.pointerId);
      if (canvas && canvas.hasPointerCapture && canvas.hasPointerCapture(event.pointerId)) {
        try {
          canvas.releasePointerCapture(event.pointerId);
        } catch {
          // Ignore
        }
      }

      if (
        dragRef.current.active &&
        (dragRef.current.pointerId === -1 || dragRef.current.pointerId === event.pointerId)
      ) {
        dragRef.current.active = false;
        dragRef.current.moved = false;
        dragRef.current.wireFromId = null;
        dragRef.current.wireOrigin = null;
        dragRef.current.movingId = undefined;
        dragRef.current.pointerId = -1;
      }

      if (
        pinchRef.current &&
        (pinchRef.current.pointerIds[0] === event.pointerId ||
          pinchRef.current.pointerIds[1] === event.pointerId)
      ) {
        pinchRef.current = null;
        if (activePointersRef.current.size >= 2) {
          startPinchFromActivePointers();
        }
      }

      if (activePointersRef.current.size === 0) {
        suppressTapUntilIdleRef.current = false;
        pinchRef.current = null;
      }

      if (event.pointerType === 'touch') {
        clearHoverState();
      }
    },
    [clearHoverState, startPinchFromActivePointers],
  );

  const handleDoubleClick = useCallback((event: React.MouseEvent<HTMLCanvasElement>) => {
    event.preventDefault();
  }, []);

  const handlePointerLeave = useCallback(() => {
    clearHoverState();
  }, [clearHoverState]);

  // 60fps Canvas2D render loop
  useEffect(() => {
    let rafId = 0;
    let lastTimestamp = performance.now();

    const renderFrame = (now: number) => {
      rafId = window.requestAnimationFrame(renderFrame);

      const dt = Math.min(0.05, Math.max(0, (now - lastTimestamp) / 1000));
      lastTimestamp = now;

      const canvas = canvasRef.current;
      if (!canvas) return;
      const ctx = canvas.getContext('2d');
      if (!ctx) return;

      const { width, height } = sizeRef.current;
      if (width < 2 || height < 2) return;

      const cur = propsRef.current;
      const palette = getCanvasPalette(cur.theme);

      // Step 60fps visual packet particles & bursts
      const particleSystem = particleSystemRef.current;
      particleSystem.step(dt, cur.running, cur.speed, cur.nodes, cur.edges, cur.packetSpecs);

      // Smooth camera interpolation for Fit view
      if (targetCameraRef.current) {
        const cam = cameraRef.current;
        const tgt = targetCameraRef.current;
        const ease = 1 - Math.exp(-10 * dt);
        cam.originX += (tgt.originX - cam.originX) * ease;
        cam.originY += (tgt.originY - cam.originY) * ease;
        cam.zoom += (tgt.zoom - cam.zoom) * ease;
        if (
          Math.abs(tgt.originX - cam.originX) < 0.35 &&
          Math.abs(tgt.originY - cam.originY) < 0.35 &&
          Math.abs(tgt.zoom - cam.zoom) < 0.002
        ) {
          cameraRef.current = { ...tgt };
          targetCameraRef.current = null;
          setZoomPercent(Math.round(tgt.zoom * 100));
        }
      }

      const cam = cameraRef.current;
      const hover = hoverRef.current;
      const drag = dragRef.current;
      const wallTime = now * 0.001;

      ctx.setTransform(canvas.width / width, 0, 0, canvas.height / height, 0, 0);

      // =======================================================================
      // LAYER 1: ONORA CLINICAL DRAFTING FLOOR & AXIS INDICES
      // =======================================================================
      ctx.fillStyle = palette.voidBg;
      ctx.fillRect(0, 0, width, height);

      const cols = cur.gridCols;
      const rows = cur.gridRows;
      const tilePx = TILE_SIZE * cam.zoom;
      const boardX = cam.originX;
      const boardY = cam.originY;
      const boardW = cols * tilePx;
      const boardH = rows * tilePx;

      const visLeft = Math.max(0, boardX);
      const visTop = Math.max(0, boardY);
      const visRight = Math.min(width, boardX + boardW);
      const visBottom = Math.min(height, boardY + boardH);

      if (visRight > visLeft && visBottom > visTop) {
        ctx.fillStyle = palette.floor;
        ctx.fillRect(visLeft, visTop, visRight - visLeft, visBottom - visTop);
      }

      // Whisper-quiet hovered column & row guide
      if (hover.insideCanvas && hover.tile && visRight > visLeft && visBottom > visTop) {
        ctx.fillStyle = palette.hoverGuideFill;
        ctx.fillRect(boardX + hover.tile.gx * tilePx, visTop, tilePx, visBottom - visTop);
        ctx.fillRect(visLeft, boardY + hover.tile.gy * tilePx, visRight - visLeft, tilePx);
      }

      // Viewport-culled hairline 1px gridlines
      const visColStart = Math.max(1, Math.floor((0 - boardX) / tilePx));
      const visColEnd = Math.min(cols - 1, Math.ceil((width - boardX) / tilePx));
      const visRowStart = Math.max(1, Math.floor((0 - boardY) / tilePx));
      const visRowEnd = Math.min(rows - 1, Math.ceil((height - boardY) / tilePx));

      if (visRight > visLeft && visBottom > visTop) {
        ctx.strokeStyle = palette.gridLine;
        ctx.lineWidth = 1;
        ctx.beginPath();
        for (let c = visColStart; c <= visColEnd; c += 1) {
          const x = Math.round(boardX + c * tilePx) + 0.5;
          ctx.moveTo(x, visTop);
          ctx.lineTo(x, visBottom);
        }
        for (let r = visRowStart; r <= visRowEnd; r += 1) {
          const y = Math.round(boardY + r * tilePx) + 0.5;
          ctx.moveTo(visLeft, y);
          ctx.lineTo(visRight, y);
        }
        ctx.stroke();
      }

      // Hairline perimeter border (switches to gold when paused)
      const xL = Math.round(boardX);
      const yT = Math.round(boardY);
      const xR = Math.round(boardX + boardW);
      const yB = Math.round(boardY + boardH);
      ctx.strokeStyle = !cur.running ? palette.gold : palette.boardBorder;
      ctx.lineWidth = 1;
      ctx.strokeRect(xL + 0.5, yT + 0.5, xR - xL, yB - yT);

      // Editorial gold corner registration brackets on the drafting floor
      {
        const arm = 9;
        ctx.beginPath();
        ctx.moveTo(xL, yT + arm);
        ctx.lineTo(xL, yT);
        ctx.lineTo(xL + arm, yT);
        ctx.moveTo(xR - arm, yT);
        ctx.lineTo(xR, yT);
        ctx.lineTo(xR, yT + arm);
        ctx.moveTo(xR, yB - arm);
        ctx.lineTo(xR, yB);
        ctx.lineTo(xR - arm, yB);
        ctx.moveTo(xL + arm, yB);
        ctx.lineTo(xL, yB);
        ctx.lineTo(xL, yB - arm);
        ctx.strokeStyle = palette.gold;
        ctx.lineWidth = 1.6;
        ctx.lineCap = 'round';
        ctx.lineJoin = 'round';
        ctx.stroke();
      }

      // Viewport-culled IBM Plex Mono axis indices
      if (visRight > visLeft && visBottom > visTop) {
        ctx.font = `500 9px ${CANVAS_FONTS.mono}`;
        const labelStep = tilePx < 13 ? 5 : tilePx < 22 ? 2 : 1;
        const firstCol = Math.max(0, Math.floor((0 - boardX) / tilePx));
        const lastCol = Math.min(cols - 1, Math.ceil((width - boardX) / tilePx));
        const firstRow = Math.max(0, Math.floor((0 - boardY) / tilePx));
        const lastRow = Math.min(rows - 1, Math.ceil((height - boardY) / tilePx));
        const colLabelY = yT < 20 ? 15 : yT - 8;
        const rowLabelX = xL < 26 ? 20 : xL - 9;

        ctx.textAlign = 'center';
        ctx.textBaseline = 'bottom';
        for (let c = firstCol; c <= lastCol; c += 1) {
          const isColHovered = hover.insideCanvas && hover.tile?.gx === c;
          if (!isColHovered && c % labelStep !== 0) continue;
          const cx = boardX + (c + 0.5) * tilePx;
          if (cx < 24 || cx > width - 12) continue;
          ctx.fillStyle = isColHovered ? palette.gold : palette.axisText;
          ctx.fillText(String(c).padStart(2, '0'), cx, colLabelY);
          if (isColHovered && yT >= 20) {
            ctx.fillStyle = palette.gold;
            ctx.fillRect(Math.round(cx) - 1, yT - 4, 2, 4);
          }
        }

        ctx.textAlign = 'right';
        ctx.textBaseline = 'middle';
        for (let r = firstRow; r <= lastRow; r += 1) {
          const isRowHovered = hover.insideCanvas && hover.tile?.gy === r;
          if (!isRowHovered && r % labelStep !== 0) continue;
          const ry = boardY + (r + 0.5) * tilePx;
          if (ry < 20 || ry > height - 12) continue;
          ctx.fillStyle = isRowHovered ? palette.gold : palette.axisText;
          ctx.fillText(String(r).padStart(2, '0'), rowLabelX, ry + 0.5);
          if (isRowHovered && xL >= 26) {
            ctx.fillStyle = palette.gold;
            ctx.fillRect(xL - 4, Math.round(ry) - 1, 4, 2);
          }
        }
      }

      const movingId = drag.active && drag.moved && drag.mode === 'move' ? drag.movingId : null;
      const destination =
        movingId &&
        hover.tile &&
        canMoveBuilding(cur.nodes, { gridCols: cols, gridRows: rows }, movingId, hover.tile.gx, hover.tile.gy)
          ? hover.tile
          : null;
      const displayNodes = destination
        ? cur.nodes.map((node) =>
            node.id === movingId ? { ...node, gridX: destination.gx, gridY: destination.gy } : node,
          )
        : cur.nodes;

      const nodeMap = new Map<string, CityNode>();
      const occupiedTiles = new Set<string>();
      for (let i = 0; i < displayNodes.length; i += 1) {
        const n = displayNodes[i];
        nodeMap.set(n.id, n);
        occupiedTiles.add(`${n.gridX},${n.gridY}`);
      }

      // =======================================================================
      // LAYER 2: GHOST SOLUTION BLUEPRINT (DASHED GOLD OVERLAY)
      // =======================================================================
      if (cur.showGhostBlueprint && cur.mission.referenceBlueprint) {
        const bpNodes = cur.mission.referenceBlueprint.nodes;
        const bpEdges = cur.mission.referenceBlueprint.edges;
        const bpMap = new Map<string, BlueprintNodeSpec>();
        const bpOccupied = new Set<string>();
        for (let i = 0; i < bpNodes.length; i += 1) {
          bpMap.set(bpNodes[i].id, bpNodes[i]);
          bpOccupied.add(`${bpNodes[i].gridX},${bpNodes[i].gridY}`);
        }

        ctx.save();
        ctx.setLineDash([5 * cam.zoom, 4 * cam.zoom]);
        ctx.lineWidth = Math.max(1.2, 1.6 * cam.zoom);
        ctx.strokeStyle = hexWithAlpha(palette.ghostWire, palette.isLight ? 0.5 : 0.45);

        for (let i = 0; i < bpEdges.length; i += 1) {
          const be = bpEdges[i];
          const f = bpMap.get(be.from);
          const t = bpMap.get(be.to);
          if (!f || !t) continue;
          const bpPoly = buildOrthogonalBeltRoute(
            f.gridX,
            f.gridY,
            t.gridX,
            t.gridY,
            cam,
            bpOccupied,
            rows,
            cols,
            0,
            1,
            0,
          );
          strokePolylinePath(ctx, bpPoly.points);
          ctx.stroke();

          const midS = samplePolyline(bpPoly, 0.55);
          ctx.save();
          ctx.setLineDash([]);
          drawSolidArrowhead(
            ctx,
            midS.x,
            midS.y,
            midS.angle,
            Math.max(4.5, 5.5 * cam.zoom),
            hexWithAlpha(palette.ghostWire, 0.65),
            palette.floor,
          );
          ctx.restore();
        }

        for (let i = 0; i < bpNodes.length; i += 1) {
          const bn = bpNodes[i];
          const existing = cur.nodes.find((n) => n.gridX === bn.gridX && n.gridY === bn.gridY);
          const matched = existing?.kind === bn.kind;
          const pt = gridToScreen(bn.gridX, bn.gridY, 0, cam.originX, cam.originY, cam.zoom);
          const bw = NODE_W * cam.zoom;
          const bh = NODE_H * cam.zoom;
          const bx = pt.x - bw * 0.5;
          const by = pt.y - bh * 0.5;
          const wireHex = matched ? palette.success : palette.ghostWire;

          ctx.setLineDash([5 * cam.zoom, 3.5 * cam.zoom]);
          drawRoundedRectPath(ctx, bx, by, bw, bh, 10 * cam.zoom);
          ctx.fillStyle = hexWithAlpha(wireHex, matched ? 0.08 : 0.06);
          ctx.fill();
          ctx.strokeStyle = hexWithAlpha(wireHex, matched ? 0.65 : 0.62);
          ctx.lineWidth = Math.max(1.1, 1.5 * cam.zoom);
          ctx.stroke();

          if (!existing) {
            ctx.save();
            ctx.setLineDash([]);
            ctx.globalAlpha *= 0.64;
            renderTileFace(
              ctx,
              bn.kind,
              pt.x,
              pt.y,
              cam.zoom,
              wallTime,
              palette,
              cur.nodeCatalog[bn.kind],
            );
            ctx.restore();
          }
        }
        ctx.restore();
      }

      // =======================================================================
      // LAYER 3: HOVERED TILE GROUND INDICATOR (SELECT / PLACE / DOCK-DRAG)
      // =======================================================================
      const curDockDrag = cur.dockDrag;
      const dockDropTile = curDockDrag
        ? resolveDropAtClient(curDockDrag.clientX, curDockDrag.clientY)
        : null;
      const activePreviewTile = dockDropTile ?? (hover.insideCanvas ? hover.tile : null);
      const activePlaceKind: NodeKind | null = curDockDrag
        ? dockDropTile
          ? curDockDrag.kind
          : null
        : cur.tool.mode === 'place' && hover.insideCanvas && hover.tile
          ? cur.tool.kind
          : null;

      if (activePreviewTile) {
        const occupant = cur.nodes.find(
          (n) => n.gridX === activePreviewTile.gx && n.gridY === activePreviewTile.gy,
        );
        const tCenter = gridToScreen(
          activePreviewTile.gx,
          activePreviewTile.gy,
          0,
          cam.originX,
          cam.originY,
          cam.zoom,
        );
        const tHalf = tilePx * 0.46;

        if (activePlaceKind !== null || movingId) {
          const valid = !occupant || occupant.id === movingId;
          ctx.save();
          drawRoundedRectPath(ctx, tCenter.x - tHalf, tCenter.y - tHalf, tHalf * 2, tHalf * 2, 8 * cam.zoom);
          ctx.fillStyle = valid ? palette.placeValidFill : palette.placeInvalidFill;
          ctx.fill();
          ctx.setLineDash([5 * cam.zoom, 3.5 * cam.zoom]);
          ctx.strokeStyle = valid ? palette.gold : palette.danger;
          ctx.lineWidth = Math.max(1.4, 1.8 * cam.zoom);
          ctx.stroke();
          ctx.restore();
        } else if (cur.tool.mode === 'select' && !occupant) {
          ctx.fillStyle = palette.selectTileHoverFill;
          ctx.fillRect(tCenter.x - tHalf, tCenter.y - tHalf, tHalf * 2, tHalf * 2);
          ctx.strokeStyle = palette.boardBorder;
          ctx.lineWidth = 1;
          ctx.strokeRect(tCenter.x - tHalf, tCenter.y - tHalf, tHalf * 2, tHalf * 2);
        }
      }

      // =======================================================================
      // LAYER 4: ORTHOGONAL TRAFFIC ROUTES (INDEPENDENT ROAD VS ARRIVAL COLOR)
      // =======================================================================
      const outgoingByNode = new Map<string, CityEdge[]>();
      const edgeKeySet = new Set<string>();
      for (let i = 0; i < cur.edges.length; i += 1) {
        const e = cur.edges[i];
        edgeKeySet.add(`${e.from}->${e.to}`);
        const list = outgoingByNode.get(e.from);
        if (list) list.push(e);
        else outgoingByNode.set(e.from, [e]);
      }

      outgoingByNode.forEach((list) => {
        list.sort((a, b) => {
          const na = nodeMap.get(a.to);
          const nb = nodeMap.get(b.to);
          const ay = na ? na.gridY : 0;
          const by = nb ? nb.gridY : 0;
          if (ay !== by) return ay - by;
          const ax = na ? na.gridX : 0;
          const bx = nb ? nb.gridX : 0;
          return ax - bx;
        });
      });

      const beltRoutes = new Map<string, BeltPolyline>();
      const nextEdgeHits: EdgeHitSegment[] = [];
      const brokenRoutes = new Set<string>();

      for (let i = 0; i < cur.edges.length; i += 1) {
        const edge = cur.edges[i];
        const fromNode = nodeMap.get(edge.from);
        const toNode = nodeMap.get(edge.to);
        if (!fromNode || !toNode) continue;

        const siblings = outgoingByNode.get(edge.from) ?? [edge];
        const laneSlot = siblings.indexOf(edge);
        const hasReverse = edgeKeySet.has(`${edge.to}->${edge.from}`);
        const reverseBias = hasReverse ? (edge.from < edge.to ? -1 : 1) : 0;

        const poly = buildOrthogonalBeltRoute(
          fromNode.gridX,
          fromNode.gridY,
          toNode.gridX,
          toNode.gridY,
          cam,
          occupiedTiles,
          rows,
          cols,
          laneSlot >= 0 ? laneSlot : 0,
          siblings.length,
          reverseBias,
        );
        beltRoutes.set(edge.id, poly);

        for (let s = 0; s < poly.points.length - 1; s += 1) {
          nextEdgeHits.push({
            edgeId: edge.id,
            ax: poly.points[s].x,
            ay: poly.points[s].y,
            bx: poly.points[s + 1].x,
            by: poly.points[s + 1].y,
          });
        }

        const traffic = routeTraffic(edge, fromNode, toNode);
        if (traffic.road === 'broken') brokenRoutes.add(edge.id);
        const isHoveredDelete = cur.tool.mode === 'delete' && hover.edgeId === edge.id;
        const isConnectedToSelected =
          cur.selectedNodeId !== null &&
          (edge.from === cur.selectedNodeId || edge.to === cur.selectedNodeId);

        renderTrafficRoad(ctx, poly, traffic, isHoveredDelete, isConnectedToSelected, cam.zoom, palette);
      }
      edgeHitsRef.current = nextEdgeHits;

      // =======================================================================
      // CONNECT / QUICK-WIRE RUBBER-BAND PREVIEW
      // =======================================================================
      const liveWireFromId =
        drag.active && drag.mode === 'wire'
          ? drag.wireFromId
          : cur.tool.mode === 'connect' || cur.tool.mode === 'select'
            ? localConnectFromRef.current
            : null;

      if (liveWireFromId) {
        const srcNode = nodeMap.get(liveWireFromId);
        if (srcNode) {
          const isTouchArmedIdle =
            lastPointerTypeRef.current === 'touch' &&
            !drag.active &&
            activePointersRef.current.size === 0;

          if (isTouchArmedIdle) {
            const srcCenter = gridToScreen(
              srcNode.gridX,
              srcNode.gridY,
              0,
              cam.originX,
              cam.originY,
              cam.zoom,
            );
            const pulse = 0.5 + 0.5 * Math.sin(wallTime * 5.2);
            const outerPad = (9 + pulse * 4) * cam.zoom;
            const innerPad = 5 * cam.zoom;

            ctx.save();
            drawRoundedRectPath(
              ctx,
              srcCenter.x - NODE_HALF_W * cam.zoom - outerPad,
              srcCenter.y - NODE_HALF_H * cam.zoom - outerPad,
              NODE_W * cam.zoom + outerPad * 2,
              NODE_H * cam.zoom + outerPad * 2,
              10 * cam.zoom,
            );
            ctx.strokeStyle = hexWithAlpha(palette.gold, 0.3 + pulse * 0.3);
            ctx.lineWidth = Math.max(2, 3 * cam.zoom);
            ctx.stroke();

            drawTileCornerBrackets(
              ctx,
              srcCenter.x,
              srcCenter.y,
              NODE_HALF_W * cam.zoom + innerPad,
              NODE_HALF_H * cam.zoom + innerPad,
              10 * cam.zoom,
              palette.gold,
              Math.max(1.6, 2 * cam.zoom),
            );

            ctx.setLineDash([5 * cam.zoom, 4 * cam.zoom]);
            ctx.lineDashOffset = -wallTime * 18 * cam.zoom;
            ctx.strokeStyle = hexWithAlpha(palette.gold, 0.5 + pulse * 0.2);
            ctx.lineWidth = Math.max(1.25, 1.55 * cam.zoom);
            const targetPad = 6 * cam.zoom;
            for (let ni = 0; ni < cur.nodes.length; ni += 1) {
              const candidate = cur.nodes[ni];
              const cat = cur.nodeCatalog[candidate.kind];
              if (
                candidate.id === srcNode.id ||
                edgeKeySet.has(`${srcNode.id}->${candidate.id}`) ||
                cat?.isSource
              ) {
                continue;
              }
              const tc = gridToScreen(
                candidate.gridX,
                candidate.gridY,
                0,
                cam.originX,
                cam.originY,
                cam.zoom,
              );
              drawRoundedRectPath(
                ctx,
                tc.x - NODE_HALF_W * cam.zoom - targetPad,
                tc.y - NODE_HALF_H * cam.zoom - targetPad,
                NODE_W * cam.zoom + targetPad * 2,
                NODE_H * cam.zoom + targetPad * 2,
                10 * cam.zoom,
              );
              ctx.stroke();
            }
            ctx.restore();
          } else {
            const hoveredTarget =
              hover.nodeId && hover.nodeId !== liveWireFromId
                ? nodeMap.get(hover.nodeId)
                : undefined;
            const wireColor = hoveredTarget ? palette.success : palette.gold;

            let previewPoly: BeltPolyline;
            if (hoveredTarget) {
              previewPoly = buildOrthogonalBeltRoute(
                srcNode.gridX,
                srcNode.gridY,
                hoveredTarget.gridX,
                hoveredTarget.gridY,
                cam,
                occupiedTiles,
                rows,
                cols,
                0,
                1,
                0,
              );
            } else {
              const srcCenter = gridToScreen(
                srcNode.gridX,
                srcNode.gridY,
                0,
                cam.originX,
                cam.originY,
                cam.zoom,
              );
              const dstX = hover.mouseX;
              const dstY = hover.mouseY;
              const midX = (srcCenter.x + dstX) * 0.5;
              const pts =
                Math.abs(dstY - srcCenter.y) < 12 * cam.zoom
                  ? [srcCenter, { x: dstX, y: dstY }]
                  : bevelPolylineCorners(
                      [srcCenter, { x: midX, y: srcCenter.y }, { x: midX, y: dstY }, { x: dstX, y: dstY }],
                      8 * cam.zoom,
                    );
              previewPoly = createPolyline(pts);
            }

            ctx.save();
            ctx.lineJoin = 'round';
            ctx.lineCap = 'round';
            ctx.setLineDash([8 * cam.zoom, 5 * cam.zoom]);
            ctx.lineDashOffset = -wallTime * 34 * cam.zoom;
            strokePolylinePath(ctx, previewPoly.points);
            ctx.strokeStyle = wireColor;
            ctx.globalAlpha = 0.2;
            ctx.lineWidth = Math.max(6.5, 9 * cam.zoom);
            ctx.stroke();

            ctx.globalAlpha = 0.94;
            ctx.strokeStyle = wireColor;
            ctx.lineWidth = Math.max(2.2, 2.8 * cam.zoom);
            ctx.stroke();

            ctx.globalAlpha = 0.78;
            ctx.strokeStyle = palette.wirePreviewCore;
            ctx.lineWidth = Math.max(0.9, 1.1 * cam.zoom);
            ctx.stroke();
            ctx.restore();

            const endS = samplePolylineAtDist(previewPoly, previewPoly.totalLen);
            drawSolidArrowhead(
              ctx,
              endS.x,
              endS.y,
              endS.angle,
              Math.max(6.5, 8.5 * cam.zoom),
              wireColor,
              palette.outline,
            );

            if (hoveredTarget) {
              const tc = gridToScreen(
                hoveredTarget.gridX,
                hoveredTarget.gridY,
                0,
                cam.originX,
                cam.originY,
                cam.zoom,
              );
              drawTileCornerBrackets(
                ctx,
                tc.x,
                tc.y,
                (NODE_HALF_W + 6) * cam.zoom,
                (NODE_HALF_H + 6) * cam.zoom,
                11 * cam.zoom,
                palette.success,
                Math.max(1.8, 2.2 * cam.zoom),
              );
            }
          }
        }
      }

      // =======================================================================
      // LAYER 5: 60FPS VISUAL PACKETS ON ROUTES
      // =======================================================================
      const markerPositions = new Map<string, number[]>();
      const spacing = Math.max(18, 28 * cam.zoom);
      for (let i = 0; i < particleSystem.packets.length; i += 1) {
        const pkt = particleSystem.packets[i];
        if (brokenRoutes.has(pkt.edgeId)) continue;
        let poly = beltRoutes.get(pkt.edgeId);
        if (!poly) {
          const f = nodeMap.get(pkt.fromNodeId);
          const t = nodeMap.get(pkt.toNodeId);
          if (!f || !t) continue;
          const pA = gridToScreen(f.gridX, f.gridY, 0, cam.originX, cam.originY, cam.zoom);
          const pB = gridToScreen(t.gridX, t.gridY, 0, cam.originX, cam.originY, cam.zoom);
          poly = createPolyline([pA, pB]);
        }
        if (pkt.kind !== 'freight_truck') {
          const distance = pkt.progress * poly.totalLen;
          const positions = markerPositions.get(pkt.edgeId) ?? [];
          if (positions.some((position) => Math.abs(position - distance) < spacing)) continue;
          positions.push(distance);
          markerPositions.set(pkt.edgeId, positions);
        }
        renderPacketOnBelt(ctx, pkt, poly, cam.zoom, palette, cur.packetSpecs, wallTime);
      }

      // =======================================================================
      // LAYER 6: ARCHITECTURE NODE TILES
      // =======================================================================
      const nextNodeHits: NodeHitArea[] = [];
      const tileHasAlertPointer = new Set<string>();
      const overlayQueue: Array<{
        node: CityNode;
        cx: number;
        cy: number;
        isSelected: boolean;
        isHovered: boolean;
        pointerSpec: PointerArrowSpec | null;
        hitIndex: number;
      }> = [];

      for (let i = 0; i < displayNodes.length; i += 1) {
        const node = displayNodes[i];
        const pos = gridToScreen(node.gridX, node.gridY, 0, cam.originX, cam.originY, cam.zoom);
        if (node.id === movingId) {
          pos.x = hover.mouseX;
          pos.y = hover.mouseY;
        }
        const catalog = cur.nodeCatalog[node.kind];
        const isSelected = cur.selectedNodeId === node.id;
        const isHovered = hover.nodeId === node.id;
        const isConnectSource = liveWireFromId === node.id;
        const isDeleteHover = cur.tool.mode === 'delete' && isHovered;
        const isDown = node.status === 'down' || node.status === 'degraded';

        const pointerSpec = getPointerArrowSpec(
          node,
          catalog,
          cur.bottleneckNodeId,
          cur.totalTrucksJammed,
        );
        if (pointerSpec && (pointerSpec.level === 'danger' || pointerSpec.level === 'warning')) {
          tileHasAlertPointer.add(`${node.gridX},${node.gridY}`);
        }

        const bracketHalfW = (NODE_HALF_W + 5) * cam.zoom;
        const bracketHalfH = (NODE_HALF_H + 5) * cam.zoom;
        const bracketArm = 9 * cam.zoom;
        if (pointerSpec && pointerSpec.level === 'danger') {
          drawTileCornerBrackets(
            ctx,
            pos.x,
            pos.y,
            bracketHalfW,
            bracketHalfH,
            bracketArm,
            palette.danger,
            Math.max(1.5, 1.8 * cam.zoom),
          );
        } else if (isSelected) {
          drawTileCornerBrackets(
            ctx,
            pos.x,
            pos.y,
            bracketHalfW,
            bracketHalfH,
            bracketArm,
            palette.gold,
            Math.max(1.4, 1.8 * cam.zoom),
          );
        }

        const outline =
          node.id === movingId
            ? destination || (hover.tile?.gx === node.gridX && hover.tile.gy === node.gridY)
              ? palette.gold
              : palette.danger
            : isDeleteHover
              ? node.locked
                ? palette.warning
                : palette.danger
              : isConnectSource
                ? palette.info
                : isSelected
                  ? palette.gold
                  : isHovered
                    ? resolveNodeAccentColor(
                        catalog?.accentToken,
                        catalog?.category ?? 'compute',
                        palette.mode,
                      )
                    : undefined;

        renderMachineTile(ctx, node.kind, pos.x, pos.y, cam.zoom, wallTime, palette, catalog, outline, node);

        const hitHalfW = Math.max(22, (NODE_HALF_W + 4) * cam.zoom);
        const hitHalfH = Math.max(19, (NODE_HALF_H + 4) * cam.zoom);
        const hitBox: RectBox = {
          x: pos.x - hitHalfW,
          y: pos.y - hitHalfH,
          w: hitHalfW * 2,
          h: hitHalfH * 2,
        };

        let wireHandle: { x: number; y: number; r: number } | undefined;
        if (isSelected && cur.tool.mode === 'select' && !isDown && node.kind !== 'monitor') {
          wireHandle = {
            x: pos.x + (NODE_HALF_W + 8) * cam.zoom,
            y: pos.y,
            r: Math.max(7.5, 9 * Math.min(1.18, cam.zoom)),
          };
        }

        const hitIndex = nextNodeHits.length;
        nextNodeHits.push({
          nodeId: node.id,
          cx: pos.x,
          cy: pos.y,
          box: hitBox,
          wireHandle,
        });

        overlayQueue.push({
          node,
          cx: pos.x,
          cy: pos.y,
          isSelected,
          isHovered,
          pointerSpec,
          hitIndex,
        });
      }

      // =======================================================================
      // LAYER 7: PLACE & DOCK-DRAG GHOST PREVIEW TILE
      // =======================================================================
      if (activePlaceKind !== null && activePreviewTile) {
        const occupied = occupiedTiles.has(`${activePreviewTile.gx},${activePreviewTile.gy}`);
        const pt = gridToScreen(
          activePreviewTile.gx,
          activePreviewTile.gy,
          0,
          cam.originX,
          cam.originY,
          cam.zoom,
        );
        const pw = NODE_W * cam.zoom;
        const ph = NODE_H * cam.zoom;
        ctx.save();
        if (!occupied) {
          ctx.globalAlpha = 0.9;
          renderMachineTile(
            ctx,
            activePlaceKind,
            pt.x,
            pt.y,
            cam.zoom,
            wallTime,
            palette,
            cur.nodeCatalog[activePlaceKind],
            palette.gold,
          );
        } else {
          const xArm = Math.min(pw, ph) * 0.24;
          ctx.strokeStyle = palette.danger;
          ctx.lineWidth = Math.max(2.2, 2.8 * cam.zoom);
          ctx.lineCap = 'round';
          ctx.beginPath();
          ctx.moveTo(pt.x - xArm, pt.y - xArm);
          ctx.lineTo(pt.x + xArm, pt.y + xArm);
          ctx.moveTo(pt.x + xArm, pt.y - xArm);
          ctx.lineTo(pt.x - xArm, pt.y + xArm);
          ctx.stroke();
        }
        ctx.restore();
      }

      // =======================================================================
      // LAYER 8: DNS LOOKUP (`⇄ IP`) & CLIENT HANDOFF (`CLIENT → IP`) BADGES
      // =======================================================================
      const dnsSignals = computeDnsHandoffSignals(
        displayNodes,
        cur.edges,
        beltRoutes,
        cam,
        NODE_HALF_W,
        NODE_HALF_H,
      );
      const hoveredDeleteEdgeId = cur.tool.mode === 'delete' ? hover.edgeId : null;
      clientBadgeHitsRef.current = renderDnsHandoffBadges(
        ctx,
        dnsSignals.lookupBadges,
        dnsSignals.clientBadges,
        cam.zoom,
        palette,
        hoveredDeleteEdgeId,
        hover.clientBadgeDnsId,
        cur.selectedNodeId,
      );

      // =======================================================================
      // LAYER 9: EXPANDING RING BURSTS & CALLOUT TAGS
      // =======================================================================
      renderVisualBursts(
        ctx,
        particleSystem.bursts,
        cam,
        palette,
        tileHasAlertPointer,
        width,
        height,
      );

      // =======================================================================
      // OVERLAY PASS A: QUICK-WIRE '+' HANDLE
      // =======================================================================
      for (let i = 0; i < overlayQueue.length; i += 1) {
        const ov = overlayQueue[i];
        const hitInfo = nextNodeHits[ov.hitIndex];
        if (hitInfo?.wireHandle) {
          const { x: hx, y: hy, r: hr } = hitInfo.wireHandle;
          const handleHover = hover.wireHandleNodeId === ov.node.id;
          ctx.beginPath();
          ctx.arc(hx, hy, hr, 0, Math.PI * 2);
          ctx.fillStyle = handleHover ? palette.gold : palette.plaqueBg;
          ctx.fill();
          ctx.strokeStyle = palette.gold;
          ctx.lineWidth = 1.6;
          ctx.stroke();

          const plus = hr * 0.44;
          ctx.beginPath();
          ctx.moveTo(hx - plus, hy);
          ctx.lineTo(hx + plus, hy);
          ctx.moveTo(hx, hy - plus);
          ctx.lineTo(hx, hy + plus);
          ctx.strokeStyle = handleHover ? palette.goldOnSolid : palette.gold;
          ctx.lineWidth = 1.6;
          ctx.lineCap = 'round';
          ctx.stroke();
        }
      }

      // =======================================================================
      // OVERLAY PASS B: FLOATING STATUS / REPAIR POINTER ARROWS
      // =======================================================================
      const pointerPriority: Record<'success' | 'warning' | 'danger', number> = {
        success: 0,
        warning: 1,
        danger: 2,
      };
      const sortedPointers = overlayQueue
        .filter((ov) => ov.pointerSpec !== null)
        .sort((a, b) => pointerPriority[a.pointerSpec!.level] - pointerPriority[b.pointerSpec!.level]);

      for (let i = 0; i < sortedPointers.length; i += 1) {
        const ov = sortedPointers[i];
        if (!ov.pointerSpec) continue;
        const chassisTopY = ov.cy - NODE_HALF_H * cam.zoom;
        const isRepairHovered = hover.repairPillNodeId === ov.node.id;
        const repairBox = renderPointerArrowBadge(
          ctx,
          ov.pointerSpec,
          ov.cx,
          chassisTopY,
          cam.zoom,
          wallTime,
          isRepairHovered,
          occupiedTiles.has(`${ov.node.gridX},${ov.node.gridY - 1}`),
          palette,
        );
        if (repairBox) {
          nextNodeHits[ov.hitIndex].repairPill = repairBox;
        }
      }

      // =======================================================================
      // OVERLAY PASS C: HOVERED / SELECTED EDITORIAL TOOLTIP PLAQUES
      // =======================================================================
      const activePlaques = overlayQueue
        .filter((ov) => ov.isSelected || ov.isHovered)
        .sort((a, b) => (a.isHovered ? 1 : 0) - (b.isHovered ? 1 : 0));

      for (let i = 0; i < activePlaques.length; i += 1) {
        const { node, cx, cy, isSelected, isHovered } = activePlaques[i];
        const catalog = cur.nodeCatalog[node.kind];
        const stackService = cur.stackProfile.services?.[node.kind];
        const isDown = node.status === 'down' || node.status === 'degraded';
        const chassisHalfH = NODE_HALF_H * cam.zoom;
        const plaqueY = cy + chassisHalfH + Math.max(17, 16 * cam.zoom);
        const loadPct = Math.round(node.loadRatio * 100);

        const role = catalog?.name ?? node.kind;
        const displayTitle =
          stackService?.serviceName && !catalog?.isSource
            ? `${role} · ${stackService.serviceName}`
            : (node.label ?? role);
        const statusSuffix =
          node.status === 'down'
            ? 'DOWN · Click to Repair'
            : node.status === 'degraded'
              ? 'STRUGGLING'
              : node.status === 'repairing'
                ? `Repairing ${Math.round(node.repairProgress * 100)}%`
                : `${loadPct}%`;
        const tierSuffix = node.tier > 1 ? ` · Lv ${node.tier}` : '';
        const dnsHint = node.kind === 'dns' ? ' · Returns IP to Client' : '';
        const fullText = `${displayTitle}${tierSuffix}${dnsHint} · ${statusSuffix}`;

        ctx.font = `600 11.5px ${CANVAS_FONTS.ui}`;
        const tw = ctx.measureText(fullText).width;
        const maxPlaqueW = Math.max(80, width - 16);
        const pw = Math.min(tw + 20, maxPlaqueW);
        const ph = 26;
        const clampedPlaque = clampPlaquePos(
          cx - pw * 0.5,
          plaqueY - ph * 0.5,
          pw,
          ph,
          width,
          height,
        );
        const px = clampedPlaque.x;
        const py = clampedPlaque.y;

        drawRoundedRectPath(ctx, px, py + 2.5, pw, ph, 6);
        ctx.fillStyle = palette.plaqueShadow;
        ctx.fill();

        drawRoundedRectPath(ctx, px, py, pw, ph, 6);
        ctx.fillStyle = palette.plaqueBg;
        ctx.fill();
        ctx.strokeStyle = isDown
          ? palette.danger
          : isSelected
            ? palette.gold
            : palette.plaqueBorder;
        ctx.lineWidth = 1.15;
        ctx.stroke();

        const stripColor = isDown
          ? palette.danger
          : resolveNodeAccentColor(catalog?.accentToken, catalog?.category ?? 'compute', palette.mode);
        ctx.fillStyle = stripColor;
        ctx.fillRect(px + 5, py + 4.5, 2.5, ph - 9);

        ctx.fillStyle = palette.plaqueInk;
        ctx.textAlign = 'left';
        ctx.textBaseline = 'middle';
        ctx.fillText(fullText, px + 11.5, py + ph * 0.5 + 0.5, Math.max(20, pw - 16));

        if (cur.tool.mode === 'delete' && isHovered && node.locked) {
          ctx.font = `700 8.5px ${CANVAS_FONTS.mono}`;
          ctx.fillStyle = palette.warning;
          ctx.textAlign = 'center';
          ctx.fillText(
            'LOCKED SOURCE',
            px + pw * 0.5,
            Math.min(height - 74, py + ph + 10),
          );
        }
      }

      // Hover tooltip for post-DNS CLIENT badge
      if (hover.clientBadgeDnsId && !hover.nodeId) {
        const hit = clientBadgeHitsRef.current.find(
          (item) => item.dnsNodeId === hover.clientBadgeDnsId,
        );
        if (hit) {
          const tipText =
            hit.badge.targetCount > 1
              ? 'Client (Browser / App) · Uses IP from DNS to connect to each lane'
              : 'Client (Browser / App) · Connects directly using the IP returned by DNS';
          ctx.font = `600 11.5px ${CANVAS_FONTS.ui}`;
          const tw = ctx.measureText(tipText).width;
          const maxPlaqueW = Math.max(120, width - 16);
          const pw = Math.min(tw + 22, maxPlaqueW);
          const ph = 26;
          const clampedTip = clampPlaquePos(
            hit.badge.x - pw * 0.5,
            hit.badge.y + hit.badge.height * 0.5 + 8,
            pw,
            ph,
            width,
            height,
          );
          drawRoundedRectPath(ctx, clampedTip.x, clampedTip.y + 2, pw, ph, 6);
          ctx.fillStyle = palette.plaqueShadow;
          ctx.fill();

          drawRoundedRectPath(ctx, clampedTip.x, clampedTip.y, pw, ph, 6);
          ctx.fillStyle = palette.plaqueBg;
          ctx.fill();
          ctx.strokeStyle = hit.badge.isDown ? palette.danger : palette.info;
          ctx.lineWidth = 1.15;
          ctx.stroke();

          ctx.fillStyle = hit.badge.isDown ? palette.danger : palette.info;
          ctx.fillRect(clampedTip.x + 5, clampedTip.y + 4.5, 2.5, ph - 9);

          ctx.fillStyle = palette.plaqueInk;
          ctx.textAlign = 'left';
          ctx.textBaseline = 'middle';
          ctx.fillText(
            tipText,
            clampedTip.x + 12,
            clampedTip.y + ph * 0.5 + 0.5,
            Math.max(20, pw - 18),
          );
        }
      }

      nodeHitsRef.current = nextNodeHits;
    };

    rafId = window.requestAnimationFrame(renderFrame);
    return () => window.cancelAnimationFrame(rafId);
  }, []);

  const handleZoomIn = useCallback(() => {
    const { width, height } = sizeRef.current;
    applyZoomAround(1.2, width * 0.5, height * 0.5);
  }, [applyZoomAround]);

  const handleZoomOut = useCallback(() => {
    const { width, height } = sizeRef.current;
    applyZoomAround(1 / 1.2, width * 0.5, height * 0.5);
  }, [applyZoomAround]);

  const handleResetView = useCallback(() => {
    fitCameraToMission(false);
  }, [fitCameraToMission]);

  const handleCancelActiveTool = useCallback(() => {
    if (dragRef.current.active && dragRef.current.mode === 'wire') {
      dragRef.current.active = false;
      dragRef.current.moved = false;
      dragRef.current.wireFromId = null;
      dragRef.current.wireOrigin = null;
      dragRef.current.pointerId = -1;
    }
    localConnectFromRef.current = null;
    setConnectPromptFromId(null);
    propsRef.current.onChangeTool({ mode: 'select' });
  }, []);

  // Compute safe lower bounds for grid resize so existing nodes are never clipped
  let maxNodeCol = 0;
  let maxNodeRow = 0;
  for (let i = 0; i < nodes.length; i += 1) {
    if (nodes[i].gridX > maxNodeCol) maxNodeCol = nodes[i].gridX;
    if (nodes[i].gridY > maxNodeRow) maxNodeRow = nodes[i].gridY;
  }
  const effectiveMinCols = Math.max(MIN_GRID_COLS, minGridSize?.cols ?? MIN_GRID_COLS, maxNodeCol + 1);
  const effectiveMinRows = Math.max(MIN_GRID_ROWS, minGridSize?.rows ?? MIN_GRID_ROWS, maxNodeRow + 1);

  const activeConnectName = (() => {
    if (!connectPromptFromId) return null;
    const src = nodes.find((n) => n.id === connectPromptFromId);
    if (!src) return null;
    return src.label ?? stackProfile.services?.[src.kind]?.serviceName ?? nodeCatalog[src.kind]?.name ?? src.kind;
  })();

  const placeName =
    tool.mode === 'place'
      ? (stackProfile.services?.[tool.kind]?.serviceName ?? nodeCatalog[tool.kind]?.name ?? tool.kind)
      : null;
  const dockDragName = dockDrag
    ? (stackProfile.services?.[dockDrag.kind]?.serviceName ?? nodeCatalog[dockDrag.kind]?.name ?? dockDrag.kind)
    : null;

  const pillBaseStyle: React.CSSProperties = {
    display: 'inline-flex',
    alignItems: 'center',
    gap: '8px',
    padding: '5px 10px',
    background: 'var(--card)',
    color: 'var(--text)',
    border: '1px solid var(--border)',
    borderRadius: 'var(--radius-control-web)',
    boxShadow: 'var(--shadow-popover)',
    font: 'var(--mono-s)',
    fontSize: '11px',
    whiteSpace: 'nowrap',
  };

  const iconBtnStyle: React.CSSProperties = {
    display: 'inline-flex',
    alignItems: 'center',
    justifyContent: 'center',
    height: '30px',
    minWidth: '30px',
    padding: '0 6px',
    border: '1px solid transparent',
    borderRadius: 'var(--radius-badge)',
    background: 'transparent',
    color: 'var(--text)',
    font: 'var(--label-xs)',
    letterSpacing: 'var(--tracking-xs)',
    textTransform: 'uppercase',
    cursor: 'pointer',
  };

  return (
    <div
      ref={containerRef}
      style={{
        position: 'relative',
        width: '100%',
        height: '100%',
        overflow: 'hidden',
        userSelect: 'none',
        background: 'var(--bg)',
      }}
    >
      <canvas
        ref={canvasRef}
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={handlePointerCancel}
        onPointerLeave={handlePointerLeave}
        onDoubleClick={handleDoubleClick}
        onContextMenu={(e) => e.preventDefault()}
        style={{
          display: 'block',
          width: '100%',
          height: '100%',
          touchAction: 'none',
          cursor: cursorStyle,
        }}
      />

      {menu && (
        <BoardMenu
          target={menu}
          nodes={nodes}
          edges={edges}
          nodeCatalog={nodeCatalog}
          onClose={() => setMenu(null)}
          onSelectNode={onSelectNode}
          onStartConnect={(fromId) => onChangeTool({ mode: 'connect', fromNodeId: fromId })}
          onUpgradeNode={onUpgradeNode}
          onRepairNode={onRepairNode}
          onDeleteNode={onDeleteNode}
          onDeleteEdge={onDeleteEdge}
        />
      )}

      {/* Top-Center Contextual Tool / Pause Pill */}
      <div
        style={{
          pointerEvents: 'none',
          position: 'absolute',
          top: '12px',
          left: '50%',
          transform: 'translateX(-50%)',
          zIndex: 20,
          display: 'flex',
          alignItems: 'center',
          gap: '8px',
          maxWidth: 'calc(100% - 260px)',
        }}
      >
        {!running && (
          <div style={{ ...pillBaseStyle, borderColor: 'var(--accent)' }}>
            <span style={{ color: 'var(--accent)', display: 'inline-flex' }}>
              <PauseIcon />
            </span>
            <span style={{ color: 'var(--accent)', fontWeight: 600, letterSpacing: '0.08em' }}>
              PAUSED · EDIT MODE
            </span>
          </div>
        )}

        {dockDrag && dockDragName && (
          <div style={{ ...pillBaseStyle, borderColor: 'var(--accent)' }}>
            <span style={{ color: 'var(--accent)', display: 'inline-flex' }}>
              <LayersIcon />
            </span>
            <span>
              Drop <strong style={{ color: 'var(--accent)' }}>{dockDragName}</strong> on an open tile · Esc cancels
            </span>
          </div>
        )}

        {!dockDrag && tool.mode === 'place' && placeName && (
          <div style={{ ...pillBaseStyle, borderColor: 'var(--accent)', paddingRight: '5px' }}>
            <span style={{ color: 'var(--accent)', display: 'inline-flex' }}>
              <LayersIcon />
            </span>
            <span>
              Place <strong style={{ color: 'var(--accent)' }}>{placeName}</strong> · Click open tile
            </span>
            <button
              type="button"
              onClick={handleCancelActiveTool}
              aria-label="Cancel placement"
              title="Cancel"
              style={{
                ...iconBtnStyle,
                pointerEvents: 'auto',
                height: '22px',
                minWidth: '22px',
                padding: 0,
                borderColor: 'var(--border)',
              }}
            >
              <CloseIcon />
            </button>
          </div>
        )}

        {(tool.mode === 'connect' || (tool.mode === 'select' && Boolean(activeConnectName))) && (
          <div style={{ ...pillBaseStyle, borderColor: 'var(--info)', paddingRight: '5px' }}>
            <span style={{ color: 'var(--info)', display: 'inline-flex' }}>
              <LinkIcon />
            </span>
            <span>
              {activeConnectName
                ? `${activeConnectName} → Click target component`
                : 'Wire · Click or drag between two components'}
            </span>
            <button
              type="button"
              onClick={handleCancelActiveTool}
              aria-label="Cancel wiring"
              title="Cancel"
              style={{
                ...iconBtnStyle,
                pointerEvents: 'auto',
                height: '22px',
                minWidth: '22px',
                padding: 0,
                borderColor: 'var(--border)',
              }}
            >
              <CloseIcon />
            </button>
          </div>
        )}

        {tool.mode === 'delete' && (
          <div style={{ ...pillBaseStyle, borderColor: 'var(--danger)', paddingRight: '5px' }}>
            <span style={{ color: 'var(--danger)', display: 'inline-flex' }}>
              <TrashSmallIcon />
            </span>
            <span>Delete · Click a component or wire</span>
            <button
              type="button"
              onClick={handleCancelActiveTool}
              aria-label="Cancel delete mode"
              title="Cancel"
              style={{
                ...iconBtnStyle,
                pointerEvents: 'auto',
                height: '22px',
                minWidth: '22px',
                padding: 0,
                borderColor: 'var(--border)',
              }}
            >
              <CloseIcon />
            </button>
          </div>
        )}
      </div>

      {/* Top-Right Floating Grid Size + Zoom + Fit Toolbar */}
      <div
        ref={gridControlRef}
        className="onora-floating"
        style={{
          pointerEvents: 'auto',
          position: 'absolute',
          top: '12px',
          right: '12px',
          zIndex: 25,
          display: 'flex',
          alignItems: 'center',
          gap: '2px',
          padding: '3px 4px',
        }}
      >
        <button
          type="button"
          onClick={() => setGridMenuOpen((open) => !open)}
          aria-label="Change grid size"
          aria-expanded={gridMenuOpen}
          title={`Grid size: ${safeCols} × ${safeRows}`}
          style={{
            ...iconBtnStyle,
            gap: '5px',
            padding: '0 8px',
            fontFamily: 'var(--font-mono)',
            fontSize: '10.5px',
            fontWeight: 600,
            background: gridMenuOpen ? 'var(--accent)' : 'transparent',
            color: gridMenuOpen ? 'var(--on-accent)' : 'var(--text)',
          }}
        >
          <GridIcon />
          <span>
            {safeCols}×{safeRows}
          </span>
        </button>

        <div
          style={{
            width: '1px',
            height: '18px',
            background: 'var(--border)',
            margin: '0 2px',
          }}
        />

        <button
          type="button"
          onClick={handleZoomOut}
          aria-label="Zoom out"
          title="Zoom out"
          style={iconBtnStyle}
        >
          <MinusIcon />
        </button>

        <span
          className="onora-mono"
          style={{
            minWidth: '40px',
            textAlign: 'center',
            fontSize: '11px',
            fontWeight: 500,
            color: 'var(--text)',
          }}
        >
          {zoomPercent}%
        </span>

        <button
          type="button"
          onClick={handleZoomIn}
          aria-label="Zoom in"
          title="Zoom in"
          style={iconBtnStyle}
        >
          <PlusIcon />
        </button>

        <div
          style={{
            width: '1px',
            height: '18px',
            background: 'var(--border)',
            margin: '0 2px',
          }}
        />

        <button
          type="button"
          onClick={handleResetView}
          aria-label="Fit diagram to screen"
          title="Fit diagram to screen"
          style={{ ...iconBtnStyle, gap: '5px', padding: '0 8px' }}
        >
          <FitIcon />
          <span>Fit</span>
        </button>

        {gridMenuOpen && (
          <div
            role="dialog"
            aria-label="Grid size settings"
            className="onora-floating"
            style={{
              position: 'absolute',
              top: 'calc(100% + 8px)',
              right: 0,
              zIndex: 35,
              width: '264px',
              maxWidth: 'calc(100vw - 24px)',
              padding: '12px',
            }}
          >
            <div
              style={{
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'space-between',
                marginBottom: '10px',
              }}
            >
              <div style={{ display: 'flex', alignItems: 'center', gap: '6px', color: 'var(--accent)' }}>
                <GridIcon />
                <span className="onora-kicker" style={{ color: 'var(--text)' }}>
                  Grid Size
                </span>
              </div>
              <button
                type="button"
                onClick={() => setGridMenuOpen(false)}
                aria-label="Close grid size menu"
                style={{ ...iconBtnStyle, height: '24px', minWidth: '24px', padding: 0 }}
              >
                <CloseIcon />
              </button>
            </div>

            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: '6px' }}>
              {GRID_SIZE_PRESETS.map((preset) => {
                const isActive = safeCols === preset.cols && safeRows === preset.rows;
                const disabled = preset.cols < effectiveMinCols || preset.rows < effectiveMinRows;
                return (
                  <button
                    key={preset.label}
                    type="button"
                    disabled={disabled}
                    onClick={() => {
                      onChangeGridSize(preset.cols, preset.rows);
                      setGridMenuOpen(false);
                    }}
                    style={{
                      display: 'flex',
                      flexDirection: 'column',
                      alignItems: 'flex-start',
                      gap: '2px',
                      padding: '8px 10px',
                      borderRadius: 'var(--radius-control-web)',
                      border: `1px solid ${isActive ? 'var(--accent)' : 'var(--border)'}`,
                      background: isActive ? 'var(--accent)' : 'var(--bg)',
                      color: isActive ? 'var(--on-accent)' : 'var(--text)',
                      textAlign: 'left',
                      cursor: disabled ? 'default' : 'pointer',
                    }}
                  >
                    <span
                      style={{
                        font: 'var(--label-xs)',
                        letterSpacing: 'var(--tracking-xs)',
                        textTransform: 'uppercase',
                      }}
                    >
                      {preset.label}
                    </span>
                    <span
                      className="onora-mono"
                      style={{
                        fontSize: '11px',
                        color: isActive ? 'var(--on-accent)' : 'var(--muted)',
                      }}
                    >
                      {preset.cols} × {preset.rows}
                    </span>
                  </button>
                );
              })}
            </div>

            <form
              style={{
                marginTop: '12px',
                paddingTop: '10px',
                borderTop: '1px solid var(--border)',
              }}
              onSubmit={(event) => {
                event.preventDefault();
                const parsedCols = Number.parseInt(draftCols, 10);
                const parsedRows = Number.parseInt(draftRows, 10);
                const nextCols = Number.isFinite(parsedCols)
                  ? Math.max(effectiveMinCols, Math.min(MAX_GRID_COLS, parsedCols))
                  : safeCols;
                const nextRows = Number.isFinite(parsedRows)
                  ? Math.max(effectiveMinRows, Math.min(MAX_GRID_ROWS, parsedRows))
                  : safeRows;
                onChangeGridSize(nextCols, nextRows);
                setGridMenuOpen(false);
              }}
            >
              <div className="onora-kicker" style={{ marginBottom: '6px', fontSize: '9px' }}>
                Custom (Cols × Rows)
              </div>
              <div style={{ display: 'flex', alignItems: 'center', gap: '6px' }}>
                <input
                  type="number"
                  min={effectiveMinCols}
                  max={MAX_GRID_COLS}
                  value={draftCols}
                  onChange={(e) => setDraftCols(e.target.value)}
                  aria-label="Grid columns"
                  className="onora-mono"
                  style={{
                    flex: 1,
                    width: '100%',
                    height: '32px',
                    padding: '0 8px',
                    borderRadius: 'var(--radius-control-web)',
                    border: '1px solid var(--border)',
                    background: 'var(--bg)',
                    color: 'var(--text)',
                  }}
                />
                <span style={{ color: 'var(--muted)', fontSize: '11px' }}>×</span>
                <input
                  type="number"
                  min={effectiveMinRows}
                  max={MAX_GRID_ROWS}
                  value={draftRows}
                  onChange={(e) => setDraftRows(e.target.value)}
                  aria-label="Grid rows"
                  className="onora-mono"
                  style={{
                    flex: 1,
                    width: '100%',
                    height: '32px',
                    padding: '0 8px',
                    borderRadius: 'var(--radius-control-web)',
                    border: '1px solid var(--border)',
                    background: 'var(--bg)',
                    color: 'var(--text)',
                  }}
                />
                <button
                  type="submit"
                  className="btn-primary"
                  style={{ height: '32px', padding: '0 10px', fontSize: '10px' }}
                >
                  Apply
                </button>
              </div>
              <p
                className="onora-mono"
                style={{ margin: '6px 0 0', fontSize: '10px', color: 'var(--muted)' }}
              >
                Range: {effectiveMinCols}–{MAX_GRID_COLS} cols · {effectiveMinRows}–{MAX_GRID_ROWS} rows
              </p>
            </form>
          </div>
        )}
      </div>
    </div>
  );
};

export default BoardCanvas;
