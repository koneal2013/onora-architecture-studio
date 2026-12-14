export const TILE_SIZE = 104;
export const TILE_W = TILE_SIZE;
export const TILE_H = TILE_SIZE;
export const NODE_W = 88;
export const NODE_H = 84;
export const NODE_HALF_W = NODE_W * 0.5;
export const NODE_HALF_H = NODE_H * 0.5;
export const UNIT_Z = 0;

export const MIN_ZOOM = 0.1;
export const MAX_ZOOM = 2.5;

export interface GridDimensions {
  cols: number;
  rows: number;
}

export const DEFAULT_GRID_SIZE: GridDimensions = { cols: 50, rows: 20 };
export const MIN_GRID_COLS = 14;
export const MAX_GRID_COLS = 120;
export const MIN_GRID_ROWS = 8;
export const MAX_GRID_ROWS = 60;

export const GRID_SIZE_PRESETS: ReadonlyArray<{
  label: string;
  cols: number;
  rows: number;
}> = [
  { label: 'Compact', cols: 24, rows: 12 },
  { label: 'Standard', cols: 50, rows: 20 },
  { label: 'Large', cols: 75, rows: 30 },
  { label: 'Mega', cols: 100, rows: 40 },
];

export interface ScreenPoint {
  x: number;
  y: number;
}

export interface GridPoint {
  gx: number;
  gy: number;
}

export interface CameraTransform {
  originX: number;
  originY: number;
  zoom: number;
}

/**
 * Pure top-down 2D orthogonal X/Y grid projection.
 * Maps tile center (gx, gy) directly onto flat screen coordinates where
 * tile (0, 0) occupies [originX, originX + TILE_SIZE * zoom] x
 * [originY, originY + TILE_SIZE * zoom].
 * The `_gz` parameter is retained for signature compatibility.
 */
export function gridToScreen(
  gx: number,
  gy: number,
  _gz: number,
  originX: number,
  originY: number,
  zoom: number,
): ScreenPoint {
  const step = TILE_SIZE * zoom;
  return {
    x: originX + (gx + 0.5) * step,
    y: originY + (gy + 0.5) * step,
  };
}

/**
 * Exact inverse projection from screen coordinates to continuous 2D grid coordinates,
 * where integer (gx, gy) corresponds to the center of tile (gx, gy).
 */
export function screenToGrid(
  sx: number,
  sy: number,
  originX: number,
  originY: number,
  zoom: number,
): GridPoint {
  const safeZoom = Math.max(zoom, 0.001);
  const step = TILE_SIZE * safeZoom;
  const gx = (sx - originX) / step - 0.5;
  const gy = (sy - originY) / step - 0.5;
  return {
    gx: Object.is(gx, -0) ? 0 : gx,
    gy: Object.is(gy, -0) ? 0 : gy,
  };
}

/**
 * Snaps screen coordinates to the enclosing integer tile index (gx, gy).
 */
export function screenToTile(
  sx: number,
  sy: number,
  originX: number,
  originY: number,
  zoom: number,
): GridPoint {
  const safeZoom = Math.max(zoom, 0.001);
  const step = TILE_SIZE * safeZoom;
  const gx = Math.floor((sx - originX) / step);
  const gy = Math.floor((sy - originY) / step);
  return {
    gx: gx === 0 ? 0 : gx,
    gy: gy === 0 ? 0 : gy,
  };
}

/**
 * Clamps grid coordinates to valid tile indices [0, cols - 1] x [0, rows - 1].
 */
export function clampGrid(
  gx: number,
  gy: number,
  cols: number,
  rows: number,
): GridPoint {
  const maxCol = Math.max(0, cols - 1);
  const maxRow = Math.max(0, rows - 1);
  const clampedX = Math.max(0, Math.min(maxCol, Math.round(gx)));
  const clampedY = Math.max(0, Math.min(maxRow, Math.round(gy)));
  return {
    gx: clampedX === 0 ? 0 : clampedX,
    gy: clampedY === 0 ? 0 : clampedY,
  };
}

/**
 * Checks whether integer tile coordinates lie within [0, cols) x [0, rows).
 */
export function isInsideGrid(
  gx: number,
  gy: number,
  cols: number,
  rows: number,
): boolean {
  return gx >= 0 && gx < cols && gy >= 0 && gy < rows;
}

/**
 * Pure cursor-anchored zoom transform: keeps the grid coordinate under (anchorX, anchorY)
 * pinned to the exact same screen pixel across zoom changes.
 */
