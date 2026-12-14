import type { CityNode, NodeCatalogEntry, NodeKind } from '../types/game';
import { NODE_H, NODE_W } from './boardMath';
import {
  CANVAS_FONTS,
  getTrafficLoadColor,
  hexWithAlpha,
  resolveNodeAccentColor,
  type CanvasThemePalette,
} from './canvasTheme';

export const COMPACT_NODE_LABELS: Readonly<Record<NodeKind, string>> = {
  internet: 'CLIENTS',
  celebrity_source: 'BURST',
  dns: 'DNS',
  cdn: 'CDN',
  gateway: 'GATEWAY',
  load_balancer: 'PROXY',
  app_server: 'GO API',
  ws_gateway: 'AI SSE',
  chunker: 'SPLIT',
  transcoder: 'VITAL',
  fanout_worker: 'HITL',
  queue: 'QUEUE',
  cache: 'CACHE',
  sql_db: 'PG-16',
  read_replica: 'REPLICA',
  shard_router: 'ROUTER',
  sharded_db: 'SHARDS',
  object_storage: 'BLOB',
  monitor: 'WATCH',
};

const TILE_TWO_LINE_LABELS: Readonly<Record<NodeKind, readonly string[]>> = {
  internet: ['MEMBERS', 'PORTAL'],
  celebrity_source: ['6 AM', 'BURST'],
  dns: ['CLINIC', 'DNS'],
  cdn: ['EDGE', 'CDN'],
  gateway: ['AUTH', 'GATEWAY'],
  load_balancer: ['REVERSE', 'PROXY'],
  app_server: ['GO API', 'SERVICE'],
  ws_gateway: ['ASK ONORA', 'AI SSE'],
  chunker: ['INGEST', 'SPLITTER'],
  transcoder: ['VITALITY', 'WORKER'],
  fanout_worker: ['HITL', 'WORKER'],
  queue: ['DURABLE', 'QUEUE'],
  cache: ['VALKEY', 'CACHE'],
  sql_db: ['POSTGRES', 'PG-16'],
  read_replica: ['READ', 'REPLICA'],
  shard_router: ['SHARD', 'ROUTER'],
  sharded_db: ['SHARDED', 'TELEMETRY'],
  object_storage: ['OBJECT', 'STORE'],
  monitor: ['WATCHDOG', 'TELEMETRY'],
};

export function drawRoundedRectPath(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  w: number,
  h: number,
  r: number,
): void {
  const radius = Math.max(0, Math.min(r, w * 0.5, h * 0.5));
  ctx.beginPath();
  ctx.moveTo(x + radius, y);
  ctx.lineTo(x + w - radius, y);
  ctx.quadraticCurveTo(x + w, y, x + w, y + radius);
  ctx.lineTo(x + w, y + h - radius);
  ctx.quadraticCurveTo(x + w, y + h, x + w - radius, y + h);
  ctx.lineTo(x + radius, y + h);
  ctx.quadraticCurveTo(x, y + h, x, y + h - radius);
  ctx.lineTo(x, y + radius);
  ctx.quadraticCurveTo(x, y, x + radius, y);
  ctx.closePath();
}

/**
 * Draws a crisp solid filled triangular arrowhead at (x, y) pointing along `angle`.
 */
export function drawSolidArrowhead(
  ctx: CanvasRenderingContext2D,
  x: number,
  y: number,
  angle: number,
  size: number,
  fillColor: string,
  outlineColor: string,
): void {
  ctx.save();
  ctx.translate(x, y);
  ctx.rotate(angle);
  ctx.beginPath();
  ctx.moveTo(size * 0.72, 0);
  ctx.lineTo(-size * 0.58, -size * 0.62);
  ctx.lineTo(-size * 0.32, 0);
  ctx.lineTo(-size * 0.58, size * 0.62);
  ctx.closePath();
  ctx.fillStyle = fillColor;
  ctx.fill();
  ctx.strokeStyle = outlineColor;
  ctx.lineWidth = Math.max(1.0, size * 0.14);
  ctx.lineJoin = 'round';
  ctx.stroke();
  ctx.restore();
}

/**
 * Draws 4 crisp drafting corner brackets framing a selected or alerting architecture tile.
 */
