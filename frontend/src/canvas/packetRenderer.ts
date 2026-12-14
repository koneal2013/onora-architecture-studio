import type {
  CityEdge,
  CityNode,
  PacketKind,
  PacketSpecMeta,
  SimEvent,
  SimEventKind,
  VisualBurst,
  VisualPacket,
} from '../types/game';
import {
  NODE_HALF_H,
  NODE_HALF_W,
  TILE_SIZE,
  gridToScreen,
  type CameraTransform,
  type ScreenPoint,
} from './boardMath';
import {
  CANVAS_FONTS,
  hexWithAlpha,
  resolvePacketColor,
  type CanvasThemePalette,
} from './canvasTheme';
import { drawRoundedRectPath } from './nodeSprites';

export const MAX_VISUAL_PACKETS = 220;
const MAX_VISUAL_BURSTS = 48;
const MAX_SEEN_EVENT_IDS = 512;

export interface BeltPolyline {
  points: ScreenPoint[];
  cumLens: number[];
  totalLen: number;
}

export interface PolylineSample {
  x: number;
  y: number;
  ux: number;
  uy: number;
  angle: number;
  dist: number;
}

const PACKET_ORDER: readonly PacketKind[] = [
  'read',
  'write',
  'static',
  'freight_truck',
  'chunk',
  'realtime',
  'celebrity',
  'payment',
  'attack',
];

const DEFAULT_PACKET_SPEED: Readonly<Record<PacketKind, number>> = {
  read: 0.72,
  write: 0.64,
  static: 0.85,
  freight_truck: 0.38,
  chunk: 0.82,
  realtime: 0.92,
  celebrity: 0.78,
  payment: 0.58,
  attack: 0.95,
};

const BURST_PRIORITY: Readonly<Record<SimEventKind, number>> = {
  fault: 6,
  chaos_started: 6,
  drop: 5,
  repair: 4,
  split: 4,
  mission_complete: 4,
  block: 3,
  cache_hit: 2,
  complete: 1,
};

const ROUTINE_BURST_TAGS: ReadonlySet<string> = new Set(['HIT', 'STORED', 'FAN-OUT']);

export function getEdgePortPoint(
  center: ScreenPoint,
  axis: 'x' | 'y',
  dir: 1 | -1,
  offsetPx: number,
  zoom: number,
): ScreenPoint {
  if (axis === 'x') {
    return {
      x: center.x + dir * NODE_HALF_W * zoom,
      y: center.y + offsetPx,
    };
  }
  return {
    x: center.x + offsetPx,
    y: center.y + dir * NODE_HALF_H * zoom,
  };
}

export function createPolyline(rawPoints: ScreenPoint[]): BeltPolyline {
  const points: ScreenPoint[] = [];
  for (let i = 0; i < rawPoints.length; i += 1) {
    const pt = rawPoints[i];
    if (points.length === 0) {
      points.push(pt);
    } else {
      const prev = points[points.length - 1];
      if (Math.hypot(pt.x - prev.x, pt.y - prev.y) > 0.5) {
        points.push(pt);
      }
    }
  }
  if (points.length === 1) {
    points.push({ x: points[0].x + 1, y: points[0].y });
  }

  const cumLens: number[] = [0];
  let total = 0;
  for (let i = 1; i < points.length; i += 1) {
    total += Math.hypot(points[i].x - points[i - 1].x, points[i].y - points[i - 1].y);
    cumLens.push(total);
  }
  return {
    points,
    cumLens,
    totalLen: Math.max(1, total),
  };
}

export function bevelPolylineCorners(pts: ScreenPoint[], bevelPx: number): ScreenPoint[] {
  if (pts.length < 3 || bevelPx <= 0.5) {
    return pts;
  }
  const out: ScreenPoint[] = [pts[0]];
  for (let i = 1; i < pts.length - 1; i += 1) {
    const prev = pts[i - 1];
    const curr = pts[i];
    const next = pts[i + 1];

    const dx1 = curr.x - prev.x;
    const dy1 = curr.y - prev.y;
    const len1 = Math.hypot(dx1, dy1);

    const dx2 = next.x - curr.x;
    const dy2 = next.y - curr.y;
    const len2 = Math.hypot(dx2, dy2);

    if (len1 < 1 || len2 < 1) {
      out.push(curr);
      continue;
    }

    const radius = Math.min(bevelPx, len1 * 0.48, len2 * 0.48);
    const startX = curr.x - (dx1 / len1) * radius;
    const startY = curr.y - (dy1 / len1) * radius;
    const endX = curr.x + (dx2 / len2) * radius;
    const endY = curr.y + (dy2 / len2) * radius;
    for (let sample = 0; sample <= 6; sample += 1) {
      const fraction = sample / 6;
      const remaining = 1 - fraction;
      out.push({
        x: remaining ** 2 * startX + 2 * remaining * fraction * curr.x + fraction ** 2 * endX,
        y: remaining ** 2 * startY + 2 * remaining * fraction * curr.y + fraction ** 2 * endY,
      });
    }
  }
  out.push(pts[pts.length - 1]);
  return out;
}

