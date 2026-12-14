import type { CityNode } from '../types/game';
import { clampGrid, isInsideGrid, screenToTile } from './boardMath';

export interface GridBoundsLike {
  gridCols: number;
  gridRows: number;
}

export interface CanvasRectLike {
  left: number;
  top: number;
  width: number;
  height: number;
}

export interface CameraLike {
  originX: number;
  originY: number;
  zoom: number;
}

export type DockDragIntent = 'pending' | 'drag' | 'scroll';

/**
 * Checks whether a component can be placed at integer tile (gridX, gridY) within
 * [0, gridCols) x [0, gridRows), optionally ignoring one node ID (e.g. during move).
 */
export function canPlaceNodeAt(
  nodes: readonly Pick<CityNode, 'id' | 'gridX' | 'gridY'>[],
  gridCols: number,
  gridRows: number,
  gridX: number,
  gridY: number,
  ignoreNodeId?: string,
): boolean {
  if (!Number.isInteger(gridX) || !Number.isInteger(gridY)) {
    return false;
  }
  if (!isInsideGrid(gridX, gridY, gridCols, gridRows)) {
    return false;
  }
  return !nodes.some(
    (node) => node.id !== ignoreNodeId && node.gridX === gridX && node.gridY === gridY,
  );
}

/**
 * Checks whether an existing node `id` can move onto empty integer tile (gridX, gridY).
 */
export function canMoveBuilding(
  nodes: readonly Pick<CityNode, 'id' | 'gridX' | 'gridY'>[],
  board: GridBoundsLike,
  id: string,
  gridX: number,
  gridY: number,
): boolean {
  return (
    Number.isInteger(gridX) &&
    Number.isInteger(gridY) &&
    isInsideGrid(gridX, gridY, board.gridCols, board.gridRows) &&
    nodes.some((node) => node.id === id) &&
    !nodes.some((node) => node.gridX === gridX && node.gridY === gridY)
  );
}

/**
 * Finds the nearest unoccupied tile to (preferredX, preferredY) inside [0, gridCols) x [0, gridRows)
 * using expanding Chebyshev rings (preferring slight rightward/centered offset when tied).
 * Returns null only if every tile on the board is occupied.
 */
export function findEmptyTileNear(
  nodes: readonly Pick<CityNode, 'gridX' | 'gridY'>[],
  gridCols: number,
  gridRows: number,
  preferredX?: number,
  preferredY?: number,
): { gridX: number; gridY: number } | null {
  if (gridCols <= 0 || gridRows <= 0) {
    return null;
  }

  const occupied = new Set<string>();
  for (let i = 0; i < nodes.length; i += 1) {
    occupied.add(`${nodes[i].gridX},${nodes[i].gridY}`);
  }

  const startX =
    preferredX !== undefined && Number.isFinite(preferredX)
      ? preferredX
      : Math.floor(gridCols / 2);
  const startY =
    preferredY !== undefined && Number.isFinite(preferredY)
      ? preferredY
      : Math.floor(gridRows / 2);
  const anchor = clampGrid(startX, startY, gridCols, gridRows);

  if (!occupied.has(`${anchor.gx},${anchor.gy}`)) {
    return { gridX: anchor.gx, gridY: anchor.gy };
  }

  const maxRadius = Math.max(
    anchor.gx,
    gridCols - 1 - anchor.gx,
    anchor.gy,
    gridRows - 1 - anchor.gy,
  );

  for (let radius = 1; radius <= maxRadius; radius += 1) {
    let best: { gridX: number; gridY: number; distSq: number } | null = null;

    const minX = Math.max(0, anchor.gx - radius);
    const maxX = Math.min(gridCols - 1, anchor.gx + radius);
    const minY = Math.max(0, anchor.gy - radius);
    const maxY = Math.min(gridRows - 1, anchor.gy + radius);

    for (let y = minY; y <= maxY; y += 1) {
      for (let x = minX; x <= maxX; x += 1) {
        if (
          Math.abs(x - anchor.gx) !== radius &&
          Math.abs(y - anchor.gy) !== radius
        ) {
          continue;
        }
        if (occupied.has(`${x},${y}`)) {
          continue;
        }
        const dx = x - anchor.gx;
        const dy = y - anchor.gy;
        const distSq = dx * dx + dy * dy;
        if (!best || distSq < best.distSq) {
          best = { gridX: x, gridY: y, distSq };
        }
      }
    }

    if (best) {
      return { gridX: best.gridX, gridY: best.gridY };
    }
  }

  return null;
}

/**
 * Converts viewport pointer coordinates into a valid board tile if inside the canvas rect.
 */
export function resolveCanvasDropTile(
  clientX: number,
  clientY: number,
  canvasRect: CanvasRectLike,
  camera: CameraLike,
  board: GridBoundsLike,
): { gx: number; gy: number } | null {
  if (
    canvasRect.width <= 0 ||
    canvasRect.height <= 0 ||
    clientX < canvasRect.left ||
    clientX > canvasRect.left + canvasRect.width ||
    clientY < canvasRect.top ||
    clientY > canvasRect.top + canvasRect.height
  ) {
    return null;
  }

  const sx = clientX - canvasRect.left;
  const sy = clientY - canvasRect.top;
  const tile = screenToTile(sx, sy, camera.originX, camera.originY, camera.zoom);
  return isInsideGrid(tile.gx, tile.gy, board.gridCols, board.gridRows) ? tile : null;
}

/**
 * Classifies pointer movement from BuildDock as vertical drag-to-board vs horizontal dock scroll.
 */
export function classifyDockDragIntent(
  pointerType: string,
  dx: number,
  dy: number,
  clientY: number,
  dockTop: number,
): DockDragIntent {
  if (pointerType === 'touch') {
    if (clientY < dockTop - 4 || (dy <= -10 && Math.abs(dy) >= Math.abs(dx) * 0.85)) {
      return 'drag';
    }
    if (Math.abs(dx) >= 10 && Math.abs(dx) > Math.abs(dy) * 1.25) {
      return 'scroll';
    }
    return 'pending';
  }
  return Math.hypot(dx, dy) >= 6 ? 'drag' : 'pending';
}