export function drawTileCornerBrackets(
  ctx: CanvasRenderingContext2D,
  cx: number,
  cy: number,
  halfW: number,
  halfH: number,
  armLen: number,
  color: string,
  lineWidth: number,
): void {
  const x0 = cx - halfW;
  const x1 = cx + halfW;
  const y0 = cy - halfH;
  const y1 = cy + halfH;

  ctx.beginPath();
  ctx.moveTo(x0, y0 + armLen);
  ctx.lineTo(x0, y0);
  ctx.lineTo(x0 + armLen, y0);

  ctx.moveTo(x1 - armLen, y0);
  ctx.lineTo(x1, y0);
  ctx.lineTo(x1, y0 + armLen);

  ctx.moveTo(x1, y1 - armLen);
  ctx.lineTo(x1, y1);
  ctx.lineTo(x1 - armLen, y1);

  ctx.moveTo(x0 + armLen, y1);
  ctx.lineTo(x0, y1);
  ctx.lineTo(x0, y1 - armLen);

  ctx.strokeStyle = color;
  ctx.lineWidth = lineWidth;
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';
  ctx.stroke();
}

/**
 * Draws a minimalist stroke-only client monitor glyph inside post-DNS Client handoff badges.
 */
export function renderClientDeviceIcon(
  ctx: CanvasRenderingContext2D,
  cx: number,
  cy: number,
  scale: number,
  strokeColor: string,
  palette: CanvasThemePalette,
): void {
  const sw = 10 * scale;
  const sh = 7 * scale;
  const sx = cx - sw * 0.5;
  const sy = cy - sh * 0.5 - 1.1 * scale;

  ctx.save();
  ctx.strokeStyle = strokeColor;
  ctx.fillStyle = hexWithAlpha(strokeColor, palette.isLight ? 0.12 : 0.18);
  ctx.lineWidth = Math.max(1.1, 1.45 * scale);
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';

  drawRoundedRectPath(ctx, sx, sy, sw, sh, 1.6 * scale);
  ctx.fill();
  ctx.stroke();

  ctx.beginPath();
  ctx.moveTo(cx, sy + sh);
  ctx.lineTo(cx, sy + sh + 2.2 * scale);
  ctx.moveTo(cx - 3.2 * scale, sy + sh + 2.2 * scale);
  ctx.lineTo(cx + 3.2 * scale, sy + sh + 2.2 * scale);
  ctx.stroke();
  ctx.restore();
}

/**
 * Draws a crisp Canvas2D stroke-only architectural icon for all 19 NodeKinds.
 * Strictly Onora drafting linework: lineWidth 1.6 scaled, round caps/joins, zero emoji.
 */
