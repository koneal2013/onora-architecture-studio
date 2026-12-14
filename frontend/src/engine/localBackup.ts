import type {
  SavedDesignsStore,
  SavedMissionDesign,
  StackProfileId,
  ThemeMode,
  UserProgress,
} from '../types/game';

/**
 * Versioned localStorage offline backup mirror (`onora.sdg.*`).
 * Strictly zero browser cookies: authoritative persistence lives in the Go server's
 * JSON store, and this mirror provides resilient offline caching & instant reload restore.
 */

export const LOCAL_BACKUP_PREFIX = 'onora.sdg.';
export const LOCAL_PROGRESS_KEY = 'onora.sdg.progress.v1';
export const LOCAL_DESIGNS_KEY = 'onora.sdg.designs.v1';
export const LOCAL_BACKUP_SCHEMA_VERSION = 1 as const;

const VALID_STACK_PROFILES: ReadonlySet<string> = new Set<StackProfileId>([
  'onora-lightsail',
  'go-react-std',
  'aws',
  'gcp',
  'k8s-oss',
]);

const VALID_THEMES: ReadonlySet<string> = new Set<ThemeMode>(['light', 'dark']);
const UNSAFE_KEYS: ReadonlySet<string> = new Set(['__proto__', 'constructor', 'prototype']);

export interface StorageLike {
  getItem(key: string): string | null;
  setItem(key: string, value: string): void;
  removeItem(key: string): void;
  readonly length?: number;
  key?(index: number): string | null;
}

interface ProgressEnvelope {
  version: typeof LOCAL_BACKUP_SCHEMA_VERSION;
  progress: UserProgress;
}

function isPlainRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function resolveStorage(storage?: StorageLike | null): StorageLike | null {
  if (storage !== undefined) {
    return storage;
  }
  if (typeof window === 'undefined') {
    return null;
  }
  try {
    return window.localStorage;
  } catch {
    return null;
  }
}

function sanitizeProgress(raw: unknown): UserProgress | null {
  if (!isPlainRecord(raw)) return null;
  if (!Array.isArray(raw.completedMissionIds)) return null;
  if (typeof raw.currentMissionId !== 'string' || raw.currentMissionId.trim().length === 0) {
    return null;
  }
  if (typeof raw.stackProfile !== 'string' || !VALID_STACK_PROFILES.has(raw.stackProfile)) {
    return null;
  }
  if (typeof raw.theme !== 'string' || !VALID_THEMES.has(raw.theme)) {
    return null;
  }
  if (typeof raw.soundEnabled !== 'boolean') return null;
  if (
    typeof raw.gridCols !== 'number' ||
    !Number.isInteger(raw.gridCols) ||
    raw.gridCols < 14 ||
    raw.gridCols > 120
  ) {
    return null;
  }
  if (
    typeof raw.gridRows !== 'number' ||
    !Number.isInteger(raw.gridRows) ||
    raw.gridRows < 8 ||
    raw.gridRows > 60
  ) {
    return null;
  }

  const completed: string[] = [];
  const seen = new Set<string>();
  for (const id of raw.completedMissionIds) {
    if (typeof id === 'string' && id.trim().length > 0 && !seen.has(id)) {
      seen.add(id);
      completed.push(id);
    }
  }

  return {
    completedMissionIds: completed,
    currentMissionId: raw.currentMissionId,
    stackProfile: raw.stackProfile as StackProfileId,
    theme: raw.theme as ThemeMode,
    soundEnabled: raw.soundEnabled,
    gridCols: raw.gridCols,
    gridRows: raw.gridRows,
  };
}

function sanitizeDesign(missionId: string, raw: unknown): SavedMissionDesign | null {
  if (UNSAFE_KEYS.has(missionId) || !isPlainRecord(raw)) return null;
  if (!Array.isArray(raw.nodes) || !Array.isArray(raw.edges)) return null;

  const clean: SavedMissionDesign = {
    missionId: typeof raw.missionId === 'string' && raw.missionId.length > 0 ? raw.missionId : missionId,
    nodes: raw.nodes as SavedMissionDesign['nodes'],
    edges: raw.edges as SavedMissionDesign['edges'],
  };

  if (typeof raw.stackProfile === 'string' && VALID_STACK_PROFILES.has(raw.stackProfile)) {
    clean.stackProfile = raw.stackProfile as StackProfileId;
  }
  if (typeof raw.gridCols === 'number' && Number.isInteger(raw.gridCols) && raw.gridCols >= 14 && raw.gridCols <= 120) {
    clean.gridCols = raw.gridCols;
  }
  if (typeof raw.gridRows === 'number' && Number.isInteger(raw.gridRows) && raw.gridRows >= 8 && raw.gridRows <= 60) {
    clean.gridRows = raw.gridRows;
  }
  if (isPlainRecord(raw.sandboxTraffic)) {
    clean.sandboxTraffic = raw.sandboxTraffic as unknown as SavedMissionDesign['sandboxTraffic'];
  }
  if (typeof raw.updatedAt === 'string') {
    clean.updatedAt = raw.updatedAt;
  }
  return clean;
}