export function zoomCameraAround(
  camera: CameraTransform,
  factor: number,
  anchorX: number,
  anchorY: number,
  minZoom = MIN_ZOOM,
  maxZoom = MAX_ZOOM,
): CameraTransform {
  const nextZoom = Math.max(minZoom, Math.min(maxZoom, camera.zoom * factor));
  if (Math.abs(nextZoom - camera.zoom) < 0.0001) {
    return camera;
  }
  const worldBefore = screenToGrid(anchorX, anchorY, camera.originX, camera.originY, camera.zoom);
  const screenAfter = gridToScreen(
    worldBefore.gx,
    worldBefore.gy,
    0,
    camera.originX,
    camera.originY,
    nextZoom,
  );
  return {
    originX: camera.originX + (anchorX - screenAfter.x),
    originY: camera.originY + (anchorY - screenAfter.y),
    zoom: nextZoom,
  };
}

/**
 * Computes a viewport-adaptive auto-fit camera transform that frames the rectangular
 * cols x rows 2D drafting floor cleanly while clearing axis indices, top HUD, and BuildDock.
 */
export function computeAutoFitCamera(
  cols: number,
  rows: number,
  viewportW: number,
  viewportH: number,
  paddingX = 78,
  paddingY = 82,
): CameraTransform {
  const boardW = Math.max(1, cols * TILE_SIZE);
  const boardH = Math.max(1, rows * TILE_SIZE);

  let leftPad: number;
  let rightPad: number;
  let topPad: number;
  let bottomPad: number;

  if (viewportW < 520) {
    leftPad = 30;
    rightPad = 16;
    topPad = viewportH < 660 ? 54 : 64;
    bottomPad = viewportH < 660 ? 104 : 114;
  } else if (viewportW < 960) {
    leftPad = 44;
    rightPad = 32;
    topPad = viewportH < 660 ? 54 : 64;
    bottomPad = 94;
  } else {
    leftPad = Math.max(paddingX, 72);
    rightPad = Math.max(paddingX - 10, 60);
    topPad = Math.max(paddingY, 72);
    bottomPad = Math.max(paddingY + 22, 104);
  }

  const availW = Math.max(120, viewportW - leftPad - rightPad);
  const availH = Math.max(120, viewportH - topPad - bottomPad);

  const zoom = Math.max(
    0.22,
    Math.min(1.28, Math.min(availW / boardW, availH / boardH)),
  );

  const scaledW = boardW * zoom;
  const scaledH = boardH * zoom;

  return {
    originX: leftPad + (availW - scaledW) * 0.5,
    originY: topPad + (availH - scaledH) * 0.5,
    zoom,
  };
}

export interface GridPointLike {
  gridX: number;
  gridY: number;
}

export interface SmartFitOptions {
  minVisibleCols?: number;
  minVisibleRows?: number;
  paddingCols?: number;
  paddingRows?: number;
  paddingX?: number;
  paddingY?: number;
  minZoom?: number;
}

/**
 * Frames the active architecture (placed nodes) comfortably inside a large drafting floor
 * (such as 100x40) instead of zooming out to show thousands of empty squares, while still
 * allowing Fit to zoom smoothly out as a build grows across the board.
 */