export function renderMachineIcon(
  ctx: CanvasRenderingContext2D,
  kind: NodeKind,
  cx: number,
  cy: number,
  r: number,
  palette: CanvasThemePalette,
  accentColor: string,
  queueRatio: number,
  blockedCount: number,
  isDown: boolean,
  wallTime: number,
  isGhost: boolean,
): void {
  const u = r / 8.5;
  const primaryInk = isDown ? palette.downIconInk : palette.iconInk;
  const ink = isGhost ? hexWithAlpha(primaryInk, 0.88) : primaryInk;
  const rawAccent = isDown ? palette.downIconInk : accentColor;
  const accent = isGhost ? hexWithAlpha(rawAccent, 0.9) : rawAccent;
  const lw = Math.max(1.15, 1.6 * (r / 15));
  const thinLw = Math.max(0.95, 1.25 * (r / 15));

  ctx.save();
  ctx.translate(cx, cy);
  ctx.lineCap = 'round';
  ctx.lineJoin = 'round';

  switch (kind) {
    case 'internet': {
      // Clinical wireframe globe: outer ring + meridian ellipse + equator
      const gr = 7.4 * u;
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.arc(0, 0, gr, 0, Math.PI * 2);
      ctx.stroke();

      ctx.strokeStyle = hexWithAlpha(ink, 0.85);
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.ellipse(0, 0, gr * 0.44, gr, 0, 0, Math.PI * 2);
      ctx.moveTo(-gr, 0);
      ctx.lineTo(gr, 0);
      ctx.stroke();
      break;
    }

    case 'celebrity_source': {
      // 6 AM Moments sunburst: refined 4-point concave editorial star + core ring
      const tip = 7.7 * u;
      const ctrl = 1.35 * u;
      ctx.beginPath();
      ctx.moveTo(0, -tip);
      ctx.quadraticCurveTo(ctrl, -ctrl, tip, 0);
      ctx.quadraticCurveTo(ctrl, ctrl, 0, tip);
      ctx.quadraticCurveTo(-ctrl, ctrl, -tip, 0);
      ctx.quadraticCurveTo(-ctrl, -ctrl, 0, -tip);
      ctx.closePath();
      ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.08 : 0.16);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(0, 0, 1.55 * u, 0, Math.PI * 2);
      ctx.strokeStyle = ink;
      ctx.lineWidth = thinLw;
      ctx.stroke();
      break;
    }

    case 'dns': {
      // Precision compass reticle + central diamond
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.arc(0, 0, 5.2 * u, 0, Math.PI * 2);
      ctx.stroke();

      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.moveTo(0, -7.8 * u);
      ctx.lineTo(0, -4.3 * u);
      ctx.moveTo(0, 4.3 * u);
      ctx.lineTo(0, 7.8 * u);
      ctx.moveTo(-7.8 * u, 0);
      ctx.lineTo(-4.3 * u, 0);
      ctx.moveTo(4.3 * u, 0);
      ctx.lineTo(7.8 * u, 0);
      ctx.stroke();

      const dm = 2.25 * u;
      ctx.beginPath();
      ctx.moveTo(0, -dm);
      ctx.lineTo(dm, 0);
      ctx.lineTo(0, dm);
      ctx.lineTo(-dm, 0);
      ctx.closePath();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.08 : 0.22);
      ctx.fill();
      ctx.stroke();
      break;
    }

    case 'cdn': {
      // Edge distribution node: center point + 2 symmetric pairs of signal wave arcs
      ctx.lineWidth = lw;
      ctx.strokeStyle = ink;
      ctx.beginPath();
      ctx.arc(0, 0, 4.3 * u, -0.74, 0.74);
      ctx.stroke();
      ctx.beginPath();
      ctx.arc(0, 0, 4.3 * u, Math.PI - 0.74, Math.PI + 0.74);
      ctx.stroke();

      ctx.strokeStyle = accent;
      ctx.beginPath();
      ctx.arc(0, 0, 7.3 * u, -0.8, 0.8);
      ctx.stroke();
      ctx.beginPath();
      ctx.arc(0, 0, 7.3 * u, Math.PI - 0.8, Math.PI + 0.8);
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(0, 0, 1.65 * u, 0, Math.PI * 2);
      ctx.fillStyle = accent;
      ctx.fill();
      break;
    }

    case 'gateway': {
      // Architectural PHI shield outline + inner lock glyph
      ctx.beginPath();
      ctx.moveTo(0, -7.5 * u);
      ctx.lineTo(6.0 * u, -4.9 * u);
      ctx.lineTo(6.0 * u, 0.3 * u);
      ctx.quadraticCurveTo(6.0 * u, 5.0 * u, 0, 7.6 * u);
      ctx.quadraticCurveTo(-6.0 * u, 5.0 * u, -6.0 * u, 0.3 * u);
      ctx.lineTo(-6.0 * u, -4.9 * u);
      ctx.closePath();
      const blockPulse = !isDown && blockedCount > 0 && Math.sin(wallTime * 7) > 0.35;
      ctx.fillStyle = hexWithAlpha(rawAccent, blockPulse ? 0.26 : 0.09);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(0, -1.2 * u, 1.35 * u, 0, Math.PI * 2);
      ctx.strokeStyle = ink;
      ctx.lineWidth = thinLw;
      ctx.stroke();
      ctx.beginPath();
      ctx.moveTo(0, 0.3 * u);
      ctx.lineTo(0, 3.0 * u);
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.stroke();
      break;
    }

    case 'load_balancer': {
      // Bezier fan-out split flow: 1 left entry -> 3 clean right endpoints
      ctx.strokeStyle = hexWithAlpha(primaryInk, isGhost ? 0.8 : 0.86);
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.moveTo(-5.0 * u, 0);
      ctx.lineTo(4.9 * u, 0);
      ctx.moveTo(-5.0 * u, 0);
      ctx.bezierCurveTo(-0.4 * u, 0, 0.4 * u, -5.4 * u, 4.9 * u, -5.4 * u);
      ctx.moveTo(-5.0 * u, 0);
      ctx.bezierCurveTo(-0.4 * u, 0, 0.4 * u, 5.4 * u, 4.9 * u, 5.4 * u);
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(-6.5 * u, 0, 1.5 * u, 0, Math.PI * 2);
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.stroke();

      const yOuts = [-5.4 * u, 0, 5.4 * u];
      ctx.strokeStyle = accent;
      ctx.fillStyle = hexWithAlpha(rawAccent, 0.22);
      for (let i = 0; i < yOuts.length; i += 1) {
        ctx.beginPath();
        ctx.arc(6.4 * u, yOuts[i], 1.45 * u, 0, Math.PI * 2);
        ctx.fill();
        ctx.stroke();
      }
      break;
    }

    case 'app_server': {
      // Twin stacked Go API server rack modules with subtle status LED & vent line
      const dw = 14.0 * u;
      const dh = 4.6 * u;
      const dr = 1.4 * u;
      const yTop = -5.7 * u;
      const yBot = 1.1 * u;

      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      drawRoundedRectPath(ctx, -dw * 0.5, yTop, dw, dh, dr);
      ctx.stroke();
      drawRoundedRectPath(ctx, -dw * 0.5, yBot, dw, dh, dr);
      ctx.stroke();

      ctx.strokeStyle = hexWithAlpha(primaryInk, 0.42);
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.moveTo(1.1 * u, yTop + dh * 0.5);
      ctx.lineTo(4.4 * u, yTop + dh * 0.5);
      ctx.moveTo(1.1 * u, yBot + dh * 0.5);
      ctx.lineTo(4.4 * u, yBot + dh * 0.5);
      ctx.stroke();

      ctx.fillStyle = accent;
      ctx.beginPath();
      ctx.arc(-4.2 * u, yTop + dh * 0.5, 1.1 * u, 0, Math.PI * 2);
      ctx.arc(-4.2 * u, yBot + dh * 0.5, 1.1 * u, 0, Math.PI * 2);
      ctx.fill();
      break;
    }

    case 'ws_gateway': {
      // Live SSE / bi-directional stream arrows
      const yOff = 3.1 * u;
      const tipX = 6.7 * u;
      const chev = 2.6 * u;

      ctx.lineWidth = lw;
      ctx.strokeStyle = accent;
      ctx.beginPath();
      ctx.moveTo(-tipX, -yOff);
      ctx.lineTo(tipX, -yOff);
      ctx.moveTo(tipX - chev, -yOff - chev);
      ctx.lineTo(tipX, -yOff);
      ctx.lineTo(tipX - chev, -yOff + chev);
      ctx.stroke();

      ctx.strokeStyle = ink;
      ctx.beginPath();
      ctx.moveTo(tipX, yOff);
      ctx.lineTo(-tipX, yOff);
      ctx.moveTo(-tipX + chev, yOff - chev);
      ctx.lineTo(-tipX, yOff);
      ctx.lineTo(-tipX + chev, yOff + chev);
      ctx.stroke();
      break;
    }

    case 'chunker': {
      // Ingestion splitter: batch block -> dashed cut line -> 2x2 golden chunk squares
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      drawRoundedRectPath(ctx, -7.7 * u, -3.1 * u, 5.2 * u, 6.2 * u, 1.2 * u);
      ctx.fillStyle = hexWithAlpha(primaryInk, 0.1);
      ctx.fill();
      ctx.stroke();

      ctx.save();
      ctx.setLineDash([2.0 * u, 1.8 * u]);
      ctx.strokeStyle = accent;
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.moveTo(-0.4 * u, -7.1 * u);
      ctx.lineTo(-0.4 * u, 7.1 * u);
      ctx.stroke();
      ctx.restore();

      const sq = 2.5 * u;
      const xs = [1.8 * u, 5.2 * u];
      const ys = [-3.3 * u, 0.8 * u];
      ctx.strokeStyle = accent;
      ctx.fillStyle = hexWithAlpha(rawAccent, 0.24);
      ctx.lineWidth = thinLw;
      for (let ix = 0; ix < 2; ix += 1) {
        for (let iy = 0; iy < 2; iy += 1) {
          drawRoundedRectPath(ctx, xs[ix], ys[iy], sq, sq, 0.65 * u);
          ctx.fill();
          ctx.stroke();
        }
      }
      break;
    }

    case 'transcoder': {
      // Vitality & lab recompute worker: crisp clinical frame + centered compute play chevron
      drawRoundedRectPath(ctx, -7.4 * u, -5.4 * u, 14.8 * u, 10.8 * u, 2.2 * u);
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.stroke();

      ctx.beginPath();
      ctx.moveTo(-1.8 * u, -2.9 * u);
      ctx.lineTo(3.4 * u, 0);
      ctx.lineTo(-1.8 * u, 2.9 * u);
      ctx.closePath();
      ctx.fillStyle = hexWithAlpha(rawAccent, 0.24);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();
      break;
    }

    case 'fanout_worker': {
      // HITL & Moments broadcast hub: left origin node -> 3 radial beams -> 3 recipient circles
      const hubX = -5.3 * u;
      const endpoints: Array<[number, number]> = [
        [5.5 * u, -5.4 * u],
        [6.2 * u, 0],
        [5.5 * u, 5.4 * u],
      ];

      ctx.strokeStyle = hexWithAlpha(primaryInk, 0.78);
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      for (let i = 0; i < endpoints.length; i += 1) {
        const [ex, ey] = endpoints[i];
        const dx = ex - hubX;
        const dy = ey;
        const len = Math.max(0.001, Math.hypot(dx, dy));
        const ux = dx / len;
        const uy = dy / len;
        ctx.moveTo(hubX + ux * 2.2 * u, uy * 2.2 * u);
        ctx.lineTo(ex - ux * 1.8 * u, ey - uy * 1.8 * u);
      }
      ctx.stroke();

      ctx.beginPath();
      ctx.arc(hubX, 0, 2.1 * u, 0, Math.PI * 2);
      ctx.fillStyle = hexWithAlpha(rawAccent, 0.25);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();

      ctx.strokeStyle = ink;
      ctx.lineWidth = thinLw;
      for (let i = 0; i < endpoints.length; i += 1) {
        const [ex, ey] = endpoints[i];
        ctx.beginPath();
        ctx.arc(ex, ey, 1.55 * u, 0, Math.PI * 2);
        ctx.fillStyle = palette.chipBase;
        ctx.fill();
        ctx.stroke();
      }
      break;
    }

    case 'queue': {
      // Durable job queue: parallel rails + 4 vertical message pills illuminating with queue depth
      const railHalfW = 7.5 * u;
      const railY = 5.3 * u;
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.moveTo(-railHalfW, -railY);
      ctx.lineTo(railHalfW, -railY);
      ctx.moveTo(-railHalfW, railY);
      ctx.lineTo(railHalfW, railY);
      ctx.stroke();

      const slots = 4;
      const pillW = 2.15 * u;
      const pillH = 6.4 * u;
      const gap = 1.45 * u;
      const totalW = slots * pillW + (slots - 1) * gap;
      const startX = -totalW * 0.5;
      const filled = isDown
        ? 0
        : queueRatio > 0.01
          ? Math.max(1, Math.min(slots, Math.ceil(queueRatio * slots)))
          : isGhost
            ? 2
            : 1;

      for (let i = 0; i < slots; i += 1) {
        const px = startX + i * (pillW + gap);
        const isActive = i < filled;
        drawRoundedRectPath(ctx, px, -pillH * 0.5, pillW, pillH, 0.95 * u);
        ctx.fillStyle = isActive ? hexWithAlpha(rawAccent, 0.34) : palette.queueSlotFill;
        ctx.fill();
        ctx.strokeStyle = isActive ? accent : hexWithAlpha(accent, 0.55);
        ctx.lineWidth = thinLw;
        ctx.stroke();
      }
      break;
    }

    case 'cache': {
      // Valkey / Redis lightning bolt
      ctx.beginPath();
      ctx.moveTo(1.2 * u, -7.5 * u);
      ctx.lineTo(-5.6 * u, 0.7 * u);
      ctx.lineTo(-0.3 * u, 0.7 * u);
      ctx.lineTo(-1.3 * u, 7.5 * u);
      ctx.lineTo(5.6 * u, -0.7 * u);
      ctx.lineTo(0.3 * u, -0.7 * u);
      ctx.closePath();
      ctx.fillStyle = isDown ? palette.cacheBoltFillDown : hexWithAlpha(rawAccent, 0.16);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();
      break;
    }

    case 'sql_db': {
      // PostgreSQL 16 3-tier database cylinder
      const rx = 6.0 * u;
      const ry = 2.05 * u;
      const topY = -5.0 * u;
      const midY = 0.1 * u;
      const botY = 5.0 * u;

      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.moveTo(-rx, topY);
      ctx.lineTo(-rx, botY);
      ctx.ellipse(0, botY, rx, ry, 0, Math.PI, 0, true);
      ctx.lineTo(rx, topY);
      ctx.stroke();

      ctx.strokeStyle = hexWithAlpha(rawAccent, isDown ? 0.5 : 0.85);
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.ellipse(0, midY, rx, ry, 0, 0, Math.PI, false);
      ctx.stroke();

      ctx.beginPath();
      ctx.ellipse(0, topY, rx, ry, 0, 0, Math.PI * 2);
      ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.08 : 0.18);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();
      break;
    }

    case 'read_replica': {
      // Muted primary cylinder behind bright twin replica cylinder + curved sync arrow
      const backCx = -3.0 * u;
      const backRx = 3.8 * u;
      const backRy = 1.35 * u;
      const backTop = -5.2 * u;
      const backBot = 1.3 * u;

      ctx.strokeStyle = isDown ? palette.iconMutedDown : palette.iconMuted;
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.moveTo(backCx - backRx, backTop);
      ctx.lineTo(backCx - backRx, backBot);
      ctx.ellipse(backCx, backBot, backRx, backRy, 0, Math.PI, 0, true);
      ctx.lineTo(backCx + backRx, backTop);
      ctx.stroke();
      ctx.beginPath();
      ctx.ellipse(backCx, backTop, backRx, backRy, 0, 0, Math.PI * 2);
      ctx.stroke();

      const fgCx = 2.5 * u;
      const fgRx = 4.1 * u;
      const fgRy = 1.45 * u;
      const fgTop = -1.2 * u;
      const fgBot = 5.3 * u;

      ctx.beginPath();
      ctx.moveTo(fgCx - fgRx, fgTop);
      ctx.lineTo(fgCx - fgRx, fgBot);
      ctx.ellipse(fgCx, fgBot, fgRx, fgRy, 0, Math.PI, 0, true);
      ctx.lineTo(fgCx + fgRx, fgTop);
      ctx.closePath();
      ctx.fillStyle = palette.chipTop;
      ctx.fill();

      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.moveTo(fgCx - fgRx, fgTop);
      ctx.lineTo(fgCx - fgRx, fgBot);
      ctx.ellipse(fgCx, fgBot, fgRx, fgRy, 0, Math.PI, 0, true);
      ctx.lineTo(fgCx + fgRx, fgTop);
      ctx.stroke();

      ctx.beginPath();
      ctx.ellipse(fgCx, fgTop, fgRx, fgRy, 0, 0, Math.PI * 2);
      ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.08 : 0.16);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();

      ctx.strokeStyle = ink;
      ctx.lineWidth = thinLw;
      ctx.beginPath();
      ctx.moveTo(2.2 * u, -5.5 * u);
      ctx.quadraticCurveTo(5.5 * u, -5.5 * u, 5.5 * u, -3.3 * u);
      ctx.moveTo(4.1 * u, -4.3 * u);
      ctx.lineTo(5.5 * u, -3.1 * u);
      ctx.lineTo(6.8 * u, -4.4 * u);
      ctx.stroke();
      break;
    }

    case 'shard_router': {
      // Partition-key proxy router: stem -> hash diamond -> 3 shard routes
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.moveTo(-7.1 * u, 0);
      ctx.lineTo(-3.5 * u, 0);
      ctx.stroke();

      ctx.beginPath();
      ctx.moveTo(-3.5 * u, 0);
      ctx.lineTo(0, -3.5 * u);
      ctx.lineTo(3.5 * u, 0);
      ctx.lineTo(0, 3.5 * u);
      ctx.closePath();
      ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.08 : 0.18);
      ctx.fill();
      ctx.stroke();

      const branchYs = [-5.0 * u, 0, 5.0 * u];
      for (const by of branchYs) {
        ctx.beginPath();
        ctx.moveTo(3.5 * u, 0);
        ctx.lineTo(6.4 * u, by);
        ctx.strokeStyle = accent;
        ctx.lineWidth = thinLw;
        ctx.stroke();

        ctx.beginPath();
        ctx.arc(6.7 * u, by, 1.15 * u, 0, Math.PI * 2);
        ctx.fillStyle = ink;
        ctx.fill();
      }
      break;
    }

    case 'sharded_db': {
      // 2x2 precision grid of 4 rounded partition shard cells
      const cell = 5.9 * u;
      const rad = 1.45 * u;
      const offsets = [-7.0 * u, 1.1 * u];
      for (let ix = 0; ix < 2; ix += 1) {
        for (let iy = 0; iy < 2; iy += 1) {
          const sx = offsets[ix];
          const sy = offsets[iy];
          drawRoundedRectPath(ctx, sx, sy, cell, cell, rad);
          ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.08 : 0.14);
          ctx.fill();
          ctx.strokeStyle = accent;
          ctx.lineWidth = lw;
          ctx.stroke();

          ctx.beginPath();
          ctx.arc(sx + cell * 0.5, sy + cell * 0.5, 0.9 * u, 0, Math.PI * 2);
          ctx.fillStyle = ink;
          ctx.fill();
        }
      }
      break;
    }

    case 'object_storage': {
      // Clinical archive vault: stacked lid + vault body + handle bar
      drawRoundedRectPath(ctx, -7.4 * u, -6.1 * u, 14.8 * u, 3.5 * u, 1.1 * u);
      ctx.fillStyle = hexWithAlpha(rawAccent, isDown ? 0.06 : 0.14);
      ctx.fill();
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();

      drawRoundedRectPath(ctx, -6.0 * u, -2.6 * u, 12.0 * u, 8.7 * u, 1.3 * u);
      ctx.strokeStyle = ink;
      ctx.lineWidth = lw;
      ctx.stroke();

      ctx.beginPath();
      ctx.moveTo(-2.3 * u, 1.3 * u);
      ctx.lineTo(2.3 * u, 1.3 * u);
      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.stroke();
      break;
    }

    case 'monitor': {
      // Watchdog & Telemetry: oscilloscope ECG pulse inside hairline clinical frame
      drawRoundedRectPath(ctx, -7.5 * u, -6.0 * u, 15.0 * u, 12.0 * u, 2.0 * u);
      ctx.strokeStyle = hexWithAlpha(primaryInk, 0.36);
      ctx.lineWidth = thinLw;
      ctx.stroke();

      ctx.strokeStyle = accent;
      ctx.lineWidth = lw;
      ctx.beginPath();
      ctx.moveTo(-5.7 * u, 0.5 * u);
      ctx.lineTo(-3.0 * u, 0.5 * u);
      ctx.lineTo(-1.5 * u, -3.8 * u);
      ctx.lineTo(1.1 * u, 3.9 * u);
      ctx.lineTo(2.8 * u, -0.9 * u);
      ctx.lineTo(4.2 * u, 0.5 * u);
      ctx.lineTo(5.7 * u, 0.5 * u);
      ctx.stroke();

      if (!isDown) {
        ctx.beginPath();
        ctx.arc(5.7 * u, 0.5 * u, 1.05 * u, 0, Math.PI * 2);
        ctx.fillStyle = ink;
        ctx.fill();
      }
      break;
    }
  }

  ctx.restore();
}

