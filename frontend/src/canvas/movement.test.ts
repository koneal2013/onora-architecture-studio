import { describe, expect, it } from 'vitest';
import { TILE_SIZE } from './boardMath';
import {
  canMoveBuilding,
  canPlaceNodeAt,
  classifyDockDragIntent,
  findEmptyTileNear,
  resolveCanvasDropTile,
} from './movement';

describe('movement helpers', () => {
  const nodes = [
    { id: 'n1', gridX: 2, gridY: 2 },
    { id: 'n2', gridX: 3, gridY: 2 },
  ];

  it('validates tile placement with bounds, integer checks, and occupancy', () => {
    expect(canPlaceNodeAt(nodes, 10, 10, 4, 2)).toBe(true);
    expect(canPlaceNodeAt(nodes, 10, 10, 2, 2)).toBe(false);
    expect(canPlaceNodeAt(nodes, 10, 10, 2, 2, 'n1')).toBe(true);
    expect(canPlaceNodeAt(nodes, 10, 10, -1, 0)).toBe(false);
    expect(canPlaceNodeAt(nodes, 10, 10, 10, 0)).toBe(false);
    expect(canPlaceNodeAt(nodes, 10, 10, 1.5, 2)).toBe(false);
  });

  it('validates moving an existing building onto an empty tile', () => {
    const board = { gridCols: 10, gridRows: 10 };
    expect(canMoveBuilding(nodes, board, 'n1', 5, 5)).toBe(true);
    expect(canMoveBuilding(nodes, board, 'n1', 3, 2)).toBe(false);
    expect(canMoveBuilding(nodes, board, 'missing', 5, 5)).toBe(false);
    expect(canMoveBuilding(nodes, board, 'n1', 12, 5)).toBe(false);
  });

  it('finds the closest empty tile near a preferred coordinate', () => {
    expect(findEmptyTileNear(nodes, 10, 10, 5, 5)).toEqual({ gridX: 5, gridY: 5 });

    const nearOccupied = findEmptyTileNear(nodes, 10, 10, 2, 2);
    expect(nearOccupied).not.toBeNull();
    expect(nearOccupied).not.toEqual({ gridX: 2, gridY: 2 });
    expect(nearOccupied).not.toEqual({ gridX: 3, gridY: 2 });
    const dist = Math.hypot(nearOccupied!.gridX - 2, nearOccupied!.gridY - 2);
    expect(dist).toBe(1);

    // Full 2x1 board returns null
    const fullNodes = [
      { id: 'a', gridX: 0, gridY: 0 },
      { id: 'b', gridX: 1, gridY: 0 },
    ];
    expect(findEmptyTileNear(fullNodes, 2, 1, 0, 0)).toBeNull();
  });

  it('resolves canvas drop tiles inside bounds and rejects outside coordinates', () => {
    const rect = { left: 100, top: 50, width: 800, height: 500 };
    const camera = { originX: 20, originY: 10, zoom: 1 };
    const board = { gridCols: 10, gridRows: 10 };

    const hit = resolveCanvasDropTile(
      100 + 20 + TILE_SIZE * 2 + 12,
      50 + 10 + TILE_SIZE * 1 + 15,
      rect,
      camera,
      board,
    );
    expect(hit).toEqual({ gx: 2, gy: 1 });

    // Outside canvas rect
    expect(resolveCanvasDropTile(50, 100, rect, camera, board)).toBeNull();
    // Inside canvas rect but outside grid columns
    expect(resolveCanvasDropTile(100 + 5, 50 + 5, rect, camera, board)).toBeNull();
  });

  it('classifies dock drag intent across touch and mouse pointers', () => {
    expect(classifyDockDragIntent('mouse', 2, 2, 500, 520)).toBe('pending');
    expect(classifyDockDragIntent('mouse', 6, 1, 500, 520)).toBe('drag');

    // Touch upward lift triggers drag
    expect(classifyDockDragIntent('touch', 2, -14, 510, 520)).toBe('drag');
    // Touch horizontal swipe triggers dock scroll
    expect(classifyDockDragIntent('touch', 18, -2, 540, 520)).toBe('scroll');
    // Small touch jitter remains pending
    expect(classifyDockDragIntent('touch', 3, -3, 540, 520)).toBe('pending');
  });
});
