import { describe, expect, it } from 'vitest';
import {
  MAX_ZOOM,
  MIN_ZOOM,
  TILE_SIZE,
  clampGrid,
  computeAutoFitCamera,
  computeSmartFitCamera,
  gridToScreen,
  isBulkTopologySwap,
  isInsideGrid,
  preserveCameraOnContainerResize,
  screenToGrid,
  screenToTile,
  zoomCameraAround,
} from './boardMath';

describe('boardMath', () => {
  it('round-trips gridToScreen and screenToGrid accurately', () => {
    const originX = 120;
    const originY = 74;
    const zoom = 0.85;

    const screen = gridToScreen(7, 4, 0, originX, originY, zoom);
    expect(screen.x).toBeCloseTo(originX + 7.5 * TILE_SIZE * zoom, 5);
    expect(screen.y).toBeCloseTo(originY + 4.5 * TILE_SIZE * zoom, 5);

    const grid = screenToGrid(screen.x, screen.y, originX, originY, zoom);
    expect(grid.gx).toBeCloseTo(7, 5);
    expect(grid.gy).toBeCloseTo(4, 5);
  });

  it('maps screen coordinates to enclosing integer tiles via screenToTile', () => {
    const originX = 50;
    const originY = 40;
    const zoom = 1;

    expect(screenToTile(50 + 10, 40 + 10, originX, originY, zoom)).toEqual({ gx: 0, gy: 0 });
    expect(screenToTile(50 + TILE_SIZE + 5, 40 + TILE_SIZE * 2 + 12, originX, originY, zoom)).toEqual({
      gx: 1,
      gy: 2,
    });
    expect(screenToTile(49, 39, originX, originY, zoom)).toEqual({ gx: -1, gy: -1 });
  });

  it('clamps coordinates and checks grid boundaries', () => {
    expect(clampGrid(-3, 25, 24, 12)).toEqual({ gx: 0, gy: 11 });
    expect(clampGrid(5.4, 6.6, 24, 12)).toEqual({ gx: 5, gy: 7 });

    expect(isInsideGrid(0, 0, 50, 20)).toBe(true);
    expect(isInsideGrid(49, 19, 50, 20)).toBe(true);
    expect(isInsideGrid(50, 19, 50, 20)).toBe(false);
    expect(isInsideGrid(-1, 0, 50, 20)).toBe(false);
  });

  it('keeps the cursor world coordinate pinned during cursor-anchored zoom', () => {
    const cam = { originX: 100, originY: 80, zoom: 1.0 };
    const anchorX = 420;
    const anchorY = 260;

    const worldBefore = screenToGrid(anchorX, anchorY, cam.originX, cam.originY, cam.zoom);
    const zoomedIn = zoomCameraAround(cam, 1.5, anchorX, anchorY);
    expect(zoomedIn.zoom).toBeCloseTo(1.5, 5);

    const worldAfter = screenToGrid(
      anchorX,
      anchorY,
      zoomedIn.originX,
      zoomedIn.originY,
      zoomedIn.zoom,
    );
    expect(worldAfter.gx).toBeCloseTo(worldBefore.gx, 5);
    expect(worldAfter.gy).toBeCloseTo(worldBefore.gy, 5);

    // Clamps strictly to [MIN_ZOOM, MAX_ZOOM]
    expect(zoomCameraAround(cam, 0.01, anchorX, anchorY).zoom).toBe(MIN_ZOOM);
    expect(zoomCameraAround(cam, 10, anchorX, anchorY).zoom).toBe(MAX_ZOOM);
  });

  it('computes sensible auto-fit and smart-fit cameras for large drafting boards', () => {
    const auto = computeAutoFitCamera(50, 20, 1280, 760);
    expect(auto.zoom).toBeGreaterThanOrEqual(0.22);
    expect(auto.zoom).toBeLessThanOrEqual(1.28);

    const smart = computeSmartFitCamera(
      100,
      40,
      [
        { gridX: 2, gridY: 3 },
        { gridX: 8, gridY: 5 },
      ],
      1280,
      760,
    );
    // Smart fit zooms closer onto placed architecture than full 100x40 auto-fit
    const fullMega = computeAutoFitCamera(100, 40, 1280, 760);
    expect(smart.zoom).toBeGreaterThan(fullMega.zoom);

    const nodeScreen = gridToScreen(5, 4, 0, smart.originX, smart.originY, smart.zoom);
    expect(nodeScreen.x).toBeGreaterThan(0);
    expect(nodeScreen.x).toBeLessThan(1280);
    expect(nodeScreen.y).toBeGreaterThan(0);
    expect(nodeScreen.y).toBeLessThan(760);
  });

  it('preserves visual pixel position of every tile on container resize', () => {
    const cam = { originX: 140, originY: 96, zoom: 0.9 };
    const prevOffset = { left: 320, top: 54 };
    const nextOffset = { left: 0, top: 54 };

    const tileBefore = gridToScreen(4, 3, 0, cam.originX, cam.originY, cam.zoom);
    const viewportBeforeX = prevOffset.left + tileBefore.x;

    const locked = preserveCameraOnContainerResize(cam, prevOffset, nextOffset);
    expect(locked.zoom).toBe(cam.zoom);

    const tileAfter = gridToScreen(4, 3, 0, locked.originX, locked.originY, locked.zoom);
    const viewportAfterX = nextOffset.left + tileAfter.x;
    expect(viewportAfterX).toBeCloseTo(viewportBeforeX, 5);
  });

  it('detects bulk topology swaps while ignoring single-node edits and telemetry ticks', () => {
    const starter = new Map<string, string>([['l1-net', '3,9']]);
    const afterPlaceOne = new Map<string, string>([
      ['l1-net', '3,9'],
      ['node-2', '8,9'],
    ]);
    const afterMoveOne = new Map<string, string>([
      ['l1-net', '3,9'],
      ['node-2', '9,9'],
    ]);
    const l1Solution = new Map<string, string>([
      ['l1-net', '3,9'],
      ['l1-app', '11,9'],
      ['l1-db', '19,9'],
    ]);

    // Single-node edits and unchanged frames do NOT trigger refit
    expect(isBulkTopologySwap(starter, starter)).toBe(false);
    expect(isBulkTopologySwap(starter, afterPlaceOne)).toBe(false);
    expect(isBulkTopologySwap(afterPlaceOne, afterMoveOne)).toBe(false);
    expect(isBulkTopologySwap(afterMoveOne, starter)).toBe(false);

    // Bulk solution load (1 -> 3), return to practice (3 -> 1), and snapshot swap trigger refit
    expect(isBulkTopologySwap(starter, l1Solution)).toBe(true);
    expect(isBulkTopologySwap(l1Solution, starter)).toBe(true);
    expect(isBulkTopologySwap(afterPlaceOne, l1Solution)).toBe(true);
  });
});
