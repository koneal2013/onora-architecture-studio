import type { CityEdge, CityNode } from '../types/game';
import { gridToScreen, type CameraTransform, type ScreenPoint } from './boardMath';

export interface PolylineLike {
  points: readonly ScreenPoint[];
  cumLens: readonly number[];
  totalLen: number;
}

export interface DnsLookupBadge {
  edgeId: string;
  x: number;
  y: number;
  width: number;
  height: number;
  label: string;
  isDown: boolean;
}

export interface DnsClientBadge {
  dnsNodeId: string;
  x: number;
  y: number;
  width: number;
  height: number;
  /** Wire anchor point when the badge lifts above/below a tight 1-tile gap */
  anchorX?: number;
  anchorY?: number;
  label: string;
  isDown: boolean;
  targetCount: number;
}

export interface DnsHandoffSignals {
  lookupBadges: DnsLookupBadge[];
  clientBadges: DnsClientBadge[];
}

interface Box2D {
  id: string;
  left: number;
  right: number;
  top: number;
  bottom: number;
}

const MIN_SIGNAL_ZOOM = 0.42;
const RICH_LABEL_ZOOM = 0.7;

function sampleAtDist(poly: PolylineLike, dist: number): ScreenPoint {
  const { points, cumLens, totalLen } = poly;
  if (points.length === 0) return { x: 0, y: 0 };
  if (points.length === 1 || totalLen <= 0.001) return points[0];

  const clamped = Math.max(0, Math.min(totalLen, dist));
  let segIdx = 0;
  for (let i = 1; i < cumLens.length; i += 1) {
    if (clamped <= cumLens[i] || i === cumLens.length - 1) {
      segIdx = i - 1;
      break;
    }
  }
  const p0 = points[segIdx];
  const p1 = points[Math.min(points.length - 1, segIdx + 1)];
  const segStart = cumLens[segIdx] ?? 0;
  const segLen = Math.max(0.001, (cumLens[segIdx + 1] ?? totalLen) - segStart);
  const t = Math.max(0, Math.min(1, (clamped - segStart) / segLen));
  return {
    x: p0.x + (p1.x - p0.x) * t,
    y: p0.y + (p1.y - p0.y) * t,
  };
}

function overlapsAnyBox(cx: number, cy: number, w: number, h: number, boxes: readonly Box2D[]): boolean {
  const left = cx - w * 0.5;
  const right = cx + w * 0.5;
  const top = cy - h * 0.5;
  const bottom = cy + h * 0.5;
  for (let i = 0; i < boxes.length; i += 1) {
    const b = boxes[i];
    if (left < b.right && right > b.left && top < b.bottom && bottom > b.top) {
      return true;
    }
  }
  return false;
}

/**
 * Finds the x-coordinate of the first vertical riser segment on an orthogonal HVH polyline,
 * which is where a branching wire turns away from the DNS exit row.
 */
function findFirstVerticalRiserX(poly: PolylineLike): number | null {
  const { points } = poly;
  for (let i = 0; i < points.length - 1; i += 1) {
    const a = points[i];
    const b = points[i + 1];
    const dx = Math.abs(b.x - a.x);
    const dy = Math.abs(b.y - a.y);
    if (dy > 4 && dy > dx * 2) {
      return (a.x + b.x) * 0.5;
    }
  }
  return null;
}

/**
 * Computes visual DNS lookup (`⇄ IP`) and post-DNS Client handoff (`CLIENT` / `CLIENT → IP`)
 * badge placements so learners can see at a glance that DNS returns an IP to the member's
 * browser or app, and the client itself opens the connection to the CDN, Gateway, LB, or API.
 */