export function samplePolylineAtDist(poly: BeltPolyline, dist: number): PolylineSample {
  const clamped = Math.max(0, Math.min(poly.totalLen, dist));
  const { points, cumLens } = poly;

  let segIdx = 0;
  for (let i = 1; i < cumLens.length; i += 1) {
    if (clamped <= cumLens[i] || i === cumLens.length - 1) {
      segIdx = i - 1;
      break;
    }
  }

  const p0 = points[segIdx];
  const p1 = points[Math.min(points.length - 1, segIdx + 1)];
  const segStart = cumLens[segIdx];
  const segLen = Math.max(0.001, cumLens[segIdx + 1] - segStart);
  const localT = Math.max(0, Math.min(1, (clamped - segStart) / segLen));

  const dx = p1.x - p0.x;
  const dy = p1.y - p0.y;
  const d = Math.max(0.001, Math.hypot(dx, dy));
  const ux = dx / d;
  const uy = dy / d;

  return {
    x: p0.x + dx * localT,
    y: p0.y + dy * localT,
    ux,
    uy,
    angle: Math.atan2(uy, ux),
    dist: clamped,
  };
}

export function samplePolyline(poly: BeltPolyline, t: number): PolylineSample {
  const clampedT = Math.max(0, Math.min(1, t));
  return samplePolylineAtDist(poly, clampedT * poly.totalLen);
}

export function strokePolylinePath(ctx: CanvasRenderingContext2D, points: ScreenPoint[]): void {
  if (points.length < 2) {
    return;
  }
  ctx.beginPath();
  ctx.moveTo(points[0].x, points[0].y);
  for (let i = 1; i < points.length; i += 1) {
    ctx.lineTo(points[i].x, points[i].y);
  }
}

/**
 * Builds a clean orthogonal bus path between two grid tiles, dodging obstacles
 * on collinear rows/columns and staggering parallel lanes.
 */