export function computeSmartFitCamera(
  cols: number,
  rows: number,
  nodes: readonly GridPointLike[],
  viewportW: number,
  viewportH: number,
  options: SmartFitOptions = {},
): CameraTransform {
  const safeCols = Math.max(1, cols);
  const safeRows = Math.max(1, rows);
  const minVisibleCols = Math.min(safeCols, Math.max(1, options.minVisibleCols ?? 14));
  const minVisibleRows = Math.min(safeRows, Math.max(1, options.minVisibleRows ?? 9));
  const padCols = options.paddingCols ?? 1.5;
  const padRows = options.paddingRows ?? 1.5;
  const paddingX = options.paddingX ?? 78;
  const paddingY = options.paddingY ?? 82;
  const minZoom = options.minZoom ?? MIN_ZOOM;

  let startCol = 0;
  let endCol = minVisibleCols;
  let startRow = 0;
  let endRow = minVisibleRows;

  if (nodes.length > 0) {
    let minX = Number.POSITIVE_INFINITY;
    let maxX = Number.NEGATIVE_INFINITY;
    let minY = Number.POSITIVE_INFINITY;
    let maxY = Number.NEGATIVE_INFINITY;

    for (let i = 0; i < nodes.length; i += 1) {
      const { gridX, gridY } = nodes[i];
      if (gridX < minX) minX = gridX;
      if (gridX > maxX) maxX = gridX;
      if (gridY < minY) minY = gridY;
      if (gridY > maxY) maxY = gridY;
    }

    startCol = Math.max(0, Math.floor(minX - padCols));
    endCol = Math.min(safeCols, Math.ceil(maxX + 1 + padCols));
    startRow = Math.max(0, Math.floor(minY - padRows));
    endRow = Math.min(safeRows, Math.ceil(maxY + 1 + padRows));

    if (endCol - startCol < minVisibleCols) {
      const deficit = minVisibleCols - (endCol - startCol);
      const addLeft = Math.min(startCol, Math.floor(deficit * 0.25));
      startCol -= addLeft;
      endCol = Math.min(safeCols, startCol + minVisibleCols);
      startCol = Math.max(0, endCol - minVisibleCols);
    }

    if (endRow - startRow < minVisibleRows) {
      const deficit = minVisibleRows - (endRow - startRow);
      const addTop = Math.min(startRow, Math.floor(deficit * 0.5));
      startRow -= addTop;
      endRow = Math.min(safeRows, startRow + minVisibleRows);
      startRow = Math.max(0, endRow - minVisibleRows);
    }
  }

  const spanCols = Math.max(1, endCol - startCol);
  const spanRows = Math.max(1, endRow - startRow);
  const spanW = spanCols * TILE_SIZE;
  const spanH = spanRows * TILE_SIZE;

  let leftPad: number;
  let rightPad: number;
  let topPad: number;
  let bottomPad: number;

  if (viewportW < 520) {
    leftPad = 30;
    rightPad = 16;
    topPad = viewportH < 660 ? 54 : 64;
    bottomPad = viewportH < 660 ? 104 : 114;
  } else if (viewportW < 960) {
    leftPad = 44;
    rightPad = 32;
    topPad = viewportH < 660 ? 54 : 64;
    bottomPad = 94;
  } else {
    leftPad = Math.max(paddingX, 72);
    rightPad = Math.max(paddingX - 10, 60);
    topPad = Math.max(paddingY, 72);
    bottomPad = Math.max(paddingY + 22, 104);
  }

  const availW = Math.max(120, viewportW - leftPad - rightPad);
  const availH = Math.max(120, viewportH - topPad - bottomPad);

  const zoom = Math.max(
    minZoom,
    Math.min(1.28, Math.min(availW / spanW, availH / spanH)),
  );

  const scaledSpanW = spanW * zoom;
  const scaledSpanH = spanH * zoom;
  const step = TILE_SIZE * zoom;

  return {
    originX: leftPad + (availW - scaledSpanW) * 0.5 - startCol * step,
    originY: topPad + (availH - scaledSpanH) * 0.5 - startRow * step,
    zoom,
  };
}

/**
 * Detects bulk topology replacements (e.g. Show Solution, Try It Yourself, Reset, Snapshot import)
 * while returning false for single-node user edits (place, move, delete) and steady telemetry ticks.
 */
export function isBulkTopologySwap(
  prevPositions: ReadonlyMap<string, string>,
  nextPositions: ReadonlyMap<string, string>,
): boolean {
  let added = 0;
  let moved = 0;
  for (const [id, pos] of nextPositions) {
    const prevPos = prevPositions.get(id);
    if (prevPos === undefined) {
      added += 1;
    } else if (prevPos !== pos) {
      moved += 1;
    }
  }
  let removed = 0;
  for (const id of prevPositions.keys()) {
    if (!nextPositions.has(id)) {
      removed += 1;
    }
  }
  return added >= 2 || removed >= 2 || moved >= 2 || (added >= 1 && removed >= 1);
}

/**
 * Preserves the user's exact visual viewport placement of every grid tile when the canvas
 * container resizes (e.g. opening/closing the right-side NodeInspector or toggling the left
 * LearningRail). Zoom never changes, and `originX`/`originY` compensate for shifts in the
 * container's top-left viewport offset so tiles stay locked to the same screen pixel.
 */
export function preserveCameraOnContainerResize(
  camera: CameraTransform,
  prevOffset: { left: number; top: number },
  nextOffset: { left: number; top: number },
): CameraTransform {
  return {
    originX: camera.originX - (nextOffset.left - prevOffset.left),
    originY: camera.originY - (nextOffset.top - prevOffset.top),
    zoom: camera.zoom,
  };
}