export function computeDnsHandoffSignals(
  nodes: readonly CityNode[],
  edges: readonly CityEdge[],
  beltRoutes: ReadonlyMap<string, PolylineLike>,
  cam: CameraTransform,
  nodeHalfW = 44,
  nodeHalfH = 42,
): DnsHandoffSignals {
  if (cam.zoom < MIN_SIGNAL_ZOOM) {
    return { lookupBadges: [], clientBadges: [] };
  }

  const nodeMap = new Map<string, CityNode>();
  const pad = 5 * cam.zoom;
  const nodeBoxes: Box2D[] = [];
  const nodeCenters = new Map<string, ScreenPoint>();

  for (let i = 0; i < nodes.length; i += 1) {
    const n = nodes[i];
    nodeMap.set(n.id, n);
    const center = gridToScreen(n.gridX, n.gridY, 0, cam.originX, cam.originY, cam.zoom);
    nodeCenters.set(n.id, center);
    nodeBoxes.push({
      id: n.id,
      left: center.x - nodeHalfW * cam.zoom - pad,
      right: center.x + nodeHalfW * cam.zoom + pad,
      top: center.y - nodeHalfH * cam.zoom - pad,
      bottom: center.y + nodeHalfH * cam.zoom + pad,
    });
  }

  const scale = Math.max(0.74, Math.min(1.12, cam.zoom));
  const lookupBadges: DnsLookupBadge[] = [];
  const clientBadges: DnsClientBadge[] = [];

  // 1. Incoming lookup cues (`⇄ IP`) on wires entering a DNS node
  const lookupW = 38 * scale;
  const lookupH = 17 * scale;
  for (let i = 0; i < edges.length; i += 1) {
    const edge = edges[i];
    const fromNode = nodeMap.get(edge.from);
    const toNode = nodeMap.get(edge.to);
    if (!fromNode || !toNode || toNode.kind !== 'dns' || fromNode.kind === 'dns') {
      continue;
    }
    const poly = beltRoutes.get(edge.id);
    if (!poly || poly.totalLen < 48 * cam.zoom) {
      continue;
    }
    const mid = sampleAtDist(poly, poly.totalLen * 0.5);
    if (overlapsAnyBox(mid.x, mid.y, lookupW, lookupH, nodeBoxes)) {
      continue;
    }
    lookupBadges.push({
      edgeId: edge.id,
      x: mid.x,
      y: mid.y,
      width: lookupW,
      height: lookupH,
      label: '⇄ IP',
      isDown: Boolean(edge.severed) || fromNode.status === 'down' || toNode.status === 'down',
    });
  }

  // 2. Post-DNS Client handoff badges (`CLIENT` / `CLIENT → IP`), 1 per wired DNS node
  const compactW = 64 * scale;
  const richW = 92 * scale;
  const badgeH = 21 * scale;

  for (let i = 0; i < nodes.length; i += 1) {
    const dnsNode = nodes[i];
    if (dnsNode.kind !== 'dns') {
      continue;
    }

    const outgoing: Array<{ edge: CityEdge; target: CityNode; poly: PolylineLike }> = [];
    for (let j = 0; j < edges.length; j += 1) {
      const edge = edges[j];
      if (edge.from !== dnsNode.id) continue;
      const target = nodeMap.get(edge.to);
      if (!target || target.kind === 'dns') continue;
      const poly = beltRoutes.get(edge.id);
      if (!poly || poly.totalLen <= 0.001) continue;
      outgoing.push({ edge, target, poly });
    }

    if (outgoing.length === 0) {
      continue;
    }

    const dnsCenter = nodeCenters.get(dnsNode.id)!;
    const isDown = dnsNode.status === 'down' || dnsNode.status === 'degraded';

    const candidates: ScreenPoint[] = [];

    // Candidate A: Shared exit branch hub when all outgoing targets sit to the right (or left) of DNS
    const allRight = outgoing.every((o) => o.target.gridX > dnsNode.gridX);
    const allLeft = outgoing.every((o) => o.target.gridX < dnsNode.gridX);
    if (allRight || allLeft) {
      const dir = allRight ? 1 : -1;
      const riserXs: number[] = [];
      let straightMidX: number | null = null;

      for (let k = 0; k < outgoing.length; k += 1) {
        const item = outgoing[k];
        if (item.target.gridY === dnsNode.gridY) {
          const mid = sampleAtDist(item.poly, item.poly.totalLen * 0.5);
          if (straightMidX === null || (dir === 1 ? mid.x < straightMidX : mid.x > straightMidX)) {
            straightMidX = mid.x;
          }
        } else {
          const rx = findFirstVerticalRiserX(item.poly);
          if (rx !== null) {
            riserXs.push(rx);
          }
        }
      }

      if (riserXs.length > 0) {
        const nearestRiserX = dir === 1 ? Math.min(...riserXs) : Math.max(...riserXs);
        candidates.push({ x: nearestRiserX, y: dnsCenter.y });
      }
      if (straightMidX !== null) {
        candidates.push({ x: straightMidX, y: dnsCenter.y });
      }
    }

    // Candidate B: Sample points along primary outgoing polyline (prefer same-row, else longest)
    const sortedOutgoing = [...outgoing].sort((a, b) => {
      const aStraight = a.target.gridY === dnsNode.gridY ? 1 : 0;
      const bStraight = b.target.gridY === dnsNode.gridY ? 1 : 0;
      if (aStraight !== bStraight) return bStraight - aStraight;
      return b.poly.totalLen - a.poly.totalLen;
    });
    const primary = sortedOutgoing[0];
    const sampleFractions = [0.5, 0.4, 0.6, 0.32, 0.68];
    for (let f = 0; f < sampleFractions.length; f += 1) {
      candidates.push(sampleAtDist(primary.poly, primary.poly.totalLen * sampleFractions[f]));
    }

    const labelSpecs =
      cam.zoom >= RICH_LABEL_ZOOM
        ? [
            { label: 'CLIENT → IP', width: richW },
            { label: 'CLIENT', width: compactW },
          ]
        : [{ label: 'CLIENT', width: compactW }];

    let placed: DnsClientBadge | null = null;
    for (let c = 0; c < candidates.length && !placed; c += 1) {
      const pt = candidates[c];
      for (let s = 0; s < labelSpecs.length; s += 1) {
        const spec = labelSpecs[s];
        if (!overlapsAnyBox(pt.x, pt.y, spec.width, badgeH, nodeBoxes)) {
          placed = {
            dnsNodeId: dnsNode.id,
            x: pt.x,
            y: pt.y,
            width: spec.width,
            height: badgeH,
            label: spec.label,
            isDown,
            targetCount: outgoing.length,
          };
          break;
        }
      }
    }

    // Fallback for tight 1-tile adjacent gaps: lift cleanly above or below wire midpoint with stem
    if (!placed) {
      const mid = sampleAtDist(primary.poly, primary.poly.totalLen * 0.5);
      const liftOffset = nodeHalfH * cam.zoom + pad + badgeH * 0.5 + 4 * cam.zoom;
      const aboveY = mid.y - liftOffset;
      const belowY = mid.y + liftOffset;
      const chosenY = !overlapsAnyBox(mid.x, aboveY, compactW, badgeH, nodeBoxes)
        ? aboveY
        : belowY;
      placed = {
        dnsNodeId: dnsNode.id,
        x: mid.x,
        y: chosenY,
        width: compactW,
        height: badgeH,
        anchorX: mid.x,
        anchorY: mid.y,
        label: 'CLIENT',
        isDown,
        targetCount: outgoing.length,
      };
    }

    clientBadges.push(placed);
  }

  return { lookupBadges, clientBadges };
}

export function hitTestDnsClientBadge(
  sx: number,
  sy: number,
  badges: readonly DnsClientBadge[],
  padPx = 2,
): DnsClientBadge | null {
  for (let i = badges.length - 1; i >= 0; i -= 1) {
    const b = badges[i];
    const left = b.x - b.width * 0.5 - padPx;
    const right = b.x + b.width * 0.5 + padPx;
    const top = b.y - b.height * 0.5 - padPx;
    const bottom = b.y + b.height * 0.5 + padPx;
    if (sx >= left && sx <= right && sy >= top && sy <= bottom) {
      return b;
    }
  }
  return null;
}