export function buildOrthogonalBeltRoute(
  fx: number,
  fy: number,
  tx: number,
  ty: number,
  cam: CameraTransform,
  occupiedTiles: ReadonlySet<string>,
  rows: number,
  cols: number,
  laneSlot: number,
  laneCount: number,
  reverseBias: number,
): BeltPolyline {
  const pA = gridToScreen(fx, fy, 0, cam.originX, cam.originY, cam.zoom);
  const pB = gridToScreen(tx, ty, 0, cam.originX, cam.originY, cam.zoom);
  const tilePx = TILE_SIZE * cam.zoom;
  const bevelPx = 24 * cam.zoom;

  const centeredSlot = laneCount > 1 ? laneSlot - (laneCount - 1) * 0.5 : 0;
  const portSpreadPx =
    reverseBias !== 0
      ? reverseBias * 7.5 * cam.zoom
      : Math.max(-10, Math.min(10, centeredSlot * 7)) * cam.zoom;

  // Case 1: Same horizontal row
  if (fy === ty) {
    const dirX: 1 | -1 = tx >= fx ? 1 : -1;
    const oppX: 1 | -1 = dirX === 1 ? -1 : 1;
    const minX = Math.min(fx, tx);
    const maxX = Math.max(fx, tx);
    let blocked = false;
    for (let x = minX + 1; x < maxX; x += 1) {
      if (occupiedTiles.has(`${x},${fy}`)) {
        blocked = true;
        break;
      }
    }

    const start = getEdgePortPoint(pA, 'x', dirX, portSpreadPx, cam.zoom);
    const end = getEdgePortPoint(pB, 'x', oppX, portSpreadPx, cam.zoom);

    if (!blocked) {
      return createPolyline([start, end]);
    }

    const detourDir = fy > 0 ? -1 : rows > 1 ? 1 : -1;
    const corridorY =
      pA.y + detourDir * (tilePx * 0.5 + (reverseBias !== 0 ? reverseBias * 5 * cam.zoom : 0));
    const exitX = pA.x + dirX * (tilePx * 0.48);
    const entryX = pB.x - dirX * (tilePx * 0.48);
    return createPolyline(
      bevelPolylineCorners(
        [
          start,
          { x: exitX, y: start.y },
          { x: exitX, y: corridorY },
          { x: entryX, y: corridorY },
          { x: entryX, y: end.y },
          end,
        ],
        bevelPx,
      ),
    );
  }

  // Case 2: Same vertical column
  if (fx === tx) {
    const dirY: 1 | -1 = ty >= fy ? 1 : -1;
    const oppY: 1 | -1 = dirY === 1 ? -1 : 1;
    const minY = Math.min(fy, ty);
    const maxY = Math.max(fy, ty);
    let blocked = false;
    for (let y = minY + 1; y < maxY; y += 1) {
      if (occupiedTiles.has(`${fx},${y}`)) {
        blocked = true;
        break;
      }
    }

    const start = getEdgePortPoint(pA, 'y', dirY, portSpreadPx, cam.zoom);
    const end = getEdgePortPoint(pB, 'y', oppY, portSpreadPx, cam.zoom);

    if (!blocked) {
      return createPolyline([start, end]);
    }

    const detourDir = fx < cols - 1 ? 1 : -1;
    const corridorX =
      pA.x + detourDir * (tilePx * 0.5 + (reverseBias !== 0 ? reverseBias * 5 * cam.zoom : 0));
    const exitY = pA.y + dirY * (tilePx * 0.48);
    const entryY = pB.y - dirY * (tilePx * 0.48);
    return createPolyline(
      bevelPolylineCorners(
        [
          start,
          { x: start.x, y: exitY },
          { x: corridorX, y: exitY },
          { x: corridorX, y: entryY },
          { x: end.x, y: entryY },
          end,
        ],
        bevelPx,
      ),
    );
  }

  // Case 3: Different X and Y — orthogonal 2-bend HVH bus
  const dirX: 1 | -1 = tx > fx ? 1 : -1;
  const oppX: 1 | -1 = dirX === 1 ? -1 : 1;
  const start = getEdgePortPoint(pA, 'x', dirX, portSpreadPx, cam.zoom);
  const end = getEdgePortPoint(pB, 'x', oppX, reverseBias * 7 * cam.zoom, cam.zoom);

  const laneSpreadTiles =
    reverseBias !== 0
      ? reverseBias * 0.12
      : Math.max(-0.22, Math.min(0.22, centeredSlot * 0.11));
  let midGx = (fx + tx) * 0.5 + laneSpreadTiles;

  const spanX = Math.abs(tx - fx);
  if (spanX >= 2) {
    const nearestCol = Math.round(midGx);
    const minY = Math.min(fy, ty);
    const maxY = Math.max(fy, ty);
    let colBlocked = false;
    if (nearestCol > Math.min(fx, tx) && nearestCol < Math.max(fx, tx)) {
      for (let y = minY; y <= maxY; y += 1) {
        if (occupiedTiles.has(`${nearestCol},${y}`)) {
          colBlocked = true;
          break;
        }
      }
    }
    if (colBlocked && Math.abs(midGx - nearestCol) < 0.38) {
      const candidateA = nearestCol - 0.5;
      const candidateB = nearestCol + 0.5;
      const minBound = Math.min(fx, tx) + 0.45;
      const maxBound = Math.max(fx, tx) - 0.45;
      if (candidateA >= minBound && candidateA <= maxBound) {
        midGx = candidateA;
      } else if (candidateB >= minBound && candidateB <= maxBound) {
        midGx = candidateB;
      }
    }
  }

  const rawMidX = cam.originX + (midGx + 0.5) * tilePx;
  const minScreenX = Math.min(start.x, end.x) + 4 * cam.zoom;
  const maxScreenX = Math.max(start.x, end.x) - 4 * cam.zoom;
  const midX =
    minScreenX < maxScreenX
      ? Math.max(minScreenX, Math.min(maxScreenX, rawMidX))
      : (start.x + end.x) * 0.5;

  const rawPts: ScreenPoint[] = [
    start,
    { x: midX, y: start.y },
    { x: midX, y: end.y },
    end,
  ];
  return createPolyline(bevelPolylineCorners(rawPts, bevelPx));
}

function getDefaultBurstLabel(kind: SimEventKind): string | null {
  switch (kind) {
    case 'split':
      return '4x SPLIT';
    case 'drop':
      return 'JAM';
    case 'block':
      return 'BLOCKED';
    case 'repair':
      return 'REPAIRED';
    case 'fault':
      return 'DOWN';
    case 'cache_hit':
      return 'HIT';
    case 'chaos_started':
      return 'FAULT';
    case 'mission_complete':
      return 'VERIFIED';
    case 'complete':
      return null;
  }
}