export function loadLocalProgress(storage?: StorageLike | null): UserProgress | null {
  const target = resolveStorage(storage);
  if (!target) return null;

  let raw: string | null;
  try {
    raw = target.getItem(LOCAL_PROGRESS_KEY);
  } catch {
    return null;
  }
  if (!raw) return null;

  try {
    const parsed: unknown = JSON.parse(raw);
    if (isPlainRecord(parsed) && parsed.version === LOCAL_BACKUP_SCHEMA_VERSION) {
      return sanitizeProgress(parsed.progress);
    }
    return sanitizeProgress(parsed);
  } catch {
    return null;
  }
}

export function saveLocalProgress(
  progress: UserProgress,
  storage?: StorageLike | null,
): boolean {
  const target = resolveStorage(storage);
  if (!target) return false;

  const clean = sanitizeProgress(progress);
  if (!clean) return false;

  const envelope: ProgressEnvelope = {
    version: LOCAL_BACKUP_SCHEMA_VERSION,
    progress: clean,
  };
  try {
    target.setItem(LOCAL_PROGRESS_KEY, JSON.stringify(envelope));
    return true;
  } catch {
    return false;
  }
}

export function loadLocalDesigns(storage?: StorageLike | null): SavedDesignsStore {
  const empty: SavedDesignsStore = { version: LOCAL_BACKUP_SCHEMA_VERSION, designs: {} };
  const target = resolveStorage(storage);
  if (!target) return empty;

  let raw: string | null;
  try {
    raw = target.getItem(LOCAL_DESIGNS_KEY);
  } catch {
    return empty;
  }
  if (!raw) return empty;

  try {
    const parsed: unknown = JSON.parse(raw);
    if (
      !isPlainRecord(parsed) ||
      parsed.version !== LOCAL_BACKUP_SCHEMA_VERSION ||
      !isPlainRecord(parsed.designs)
    ) {
      return empty;
    }

    const safeDesigns: Record<string, SavedMissionDesign> = {};
    for (const key of Object.keys(parsed.designs)) {
      if (UNSAFE_KEYS.has(key)) continue;
      const entry = sanitizeDesign(key, parsed.designs[key]);
      if (entry) {
        safeDesigns[key] = entry;
      }
    }
    return {
      version: LOCAL_BACKUP_SCHEMA_VERSION,
      designs: safeDesigns,
    };
  } catch {
    return empty;
  }
}

export function saveLocalDesign(
  missionId: string,
  design: SavedMissionDesign,
  storage?: StorageLike | null,
): boolean {
  if (!missionId || UNSAFE_KEYS.has(missionId)) return false;
  const target = resolveStorage(storage);
  if (!target) return false;

  const clean = sanitizeDesign(missionId, { ...design, missionId });
  if (!clean) return false;

  const store = loadLocalDesigns(target);
  const nextStore: SavedDesignsStore = {
    version: LOCAL_BACKUP_SCHEMA_VERSION,
    designs: {
      ...store.designs,
      [missionId]: {
        ...clean,
        updatedAt: clean.updatedAt ?? new Date().toISOString(),
      },
    },
  };

  try {
    target.setItem(LOCAL_DESIGNS_KEY, JSON.stringify(nextStore));
    return true;
  } catch {
    return false;
  }
}

export function deleteLocalDesign(
  missionId: string,
  storage?: StorageLike | null,
): boolean {
  if (!missionId || UNSAFE_KEYS.has(missionId)) return false;
  const target = resolveStorage(storage);
  if (!target) return false;

  const store = loadLocalDesigns(target);
  if (!Object.prototype.hasOwnProperty.call(store.designs, missionId)) {
    return true;
  }

  const nextDesigns: Record<string, SavedMissionDesign> = {};
  for (const key of Object.keys(store.designs)) {
    if (key === missionId || UNSAFE_KEYS.has(key)) continue;
    nextDesigns[key] = store.designs[key];
  }

  try {
    if (Object.keys(nextDesigns).length === 0) {
      target.removeItem(LOCAL_DESIGNS_KEY);
    } else {
      target.setItem(
        LOCAL_DESIGNS_KEY,
        JSON.stringify({
          version: LOCAL_BACKUP_SCHEMA_VERSION,
          designs: nextDesigns,
        }),
      );
    }
    return true;
  } catch {
    return false;
  }
}

export function clearLocalAppState(storage?: StorageLike | null): boolean {
  const target = resolveStorage(storage);
  if (!target) return false;

  try {
    target.removeItem(LOCAL_PROGRESS_KEY);
    target.removeItem(LOCAL_DESIGNS_KEY);

    if (typeof target.length === 'number' && typeof target.key === 'function') {
      const toRemove: string[] = [];
      for (let i = 0; i < target.length; i += 1) {
        const key = target.key(i);
        if (key && key.startsWith(LOCAL_BACKUP_PREFIX)) {
          toRemove.push(key);
        }
      }
      for (const key of toRemove) {
        target.removeItem(key);
      }
    }
    return true;
  } catch {
    return false;
  }
}
