import { describe, expect, it } from 'vitest';
import type { SavedMissionDesign, UserProgress } from '../types/game';
import {
  LOCAL_DESIGNS_KEY,
  LOCAL_PROGRESS_KEY,
  clearLocalAppState,
  deleteLocalDesign,
  loadLocalDesigns,
  loadLocalProgress,
  saveLocalDesign,
  saveLocalProgress,
  type StorageLike,
} from './localBackup';

function createMemoryStorage(): StorageLike & { dump: () => Record<string, string> } {
  const store = new Map<string, string>();
  return {
    get length() {
      return store.size;
    },
    key(index: number) {
      return Array.from(store.keys())[index] ?? null;
    },
    getItem(key: string) {
      return store.get(key) ?? null;
    },
    setItem(key: string, value: string) {
      store.set(key, value);
    },
    removeItem(key: string) {
      store.delete(key);
    },
    dump() {
      return Object.fromEntries(store.entries());
    },
  };
}

describe('localBackup', () => {
  const sampleProgress: UserProgress = {
    completedMissionIds: ['L1', 'L2'],
    currentMissionId: 'L3',
    stackProfile: 'onora-lightsail',
    theme: 'light',
    soundEnabled: true,
    gridCols: 50,
    gridRows: 20,
  };

  const sampleDesign: SavedMissionDesign = {
    missionId: 'L1',
    stackProfile: 'onora-lightsail',
    gridCols: 50,
    gridRows: 20,
    nodes: [{ id: 'inet', kind: 'internet', gridX: 2, gridY: 5, locked: true }],
    edges: [],
  };

  it('persists and restores UserProgress using versioned onora.sdg.* keys', () => {
    const storage = createMemoryStorage();
    expect(loadLocalProgress(storage)).toBeNull();

    expect(saveLocalProgress(sampleProgress, storage)).toBe(true);
    expect(storage.getItem(LOCAL_PROGRESS_KEY)).toContain('"version":1');
    expect(loadLocalProgress(storage)).toEqual(sampleProgress);
  });

  it('saves, lists, deletes, and clears SavedMissionDesign records safely', () => {
    const storage = createMemoryStorage();
    expect(loadLocalDesigns(storage)).toEqual({ version: 1, designs: {} });

    expect(saveLocalDesign('L1', sampleDesign, storage)).toBe(true);
    const loaded = loadLocalDesigns(storage);
    expect(Object.keys(loaded.designs)).toEqual(['L1']);
    expect(loaded.designs.L1.nodes).toHaveLength(1);
    expect(loaded.designs.L1.updatedAt).toBeDefined();

    // Deleting the last design removes the storage entry cleanly
    expect(deleteLocalDesign('L1', storage)).toBe(true);
    expect(storage.getItem(LOCAL_DESIGNS_KEY)).toBeNull();
  });

  it('defends against corrupt JSON, invalid progress shapes, and prototype pollution keys', () => {
    const storage = createMemoryStorage();
    storage.setItem(LOCAL_PROGRESS_KEY, '{not-json');
    expect(loadLocalProgress(storage)).toBeNull();

    storage.setItem(
      LOCAL_DESIGNS_KEY,
      '{"version":1,"designs":{"__proto__":{"missionId":"__proto__","nodes":[],"edges":[]},"L2":{"missionId":"L2","nodes":[],"edges":[]}}}',
    );
    const loaded = loadLocalDesigns(storage);
    expect(Object.keys(loaded.designs)).toEqual(['L2']);
    expect(saveLocalDesign('__proto__', sampleDesign, storage)).toBe(false);
  });

  it('clears all onora.sdg.* keys without affecting unrelated app keys', () => {
    const storage = createMemoryStorage();
    saveLocalProgress(sampleProgress, storage);
    saveLocalDesign('L1', sampleDesign, storage);
    storage.setItem('onora.sdg.extra.v1', 'cached');
    storage.setItem('unrelated.key', 'keep');

    expect(clearLocalAppState(storage)).toBe(true);
    expect(storage.dump()).toEqual({ 'unrelated.key': 'keep' });
  });
});