export function getBurstColor(kind: SimEventKind, palette: CanvasThemePalette): string {
  switch (kind) {
    case 'fault':
    case 'drop':
    case 'chaos_started':
      return palette.danger;
    case 'repair':
    case 'cache_hit':
    case 'complete':
      return palette.success;
    case 'split':
    case 'mission_complete':
      return palette.gold;
    case 'block':
      return palette.warning;
  }
}

/**
 * Deterministic client-side 60fps visual particle & burst engine driven strictly by Go
 * simulation telemetry (`edge.edgeQps`, `edge.packetBreakdown`, `target.loadRatio`,
 * `target.acceptRatio`, and `events`). Keeps active visual particles <= 220.
 */
export class PacketParticleSystem {
  public packets: VisualPacket[] = [];
  public bursts: VisualBurst[] = [];

  private spawnCredit = new Map<string, number>();
  private seenEventIds = new Set<string>();
  private seenEventQueue: string[] = [];
  private nextPacketSeq = 1;

  public reset(): void {
    this.packets = [];
    this.bursts = [];
    this.spawnCredit.clear();
    this.seenEventIds.clear();
    this.seenEventQueue = [];
  }

  public ingestEvents(events: readonly SimEvent[], palette: CanvasThemePalette): void {
    for (let i = 0; i < events.length; i += 1) {
      const ev = events[i];
      if (!ev || !ev.id || this.seenEventIds.has(ev.id)) {
        continue;
      }
      this.seenEventIds.add(ev.id);
      this.seenEventQueue.push(ev.id);
      if (this.seenEventQueue.length > MAX_SEEN_EVENT_IDS) {
        const oldest = this.seenEventQueue.shift();
        if (oldest) {
          this.seenEventIds.delete(oldest);
        }
      }

      const maxAge =
        ev.kind === 'fault' || ev.kind === 'repair' || ev.kind === 'mission_complete'
          ? 1.35
          : ev.kind === 'split' || ev.kind === 'block' || ev.kind === 'drop'
            ? 1.05
            : 0.72;

      this.bursts.push({
        id: ev.id,
        gridX: ev.gridX,
        gridY: ev.gridY,
        kind: ev.kind,
        color: getBurstColor(ev.kind, palette),
        age: 0,
        maxAge,
        label: ev.label ?? getDefaultBurstLabel(ev.kind) ?? undefined,
      });
    }

    if (this.bursts.length > MAX_VISUAL_BURSTS) {
      this.bursts.splice(0, this.bursts.length - MAX_VISUAL_BURSTS);
    }
  }