export function renderTileFace(
  ctx: CanvasRenderingContext2D,
  kind: NodeKind,
  centerX: number,
  centerY: number,
  zoom: number,
  wallTime: number,
  palette: CanvasThemePalette,
  catalog: NodeCatalogEntry | undefined,
  node?: CityNode,
): void {
  const down = node?.status === 'down' || node?.status === 'degraded';
  const compact = zoom < 0.54;
  const lines = compact ? [COMPACT_NODE_LABELS[kind]] : TILE_TWO_LINE_LABELS[kind];
  const iconRadius = (compact ? 17.5 : 14) * zoom;
  const iconY = centerY - (compact ? 12 : 17.5) * zoom;
  const maxQueue = catalog?.maxQueue ?? 100;
  const queueRatio = node && maxQueue > 0 ? Math.min(1, node.queueDepth / maxQueue) : 0;
  const accentColor = resolveNodeAccentColor(
    catalog?.accentToken,
    catalog?.category ?? 'compute',
    palette.mode,
  );

  ctx.save();
  renderMachineIcon(
    ctx,
    kind,
    centerX,
    iconY,
    iconRadius,
    palette,
    accentColor,
    queueRatio,
    node?.blockedCount ?? 0,
    down,
    wallTime,
    !node,
  );

  ctx.textBaseline = 'middle';
  ctx.textAlign = 'center';
  const fontSize = compact ? (lines[0].length > 5 ? 13.5 : 15.5) : 10.5;
  ctx.font = `700 ${fontSize * zoom}px ${CANVAS_FONTS.ui}`;
  ctx.fillStyle = down ? palette.downIconInk : palette.iconInk;

  const firstY = compact ? 17 : lines.length === 1 ? 14 : 9.5;
  const lineStep = 12.2;
  for (let i = 0; i < lines.length; i += 1) {
    ctx.fillText(
      lines[i],
      centerX,
      centerY + (firstY + i * lineStep) * zoom,
      (NODE_W - 12) * zoom,
    );
  }
  ctx.restore();
}