  public step(
    dt: number,
    running: boolean,
    speed: 1 | 2 | 4,
    nodes: readonly CityNode[],
    edges: readonly CityEdge[],
    packetSpecs: Partial<Record<PacketKind, PacketSpecMeta>>,
  ): void {
    const safeDt = Math.max(0, Math.min(0.05, dt));

    // Always age bursts so transitions complete cleanly even if paused right after a click
    for (let i = this.bursts.length - 1; i >= 0; i -= 1) {
      this.bursts[i].age += safeDt;
      if (this.bursts[i].age >= this.bursts[i].maxAge) {
        this.bursts.splice(i, 1);
      }
    }

    const nodeMap = new Map<string, CityNode>();
    for (let i = 0; i < nodes.length; i += 1) {
      nodeMap.set(nodes[i].id, nodes[i]);
    }

    const activeEdgeMap = new Map<string, CityEdge>();
    for (let i = 0; i < edges.length; i += 1) {
      const e = edges[i];
      const from = nodeMap.get(e.from);
      const to = nodeMap.get(e.to);
      if (!from || !to || e.severed || from.status === 'down' || to.status === 'down') {
        continue;
      }
      activeEdgeMap.set(e.id, e);
    }

    // Prune particles whose edges disappeared or became severed/down
    for (let i = this.packets.length - 1; i >= 0; i -= 1) {
      const pkt = this.packets[i];
      const edge = activeEdgeMap.get(pkt.edgeId);
      if (!edge) {
        this.packets.splice(i, 1);
        continue;
      }
      if (!running) {
        continue;
      }

      const target = nodeMap.get(edge.to);
      const congestionFactor =
        target && target.loadRatio > 0.85
          ? Math.max(0.32, 1 - (target.loadRatio - 0.85) * 1.1)
          : target && target.acceptRatio < 0.7
            ? 0.45
            : 1;

      const speedMult = speed === 4 ? 2.15 : speed === 2 ? 1.48 : 1;
      pkt.progress += safeDt * pkt.speed * speedMult * congestionFactor;
      if (pkt.progress >= 1) {
        this.packets.splice(i, 1);
      }
    }

    // Prune stale accumulator keys
    for (const key of this.spawnCredit.keys()) {
      const sep = key.indexOf('|');
      const edgeId = sep >= 0 ? key.slice(0, sep) : key;
      if (!activeEdgeMap.has(edgeId)) {
        this.spawnCredit.delete(key);
      }
    }

    if (!running) {
      return;
    }

    // Compute per-edge current counts so no single hot edge starves the 220-particle budget
    const countByEdge = new Map<string, number>();
    for (let i = 0; i < this.packets.length; i += 1) {
      const eid = this.packets[i].edgeId;
      countByEdge.set(eid, (countByEdge.get(eid) ?? 0) + 1);
    }

    const activeEdges = Array.from(activeEdgeMap.values());
    const maxPerEdge = Math.max(4, Math.min(18, Math.floor(MAX_VISUAL_PACKETS / Math.max(1, activeEdges.length)) + 3));
    const speedMult = speed === 4 ? 1.8 : speed === 2 ? 1.35 : 1;

    for (let i = 0; i < activeEdges.length; i += 1) {
      if (this.packets.length >= MAX_VISUAL_PACKETS) {
        break;
      }
      const edge = activeEdges[i];
      const breakdown = edge.packetBreakdown;
      const entries: Array<[PacketKind, number]> = [];

      if (breakdown) {
        for (let k = 0; k < PACKET_ORDER.length; k += 1) {
          const kind = PACKET_ORDER[k];
          const qps = breakdown[kind] ?? 0;
          if (qps > 0.05) {
            entries.push([kind, qps]);
          }
        }
      }

      if (entries.length === 0 && (edge.edgeQps > 0.05 || edge.activePackets > 0)) {
        const fallbackKind = edge.dominantPacketKind ?? 'read';
        const fallbackQps = edge.edgeQps > 0.05 ? edge.edgeQps : edge.activePackets * 12;
        entries.push([fallbackKind, fallbackQps]);
      }

      if (entries.length === 0) {
        continue;
      }

      for (let eIdx = 0; eIdx < entries.length; eIdx += 1) {
        if (this.packets.length >= MAX_VISUAL_PACKETS) {
          break;
        }
        const currentEdgeCount = countByEdge.get(edge.id) ?? 0;
        if (currentEdgeCount >= maxPerEdge) {
          break;
        }

        const [kind, qps] = entries[eIdx];
        // Logarithmic visual spawn rate (packets/sec): legible at 5 QPS and calm at 1000+ QPS
        const ratePerSec =
          Math.min(5.2, 0.55 + Math.log10(1 + qps) * 1.45) *
          (kind === 'freight_truck' ? 0.55 : 1) *
          speedMult;

        const creditKey = `${edge.id}|${kind}`;
        const prevCredit = this.spawnCredit.get(creditKey) ?? 0.65;
        let nextCredit = prevCredit + ratePerSec * safeDt;

        if (nextCredit >= 1) {
          nextCredit -= Math.floor(nextCredit);
          const meta = packetSpecs[kind];
          const baseSpeed = meta?.speed
            ? Math.max(0.3, Math.min(1.15, meta.speed))
            : DEFAULT_PACKET_SPEED[kind];

          this.packets.push({
            id: `vp_${this.nextPacketSeq++}`,
            kind,
            edgeId: edge.id,
            fromNodeId: edge.from,
            toNodeId: edge.to,
            progress: 0.02,
            speed: baseSpeed,
            cargoBlocks: meta?.cargoBlocks ?? (kind === 'freight_truck' ? 4 : 1),
          });
          countByEdge.set(edge.id, currentEdgeCount + 1);
        }

        this.spawnCredit.set(creditKey, Math.min(nextCredit, 1.5));
      }
    }
  }
}

/**
 * Renders one visual packet on its orthogonal belt polyline with distinct editorial shapes
 * for all 9 PacketKinds using Onora Design System colors.
 */
export function renderPacketOnBelt(
  ctx: CanvasRenderingContext2D,
  packet: VisualPacket,
  poly: BeltPolyline,
  zoom: number,
  palette: CanvasThemePalette,
  packetSpecs?: Partial<Record<PacketKind, PacketSpecMeta>>,
  wallTime = 0,
): void {
  const p = 0.05 + Math.max(0, Math.min(1, packet.progress)) * 0.9;
  const head = samplePolyline(poly, p);
  const packetColor = resolvePacketColor(packet.kind, palette.mode, packetSpecs);

  if (packet.kind === 'freight_truck') {
    // 4-block articulated wearable & lab batch truck: cab + 3 trailing containers
    const trailerStep = Math.max(7.2, 10.4 * zoom);
    const contL = Math.max(6.0, 8.6 * zoom);
    const contW = Math.max(4.6, 6.6 * zoom);
    const trailerColors = [palette.warning, palette.gold, palette.warning];

    const startS = samplePolylineAtDist(poly, 0);
    const samples: PolylineSample[] = [head];
    for (let t = 1; t <= 3; t += 1) {
      const targetDist = head.dist - t * trailerStep;
      if (targetDist >= 0) {
        samples.push(samplePolylineAtDist(poly, targetDist));
      } else {
        samples.push({
          x: startS.x + startS.ux * targetDist,
          y: startS.y + startS.uy * targetDist,
          ux: startS.ux,
          uy: startS.uy,
          angle: startS.angle,
          dist: targetDist,
        });
      }
    }

    // Articulated coupler bar
    ctx.strokeStyle = palette.mutedText;
    ctx.lineWidth = Math.max(1.4, 1.9 * zoom);
    ctx.beginPath();
    for (let i = 0; i < samples.length - 1; i += 1) {
      ctx.moveTo(samples[i].x, samples[i].y);
      ctx.lineTo(samples[i + 1].x, samples[i + 1].y);
    }
    ctx.stroke();

    // 3 cargo blocks trailing behind tractor cab
    for (let t = 3; t >= 1; t -= 1) {
      const s = samples[t];
      ctx.save();
      ctx.translate(s.x, s.y);
      ctx.rotate(s.angle);

      ctx.fillStyle = palette.groundShadow;
      ctx.fillRect(-contL * 0.5 + 1.1, -contW * 0.5 + 1.3, contL, contW);

      ctx.fillStyle = trailerColors[t - 1];
      ctx.fillRect(-contL * 0.5, -contW * 0.5, contL, contW);

      ctx.strokeStyle = palette.packetRib;
      ctx.lineWidth = Math.max(0.7, 0.85 * zoom);
      ctx.beginPath();
      ctx.moveTo(-contL * 0.16, -contW * 0.46);
      ctx.lineTo(-contL * 0.16, contW * 0.46);
      ctx.moveTo(contL * 0.16, -contW * 0.46);
      ctx.lineTo(contL * 0.16, contW * 0.46);
      ctx.stroke();

      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = Math.max(0.9, 1.1 * zoom);
      ctx.strokeRect(-contL * 0.5, -contW * 0.5, contL, contW);
      ctx.restore();
    }

    // Front cab (block 4)
    const cabL = Math.max(6.6, 9.4 * zoom);
    const cabW = Math.max(5.0, 7.2 * zoom);
    ctx.save();
    ctx.translate(head.x, head.y);
    ctx.rotate(head.angle);

    ctx.fillStyle = palette.groundShadow;
    ctx.fillRect(-cabL * 0.5 + 1.1, -cabW * 0.5 + 1.3, cabL, cabW);

    drawRoundedRectPath(ctx, -cabL * 0.5, -cabW * 0.5, cabL, cabW, 1.5 * zoom);
    ctx.fillStyle = palette.iconInk;
    ctx.fill();
    ctx.strokeStyle = palette.outline;
    ctx.lineWidth = Math.max(0.95, 1.15 * zoom);
    ctx.stroke();

    ctx.fillStyle = palette.gold;
    ctx.fillRect(cabL * 0.12, -cabW * 0.34, cabL * 0.24, cabW * 0.68);
    ctx.restore();
    return;
  }

  ctx.save();
  ctx.translate(head.x, head.y);
  ctx.rotate(head.angle);

  const sz = Math.max(5.5, 7.8 * zoom);
  const half = sz * 0.5;
  const olw = Math.max(0.9, 1.15 * zoom);

  switch (packet.kind) {
    case 'read': {
      // Chart & Vitality read: rounded square with specular corner
      ctx.fillStyle = palette.groundShadow;
      ctx.fillRect(-half + 1, -half + 1.2, sz, sz);
      drawRoundedRectPath(ctx, -half, -half, sz, sz, 1.6 * zoom);
      ctx.fillStyle = packetColor;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.stroke();

      ctx.fillStyle = palette.packetSpecular;
      ctx.fillRect(-half + 1.2, -half + 1.2, sz * 0.28, sz * 0.28);
      break;
    }

    case 'write': {
      // Chart & check-in write: square with inner dark-forest core mark
      ctx.fillStyle = palette.groundShadow;
      ctx.fillRect(-half + 1, -half + 1.2, sz, sz);
      ctx.fillStyle = packetColor;
      ctx.fillRect(-half, -half, sz, sz);
      ctx.fillStyle = palette.goldOnSolid;
      ctx.fillRect(-sz * 0.16, -sz * 0.16, sz * 0.32, sz * 0.32);
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.strokeRect(-half, -half, sz, sz);
      break;
    }

    case 'static': {
      // React SPA & Lab PDF: diamond
      const d = sz * 0.64;
      ctx.beginPath();
      ctx.moveTo(d, 0);
      ctx.lineTo(0, d);
      ctx.lineTo(-d, 0);
      ctx.lineTo(0, -d);
      ctx.closePath();
      ctx.fillStyle = packetColor;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.stroke();
      break;
    }

    case 'chunk': {
      // Golden split chunk square
      const cs = Math.max(4.5, 6.2 * zoom);
      const ch = cs * 0.5;
      ctx.fillStyle = palette.groundShadow;
      ctx.fillRect(-ch + 0.8, -ch + 1.0, cs, cs);
      drawRoundedRectPath(ctx, -ch, -ch, cs, cs, 1.2 * zoom);
      ctx.fillStyle = palette.gold;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.stroke();
      break;
    }

    case 'realtime': {
      // Live SSE pulse: concentric breathing ring + core dot
      const pulse = 0.5 + 0.5 * Math.sin(wallTime * 8 + packet.progress * 10);
      const outerR = Math.max(4.2, (5.4 + pulse * 1.4) * zoom);
      const innerR = Math.max(2.3, 3.1 * zoom);

      ctx.beginPath();
      ctx.arc(0, 0, outerR, 0, Math.PI * 2);
      ctx.fillStyle = hexWithAlpha(packetColor, 0.22);
      ctx.fill();
      ctx.strokeStyle = packetColor;
      ctx.lineWidth = Math.max(0.9, 1.15 * zoom);
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(0, 0, innerR, 0, Math.PI * 2);
      ctx.fillStyle = packetColor;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = Math.max(0.75, 0.9 * zoom);
      ctx.stroke();
      break;
    }

    case 'celebrity': {
      // 6 AM Moments burst: star emblem + outer ring halo
      const ringR = sz * 0.82;
      ctx.beginPath();
      ctx.arc(0, 0, ringR, 0, Math.PI * 2);
      ctx.strokeStyle = hexWithAlpha(packetColor, 0.55);
      ctx.lineWidth = Math.max(0.9, 1.1 * zoom);
      ctx.stroke();

      const rOut = sz * 0.66;
      const rIn = sz * 0.3;
      ctx.beginPath();
      for (let i = 0; i < 8; i += 1) {
        const a = (i * Math.PI) / 4;
        const rad = i % 2 === 0 ? rOut : rIn;
        if (i === 0) ctx.moveTo(Math.cos(a) * rad, Math.sin(a) * rad);
        else ctx.lineTo(Math.cos(a) * rad, Math.sin(a) * rad);
      }
      ctx.closePath();
      ctx.fillStyle = packetColor;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.stroke();
      break;
    }

    case 'payment': {
      // Payment shield: gold-rimmed clinical shield pointing along travel axis
      const sw = Math.max(6.2, 8.6 * zoom);
      const sh = Math.max(5.6, 7.8 * zoom);
      ctx.beginPath();
      ctx.moveTo(sw * 0.55, 0);
      ctx.quadraticCurveTo(sw * 0.2, sh * 0.5, -sw * 0.45, sh * 0.45);
      ctx.lineTo(-sw * 0.45, -sh * 0.45);
      ctx.quadraticCurveTo(sw * 0.2, -sh * 0.5, sw * 0.55, 0);
      ctx.closePath();
      ctx.fillStyle = palette.gold;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.stroke();

      // Inner shield core
      ctx.beginPath();
      ctx.arc(-sw * 0.06, 0, Math.max(1.5, 2.0 * zoom), 0, Math.PI * 2);
      ctx.fillStyle = palette.goldOnSolid;
      ctx.fill();
      break;
    }

    case 'attack': {
      // Sharp warm-brick red attack spike
      const as = sz * 0.84;
      ctx.beginPath();
      ctx.moveTo(as * 0.88, 0);
      ctx.lineTo(-as * 0.65, -as * 0.66);
      ctx.lineTo(-as * 0.32, 0);
      ctx.lineTo(-as * 0.65, as * 0.66);
      ctx.closePath();
      ctx.fillStyle = palette.danger;
      ctx.fill();
      ctx.strokeStyle = palette.outline;
      ctx.lineWidth = olw;
      ctx.stroke();
      break;
    }
  }

  ctx.restore();
}