export function renderMachineTile(
  ctx: CanvasRenderingContext2D,
  kind: NodeKind,
  centerX: number,
  centerY: number,
  zoom: number,
  wallTime: number,
  palette: CanvasThemePalette,
  catalog: NodeCatalogEntry | undefined,
  outline: string | undefined,
  node?: CityNode,
): void {
  const down = node?.status === 'down' || node?.status === 'degraded';
  const repairing = node?.status === 'repairing';
  const category = catalog?.category ?? 'compute';
  const isSource = Boolean(catalog?.isSource || kind === 'internet' || kind === 'celebrity_source');
  const accent = down ? palette.danger : resolveNodeAccentColor(catalog?.accentToken, category, palette.mode);

  const width = NODE_W * zoom;
  const height = NODE_H * zoom;
  const left = centerX - width * 0.5;
  const top = centerY - height * 0.5;
  const radius = 10 * zoom;

  ctx.save();
  // Quiet grounded elevation shadow
  drawRoundedRectPath(ctx, left, top + 2.5 * zoom, width, height, radius);
  ctx.fillStyle = palette.chipShadow;
  ctx.fill();

  // Tile surface
  drawRoundedRectPath(ctx, left, top, width, height, radius);
  ctx.fillStyle = down ? palette.downTop : isSource ? palette.sourceTop : palette.chipTop;
  ctx.fill();

  // Clipped top architectural category strip (3.5px editorial identity band)
  ctx.save();
  drawRoundedRectPath(ctx, left, top, width, height, radius);
  ctx.clip();
  ctx.fillStyle = hexWithAlpha(accent, down ? 0.72 : palette.isLight ? 0.85 : 0.82);
  ctx.fillRect(left, top, width, Math.max(2, 3.5 * zoom));

  // Whisper-subtle editorial top wash
  const wash = ctx.createLinearGradient(0, top, 0, centerY + 6 * zoom);
  wash.addColorStop(0, hexWithAlpha(accent, palette.isLight ? 0.06 : 0.09));
  wash.addColorStop(1, hexWithAlpha(accent, 0));
  ctx.fillStyle = wash;
  ctx.fillRect(left, top, width, height);
  ctx.restore();

  // Hairline perimeter border
  drawRoundedRectPath(ctx, left, top, width, height, radius);
  ctx.strokeStyle = outline ?? (down ? palette.danger : palette.chipBorder);
  ctx.lineWidth = Math.max(1, (outline ? 2.2 : 1.1) * zoom);
  ctx.stroke();

  renderTileFace(ctx, kind, centerX, centerY, zoom, wallTime, palette, catalog, node);

  if (node && !isSource) {
    // Upgraded level micro-badge (L2 / L3) — strict Onora gold + deep forest ink
    if (zoom >= 0.44 && node.tier > 1) {
      const badgeText = `L${node.tier}`;
      const badgeW = 19 * zoom;
      const badgeH = 12.5 * zoom;
      const bx = left + width - badgeW - 4.5 * zoom;
      const by = top + 6 * zoom;
      drawRoundedRectPath(ctx, bx, by, badgeW, badgeH, 3.5 * zoom);
      ctx.fillStyle = palette.gold;
      ctx.fill();
      ctx.font = `700 ${8 * zoom}px ${CANVAS_FONTS.mono}`;
      ctx.fillStyle = palette.goldOnSolid;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(badgeText, bx + badgeW * 0.5, by + badgeH * 0.5 + 0.3 * zoom);
    }

    // Storage engine micro-badge (LSM / B-T) on SQL & Sharded DBs
    if (zoom >= 0.5 && (kind === 'sql_db' || kind === 'sharded_db')) {
      const engine = node.config.storageEngine ?? (kind === 'sql_db' ? 'b-tree' : 'lsm-tree');
      const engineTag = engine === 'lsm-tree' ? 'LSM' : 'B-T';
      const tagColor = engine === 'lsm-tree' ? palette.info : accent;
      const tagW = 22 * zoom;
      const tagH = 12 * zoom;
      const tx = left + 4.5 * zoom;
      const ty = top + 6 * zoom;
      drawRoundedRectPath(ctx, tx, ty, tagW, tagH, 3.5 * zoom);
      ctx.fillStyle = hexWithAlpha(tagColor, palette.isLight ? 0.14 : 0.22);
      ctx.fill();
      ctx.strokeStyle = hexWithAlpha(tagColor, 0.52);
      ctx.lineWidth = Math.max(0.75, 0.85 * zoom);
      ctx.stroke();
      ctx.font = `600 ${7.2 * zoom}px ${CANVAS_FONTS.mono}`;
      ctx.fillStyle = palette.iconInk;
      ctx.textAlign = 'center';
      ctx.textBaseline = 'middle';
      ctx.fillText(engineTag, tx + tagW * 0.5, ty + tagH * 0.5 + 0.3 * zoom);
    }

    // Bottom hairline utilization / repair progress bar
    const ratio = down ? 1 : repairing ? node.repairProgress : node.loadRatio;
    const barWidth = 50 * zoom;
    const barTop = top + height - 7 * zoom;
    ctx.lineCap = 'round';
    ctx.lineWidth = Math.max(1.2, 2.8 * zoom);
    ctx.beginPath();
    ctx.moveTo(centerX - barWidth * 0.5, barTop);
    ctx.lineTo(centerX + barWidth * 0.5, barTop);
    ctx.strokeStyle = palette.track;
    ctx.stroke();

    if (ratio > 0) {
      ctx.beginPath();
      ctx.moveTo(centerX - barWidth * 0.5, barTop);
      ctx.lineTo(centerX + (Math.min(1, ratio) - 0.5) * barWidth, barTop);
      ctx.strokeStyle = down
        ? palette.danger
        : repairing
          ? palette.success
          : ratio < 0.65
            ? accent
            : getTrafficLoadColor(ratio, palette);
      ctx.stroke();
    }
  }

  ctx.restore();
}