function clampTagPos(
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

/**
 * Renders expanding ring bursts and coalesced floating callout tags (max 1 per tile by priority).
 */
export function renderVisualBursts(
  ctx: CanvasRenderingContext2D,
  bursts: readonly VisualBurst[],
  cam: CameraTransform,
  palette: CanvasThemePalette,
  tileHasAlertPointer: ReadonlySet<string>,
  viewW: number,
  viewH: number,
): void {
  const coalesced = new Map<string, VisualBurst>();
  for (let i = 0; i < bursts.length; i += 1) {
    const burst = bursts[i];
    const maxAge = Math.max(0.1, burst.maxAge);
    const progress = Math.max(0, Math.min(1, burst.age / maxAge));
    const fade = Math.pow(1 - progress, 1.35);
    if (fade <= 0.02) {
      continue;
    }
    const key = `${burst.gridX},${burst.gridY}`;
    const existing = coalesced.get(key);
    if (!existing) {
      coalesced.set(key, burst);
    } else {
      const nextPrio = BURST_PRIORITY[burst.kind] ?? 1;
      const prevPrio = BURST_PRIORITY[existing.kind] ?? 1;
      if (nextPrio > prevPrio || (nextPrio === prevPrio && burst.age < existing.age)) {
        coalesced.set(key, burst);
      }
    }
  }

  coalesced.forEach((burst, tileKey) => {
    const maxAge = Math.max(0.1, burst.maxAge);
    const progress = Math.max(0, Math.min(1, burst.age / maxAge));
    const easeOut = 1 - Math.pow(1 - progress, 3);
    const fade = Math.pow(1 - progress, 1.35);
    const burstColor = getBurstColor(burst.kind, palette);

    const center = gridToScreen(burst.gridX, burst.gridY, 0, cam.originX, cam.originY, cam.zoom);
    const ringR =
      (16 + easeOut * (burst.kind === 'fault' || burst.kind === 'repair' || burst.kind === 'mission_complete' ? 40 : 26)) *
      cam.zoom;

    ctx.beginPath();
    ctx.arc(center.x, center.y, ringR, 0, Math.PI * 2);
    ctx.strokeStyle = hexWithAlpha(burstColor, fade * 0.85);
    ctx.lineWidth = Math.max(1.1, (2.0 - progress * 1.0) * cam.zoom);
    ctx.stroke();

    const rawTag = burst.label ?? getDefaultBurstLabel(burst.kind);
    const tagText = rawTag === 'EDGE HIT' ? 'HIT' : rawTag;
    if (!tagText) {
      return;
    }

    const hasAlertBadge = tileHasAlertPointer.has(tileKey);
    const isRoutineTag =
      ROUTINE_BURST_TAGS.has(tagText) ||
      burst.kind === 'cache_hit' ||
      burst.kind === 'complete';
    if (hasAlertBadge && isRoutineTag) {
      return;
    }

    const baseOffset = hasAlertBadge ? NODE_HALF_H + 30 : NODE_HALF_H + 12;
    const tagY = center.y - (baseOffset + easeOut * 18) * cam.zoom;
    ctx.save();
    ctx.globalAlpha = Math.min(1, fade * 1.2);
    ctx.font = `700 8.5px ${CANVAS_FONTS.mono}`;
    const textW = ctx.measureText(tagText).width;
    const pw = textW + 12;
    const ph = 15;
    const clampedTag = clampTagPos(
      center.x - pw * 0.5,
      tagY - ph * 0.5,
      pw,
      ph,
      viewW,
      viewH,
    );

    drawRoundedRectPath(ctx, clampedTag.x, clampedTag.y, pw, ph, 4);
    ctx.fillStyle = palette.plaqueBg;
    ctx.fill();
    ctx.strokeStyle = burstColor;
    ctx.lineWidth = 1;
    ctx.stroke();

    ctx.fillStyle = burstColor;
    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    ctx.fillText(tagText, clampedTag.x + pw * 0.5, clampedTag.y + ph * 0.5 + 0.5);
    ctx.restore();
  });
}
