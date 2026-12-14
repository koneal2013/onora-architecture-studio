import React, {
  Suspense,
  lazy,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react';
import type {
  BlueprintEdgeSpec,
  BlueprintNodeSpec,
  ChaosEventType,
  CityEdge,
  CityNode,
  CurriculumResponse,
  DockDragState,
  EditorTool,
  MissionDefinition,
  NodeConfig,
  NodeKind,
  ObjectiveEvaluation,
  SavedMissionDesign,
  SimEvent,
  SimFrame,
  SimulationState,
  StackProfileId,
  ThemeMode,
  TrafficMix,
  UserProgress,
} from './types/game';
import { BoardCanvas } from './canvas/BoardCanvas';
import { canPlaceNodeAt, findEmptyTileNear } from './canvas/movement';
import { gameApi, subscribeSessionStream } from './engine/apiClient';
import { soundEngine } from './engine/sound';
import {
  clearLocalAppState,
  deleteLocalDesign,
  loadLocalDesigns,
  loadLocalProgress,
  saveLocalDesign,
  saveLocalProgress,
} from './engine/localBackup';
import { themes } from './theme/onoraTokens';
import './components/studio.css';
import { TelemetryBar } from './components/TelemetryBar';
import { LearningRail } from './components/LearningRail';
import { BuildDock } from './components/BuildDock';
import { NodeInspector } from './components/NodeInspector';
import { TriangleRadar } from './components/TriangleRadar';
import { ChaosDeck } from './components/ChaosDeck';
import { TrafficLegend } from './components/TrafficLegend';
import {
  IconArrowRight,
  IconBook,
  IconCheck,
  IconClose,
  IconRefresh,
} from './components/Icons';

const CampaignModal = lazy(() => import('./components/CampaignModal'));
const IacModal = lazy(() => import('./components/IacModal'));
const InterviewDebriefModal = lazy(() => import('./components/InterviewDebriefModal'));
const PlaybookModal = lazy(() => import('./components/PlaybookModal'));
const SnapshotModal = lazy(() => import('./components/SnapshotModal'));

const MAX_UNDO_STEPS = 25;
const MOBILE_SEEN_KEY = 'onora.sdg.mobileLessonSeen.v1';

interface TopologyUndoEntry {
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
}

interface PracticeBackup {
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  undoStack: TopologyUndoEntry[];
  showGhostBlueprint: boolean;
  sandboxTraffic: TrafficMix;
  selectedNodeId: string | null;
}

interface CapAlertState {
  kind: NodeKind;
  title: string;
  reason: string;
  alternative: string;
}

function toBlueprintNodes(nodes: CityNode[]): BlueprintNodeSpec[] {
  return nodes.map((n) => ({
    id: n.id,
    kind: n.kind,
    gridX: n.gridX,
    gridY: n.gridY,
    tier: n.tier,
    locked: n.locked,
    label: n.label,
    config: n.config ? { ...n.config } : undefined,
  }));
}

function toBlueprintEdges(edges: CityEdge[]): BlueprintEdgeSpec[] {
  return edges.map((e) => ({ from: e.from, to: e.to }));
}

function getInitialTheme(): ThemeMode {
  if (typeof document !== 'undefined') {
    const attr = document.documentElement.dataset.theme;
    if (attr === 'dark' || attr === 'light') return attr;
  }
  return 'light';
}

function isEditableElement(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false;
  const tag = target.tagName;
  if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return true;
  if (target.isContentEditable) return true;
  return false;
}

export function App(): React.ReactElement {
  const [curriculum, setCurriculum] = useState<CurriculumResponse | null>(null);
  const [bootError, setBootError] = useState<string | null>(null);
  const [bootAttempt, setBootAttempt] = useState(0);
  const [connectionNotice, setConnectionNotice] = useState<string | null>(null);

  const [sessionId, setSessionId] = useState<string | null>(null);
  const [simState, setSimState] = useState<SimulationState | null>(null);
  const [objectives, setObjectives] = useState<ObjectiveEvaluation[]>([]);
  const [liveEvents, setLiveEvents] = useState<SimEvent[]>([]);

  const [savedDesigns, setSavedDesigns] = useState<Record<string, SavedMissionDesign>>({});
  const [completedMissionIds, setCompletedMissionIds] = useState<string[]>([]);
  const [theme, setTheme] = useState<ThemeMode>(getInitialTheme);
  const [soundEnabled, setSoundEnabled] = useState<boolean>(true);
  const [gridCols, setGridCols] = useState<number>(50);
  const [gridRows, setGridRows] = useState<number>(20);

  const [tool, setTool] = useState<EditorTool>({ mode: 'select' });
  const [dockDrag, setDockDrag] = useState<DockDragState | null>(null);
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null);
  const [showGhostBlueprint, setShowGhostBlueprint] = useState<boolean>(false);
  const [inSolution, setInSolution] = useState<boolean>(false);

  const [viewportWidth, setViewportWidth] = useState<number>(() =>
    typeof window !== 'undefined' ? window.innerWidth : 1440,
  );
  const isDesktopDock = viewportWidth >= 1024;
  const canDualRightPanels = viewportWidth >= 1280;

  const [railCollapsed, setRailCollapsed] = useState<boolean>(false);
  const [showTriangleOverlay, setShowTriangleOverlay] = useState<boolean>(false);
  const [showChaosDeck, setShowChaosDeck] = useState<boolean>(false);

  const [openModal, setOpenModal] = useState<
    'campaign' | 'iac' | 'debrief' | 'playbook' | 'snapshot' | null
  >(null);

  const [capAlert, setCapAlert] = useState<CapAlertState | null>(null);
  const [toast, setToast] = useState<string | null>(null);
  const [undoDepth, setUndoDepth] = useState<number>(0);

  const undoStackRef = useRef<TopologyUndoEntry[]>([]);
  const practiceBackupRef = useRef<PracticeBackup | null>(null);
  const sessionIdRef = useRef<string | null>(null);
  const seenEventIdsRef = useRef<Set<string>>(new Set());
  const prevCompleteRef = useRef<boolean>(false);
  const saveDesignTimerRef = useRef<number | null>(null);
  const toastTimerRef = useRef<number | null>(null);
  const capTimerRef = useRef<number | null>(null);

  sessionIdRef.current = sessionId;

  const showToast = useCallback((message: string) => {
    setToast(message);
    if (toastTimerRef.current !== null) window.clearTimeout(toastTimerRef.current);
    toastTimerRef.current = window.setTimeout(() => setToast(null), 3200);
  }, []);

  const showCapBanner = useCallback((next: CapAlertState) => {
    setCapAlert(next);
    if (capTimerRef.current !== null) window.clearTimeout(capTimerRef.current);
    capTimerRef.current = window.setTimeout(() => setCapAlert(null), 8000);
  }, []);

  // Viewport tracking
  useEffect(() => {
    const onResize = () => setViewportWidth(window.innerWidth);
    window.addEventListener('resize', onResize);
    return () => window.removeEventListener('resize', onResize);
  }, []);

  // Sync theme to document & <meta name="theme-color">
  useEffect(() => {
    document.documentElement.dataset.theme = theme;
    const meta = document.querySelector<HTMLMetaElement>('meta[name="theme-color"]');
    if (meta) {
      meta.content = themes[theme].bg;
    }
  }, [theme]);

  // Sync audio enabled flag
  useEffect(() => {
    soundEngine.setEnabled(soundEnabled);
  }, [soundEnabled]);

  const sortedMissions = useMemo(() => {
    if (!curriculum) return [];
    return [...curriculum.missions].sort((a, b) => a.order - b.order);
  }, [curriculum]);

  const missionMap = useMemo(() => {
    const map = new Map<string, MissionDefinition>();
    for (const m of sortedMissions) map.set(m.id, m);
    return map;
  }, [sortedMissions]);

  const currentMission = useMemo<MissionDefinition | null>(() => {
    if (!simState) return sortedMissions[0] ?? null;
    return missionMap.get(simState.missionId) ?? sortedMissions[0] ?? null;
  }, [simState, missionMap, sortedMissions]);

  const scoredMissions = useMemo(() => {
    if (!curriculum) return [];
    const scoredSet = new Set(curriculum.scoredMissionIds);
    return sortedMissions.filter((m) => scoredSet.has(m.id));
  }, [curriculum, sortedMissions]);

  // Persist user progress helper
  const persistProgress = useCallback(
    (overrides: Partial<UserProgress>) => {
      const next: UserProgress = {
        completedMissionIds: overrides.completedMissionIds ?? completedMissionIds,
        currentMissionId: overrides.currentMissionId ?? simState?.missionId ?? 'L1',
        stackProfile: overrides.stackProfile ?? simState?.stackProfile ?? 'onora-lightsail',
        theme: overrides.theme ?? theme,
        soundEnabled: overrides.soundEnabled ?? soundEnabled,
        gridCols: overrides.gridCols ?? gridCols,
        gridRows: overrides.gridRows ?? gridRows,
      };
      saveLocalProgress(next);
      void gameApi.saveProgress(next).catch(() => {
        // local backup preserves progress if server momentarily offline
      });
    },
    [
      completedMissionIds,
      simState?.missionId,
      simState?.stackProfile,
      theme,
      soundEnabled,
      gridCols,
      gridRows,
    ],
  );

  // Debounced design persistence (skipped in solution mode)
  const scheduleSaveDesign = useCallback(
    (
      missionId: string,
      nodes: BlueprintNodeSpec[],
      edges: BlueprintEdgeSpec[],
      stackProfile: StackProfileId,
      cols: number,
      rows: number,
      sandboxTraffic?: TrafficMix,
    ) => {
      if (inSolution) return;
      const design: SavedMissionDesign = {
        missionId,
        stackProfile,
        gridCols: cols,
        gridRows: rows,
        nodes,
        edges,
        sandboxTraffic,
        updatedAt: new Date().toISOString(),
      };
      setSavedDesigns((prev) => ({ ...prev, [missionId]: design }));
      saveLocalDesign(missionId, design);

      if (saveDesignTimerRef.current !== null) {
        window.clearTimeout(saveDesignTimerRef.current);
      }
      saveDesignTimerRef.current = window.setTimeout(() => {
        void gameApi.saveDesign(missionId, design).catch(() => {
          // local backup already saved
        });
      }, 350);
    },
    [inSolution],
  );

  // Start or recreate live Go simulation session
  const startSession = useCallback(
    async (params: {
      missionId: string;
      stackProfile: StackProfileId;
      cols: number;
      rows: number;
      nodes?: BlueprintNodeSpec[];
      edges?: BlueprintEdgeSpec[];
      sandboxTraffic?: TrafficMix;
      running?: boolean;
      speed?: 1 | 2 | 4;
      solutionMode?: boolean;
    }) => {
      const prevId = sessionIdRef.current;
      if (prevId) {
        void gameApi.deleteSession(prevId).catch(() => {});
      }
      const res = await gameApi.createSession({
        missionId: params.missionId,
        stackProfile: params.stackProfile,
        gridCols: params.cols,
        gridRows: params.rows,
        nodes: params.nodes,
        edges: params.edges,
        sandboxTraffic: params.sandboxTraffic,
        running: params.running ?? true,
        speed: params.speed ?? 1,
        solutionMode: params.solutionMode ?? false,
      });
      seenEventIdsRef.current.clear();
      prevCompleteRef.current = res.state.missionComplete;
      setSessionId(res.sessionId);
      setSimState(res.state);
      setObjectives(res.objectives);
      setLiveEvents([]);
      setConnectionNotice(null);
      return res;
    },
    [],
  );

  // Initial studio bootstrap
  useEffect(() => {
    let cancelled = false;
    setBootError(null);

    async function boot() {
      try {
        const curr = await gameApi.getCurriculum();
        if (cancelled) return;
        setCurriculum(curr);

        const [serverDesigns, serverProgress] = await Promise.all([
          gameApi.listDesigns().catch(() => loadLocalDesigns()),
          gameApi.getProgress().catch(() => loadLocalProgress()),
        ]);
        if (cancelled) return;

        const designsMap = serverDesigns?.designs ?? {};
        setSavedDesigns(designsMap);

        const initialCompleted = serverProgress?.completedMissionIds ?? [];
        setCompletedMissionIds(initialCompleted);
        const initialTheme: ThemeMode = serverProgress?.theme ?? getInitialTheme();
        const initialSound = serverProgress?.soundEnabled ?? true;
        const initialCols = serverProgress?.gridCols || 50;
        const initialRows = serverProgress?.gridRows || 20;
        const initialStack: StackProfileId = serverProgress?.stackProfile || 'onora-lightsail';

        setTheme(initialTheme);
        setSoundEnabled(initialSound);
        setGridCols(initialCols);
        setGridRows(initialRows);

        // Mobile initial rail state: returning learners start directly on canvas
        if (typeof window !== 'undefined' && window.innerWidth < 1024) {
          const hasSeenMobile = window.localStorage.getItem(MOBILE_SEEN_KEY) === 'true';
          const isReturning =
            initialCompleted.length > 0 || Object.keys(designsMap).length > 0 || hasSeenMobile;
          setRailCollapsed(isReturning);
        }

        // Check ?snapshot=<id> share link
        const searchParams =
          typeof window !== 'undefined' ? new URLSearchParams(window.location.search) : null;
        const snapshotId = searchParams?.get('snapshot');

        let targetMissionId = serverProgress?.currentMissionId || curr.missions[0]?.id || 'L1';
        let startNodes: BlueprintNodeSpec[] | undefined;
        let startEdges: BlueprintEdgeSpec[] | undefined;
        let startTraffic: TrafficMix | undefined;
        let startStack = initialStack;
        let startCols = initialCols;
        let startRows = initialRows;
        let snapshotToast: string | null = null;

        if (snapshotId) {
          try {
            const snap = await gameApi.getSnapshot(snapshotId);
            if (!cancelled && snap) {
              targetMissionId = snap.missionId;
              startNodes = snap.nodes;
              startEdges = snap.edges;
              startStack = snap.stackProfile || initialStack;
              startCols = snap.gridCols || initialCols;
              startRows = snap.gridRows || initialRows;
              startTraffic = snap.sandboxTraffic;
              setGridCols(startCols);
              setGridRows(startRows);
              snapshotToast = `Loaded shared snapshot: ${snap.title}`;
            }
          } catch {
            snapshotToast = 'Shared snapshot was not found; loaded your active lesson instead.';
          }
        }

        if (!startNodes) {
          const saved = designsMap[targetMissionId];
          if (saved && saved.nodes.length > 0) {
            startNodes = saved.nodes;
            startEdges = saved.edges;
            startTraffic = saved.sandboxTraffic;
          }
        }

        await startSession({
          missionId: targetMissionId,
          stackProfile: startStack,
          cols: startCols,
          rows: startRows,
          nodes: startNodes,
          edges: startEdges,
          sandboxTraffic: startTraffic,
        });

        if (!cancelled && snapshotToast) {
          showToast(snapshotToast);
        }
      } catch (err) {
        if (!cancelled) {
          setBootError(
            err instanceof Error
              ? err.message
              : 'Unable to reach the Onora Go simulation server on :8095.',
          );
        }
      }
    }

    void boot();

    return () => {
      cancelled = true;
      const activeId = sessionIdRef.current;
      if (activeId) {
        void gameApi.deleteSession(activeId).catch(() => {});
      }
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bootAttempt]);

  // Subscribe to live 10 Hz SSE frame stream from Go backend
  useEffect(() => {
    if (!sessionId) return;

    const applyFrame = (frame: SimFrame) => {
      setConnectionNotice(null);
      setSimState((prev) => ({
        missionId: frame.missionId,
        stackProfile: frame.stackProfile,
        gridCols: frame.gridCols,
        gridRows: frame.gridRows,
        nodes: frame.nodes,
        edges: frame.edges,
        telemetry: frame.telemetry,
        activeChaos: frame.activeChaos,
        chaosSurvivedCount: frame.chaosSurvivedCount,
        autoChaosElapsedSec: prev?.autoChaosElapsedSec ?? 0,
        running: frame.running,
        speed: frame.speed,
        solutionMode: frame.solutionMode,
        sustainProgressSec: frame.sustainProgressSec,
        missionComplete: frame.missionComplete,
        sandboxTraffic: frame.sandboxTraffic,
      }));
      setObjectives(frame.objectives);
      if (frame.events && frame.events.length > 0) {
        setLiveEvents(frame.events);
        for (const ev of frame.events) {
          if (!seenEventIdsRef.current.has(ev.id)) {
            seenEventIdsRef.current.add(ev.id);
            if (seenEventIdsRef.current.size > 400) {
              const first = seenEventIdsRef.current.values().next().value;
              if (first) seenEventIdsRef.current.delete(first);
            }
            soundEngine.play(ev.kind);
          }
        }
      }

      // Detect fresh mission completion in practice mode
      if (frame.missionComplete && !prevCompleteRef.current && !frame.solutionMode) {
        prevCompleteRef.current = true;
        soundEngine.play('complete');
        setCompletedMissionIds((prev) => {
          if (prev.includes(frame.missionId)) return prev;
          const next = [...prev, frame.missionId];
          persistProgress({ completedMissionIds: next, currentMissionId: frame.missionId });
          return next;
        });
        showToast('Lesson objectives verified across the sustain window.');
      } else if (!frame.missionComplete) {
        prevCompleteRef.current = false;
      }
    };

    const unsubscribe = subscribeSessionStream(sessionId, {
      onInit: applyFrame,
      onFrame: applyFrame,
      onError: () => {
        setConnectionNotice(
          'Live stream paused — reconnecting to the Onora Go simulation server…',
        );
      },
    });

    return () => {
      unsubscribe();
    };
  }, [sessionId, persistProgress, showToast]);

  // Zero-collision panel openers
  const openInspectorFor = useCallback(
    (nodeId: string | null) => {
      setSelectedNodeId(nodeId);
      if (nodeId) {
        if (!canDualRightPanels) {
          setShowTriangleOverlay(false);
          setShowChaosDeck(false);
        }
        if (!isDesktopDock) {
          setRailCollapsed(true);
        }
      }
    },
    [canDualRightPanels, isDesktopDock],
  );

  const handleToggleTriangle = useCallback(() => {
    setShowTriangleOverlay((prev) => {
      const next = !prev;
      if (next) {
        setShowChaosDeck(false);
        if (!canDualRightPanels) setSelectedNodeId(null);
        if (!isDesktopDock) setRailCollapsed(true);
      }
      return next;
    });
  }, [canDualRightPanels, isDesktopDock]);

  const handleToggleChaos = useCallback(() => {
    setShowChaosDeck((prev) => {
      const next = !prev;
      if (next) {
        setShowTriangleOverlay(false);
        if (!canDualRightPanels) setSelectedNodeId(null);
        if (!isDesktopDock) setRailCollapsed(true);
      }
      return next;
    });
  }, [canDualRightPanels, isDesktopDock]);

  const handleToggleRail = useCallback(() => {
    setRailCollapsed((prev) => {
      const next = !prev;
      if (next && !isDesktopDock) {
        try {
          window.localStorage.setItem(MOBILE_SEEN_KEY, 'true');
        } catch {
          // ignore
        }
      }
      return next;
    });
  }, [isDesktopDock]);

  // Undo push helper
  const pushUndo = useCallback((state: SimulationState) => {
    const entry: TopologyUndoEntry = {
      nodes: toBlueprintNodes(state.nodes),
      edges: toBlueprintEdges(state.edges),
    };
    undoStackRef.current = [...undoStackRef.current.slice(-(MAX_UNDO_STEPS - 1)), entry];
    setUndoDepth(undoStackRef.current.length);
  }, []);

  // Commit topology to Go backend
  const commitTopology = useCallback(
    async (
      nextNodes: BlueprintNodeSpec[],
      nextEdges: BlueprintEdgeSpec[],
      nextCols?: number,
      nextRows?: number,
    ) => {
      if (!sessionId || !simState) return;
      const cols = nextCols ?? simState.gridCols;
      const rows = nextRows ?? simState.gridRows;
      try {
        const res = await gameApi.updateTopology(sessionId, {
          gridCols: cols,
          gridRows: rows,
          nodes: nextNodes,
          edges: nextEdges,
        });
        setSimState(res.state);
        setObjectives(res.objectives);
        setConnectionNotice(null);
        scheduleSaveDesign(
          res.state.missionId,
          toBlueprintNodes(res.state.nodes),
          toBlueprintEdges(res.state.edges),
          res.state.stackProfile,
          res.state.gridCols,
          res.state.gridRows,
          res.state.sandboxTraffic,
        );
      } catch (err) {
        setConnectionNotice(
          err instanceof Error ? err.message : 'Unable to sync topology with Go backend.',
        );
      }
    },
    [sessionId, simState, scheduleSaveDesign],
  );

  // Topology mutation handlers
  const handleCapHit = useCallback(
    (kind: NodeKind) => {
      if (!curriculum) return;
      const guide = curriculum.componentGuides[kind];
      const entry = curriculum.nodeCatalog[kind];
      soundEngine.play('fault');
      showCapBanner({
        kind,
        title: guide?.capTitle || `${entry?.name || kind} limit reached`,
        reason:
          guide?.capReason ||
          `You have placed the maximum of ${guide?.maxCount ?? 4} instances for this tier.`,
        alternative:
          guide?.recommendedAlternative || 'Upgrade existing nodes or introduce a caching/queue tier.',
      });
    },
    [curriculum, showCapBanner],
  );

  const handlePlaceNode = useCallback(
    (kind: NodeKind, gx: number, gy: number) => {
      if (!simState || !curriculum) return;
      const guide = curriculum.componentGuides[kind];
      const existingCount = simState.nodes.filter((n) => n.kind === kind).length;
      if (guide && existingCount >= guide.maxCount) {
        handleCapHit(kind);
        return;
      }

      let targetX = gx;
      let targetY = gy;
      if (!canPlaceNodeAt(simState.nodes, simState.gridCols, simState.gridRows, targetX, targetY)) {
        const fallback = findEmptyTileNear(simState.nodes, simState.gridCols, simState.gridRows, gx, gy);
        if (!fallback) return;
        targetX = fallback.gridX;
        targetY = fallback.gridY;
      }

      const defaultConfig: NodeConfig = {};
      if (guide?.configField && guide.defaultVariant) {
        (defaultConfig as Record<string, unknown>)[guide.configField] = guide.defaultVariant;
      }
      if (guide?.numericKnobs) {
        for (const knob of guide.numericKnobs) {
          (defaultConfig as Record<string, unknown>)[knob.field] = knob.defaultValue;
        }
      }

      const newId = `${kind}-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 5)}`;
      const nextNode: BlueprintNodeSpec = {
        id: newId,
        kind,
        gridX: targetX,
        gridY: targetY,
        tier: 1,
        config: defaultConfig,
      };

      pushUndo(simState);
      soundEngine.play('place');
      const nextNodes = [...toBlueprintNodes(simState.nodes), nextNode];
      const nextEdges = toBlueprintEdges(simState.edges);
      void commitTopology(nextNodes, nextEdges);

      // Auto-select SQL / Sharded DB to surface storage engine, replication & pool knobs immediately
      if (kind === 'sql_db' || kind === 'sharded_db') {
        openInspectorFor(newId);
      }
    },
    [simState, curriculum, handleCapHit, pushUndo, commitTopology, openInspectorFor],
  );

  const handleMoveNode = useCallback(
    (nodeId: string, gridX: number, gridY: number) => {
      if (!simState) return;
      if (!canPlaceNodeAt(simState.nodes, simState.gridCols, simState.gridRows, gridX, gridY, nodeId)) {
        return;
      }
      pushUndo(simState);
      soundEngine.play('toggle');
      const nextNodes = toBlueprintNodes(simState.nodes).map((n) =>
        n.id === nodeId ? { ...n, gridX, gridY } : n,
      );
      void commitTopology(nextNodes, toBlueprintEdges(simState.edges));
    },
    [simState, pushUndo, commitTopology],
  );

  const handleConnectNodes = useCallback(
    (fromId: string, toId: string) => {
      if (!simState || fromId === toId) return;
      if (simState.edges.some((e) => e.from === fromId && e.to === toId)) return;
      pushUndo(simState);
      soundEngine.play('connect');
      const nextEdges = [...toBlueprintEdges(simState.edges), { from: fromId, to: toId }];
      void commitTopology(toBlueprintNodes(simState.nodes), nextEdges);
      setTool((cur) => (cur.mode === 'connect' ? { mode: 'connect', fromNodeId: null } : cur));
    },
    [simState, pushUndo, commitTopology],
  );

  const handleDeleteNode = useCallback(
    (nodeId: string) => {
      if (!simState) return;
      const target = simState.nodes.find((n) => n.id === nodeId);
      if (!target || target.locked) return;
      pushUndo(simState);
      soundEngine.play('delete');
      const nextNodes = toBlueprintNodes(simState.nodes).filter((n) => n.id !== nodeId);
      const nextEdges = toBlueprintEdges(simState.edges).filter(
        (e) => e.from !== nodeId && e.to !== nodeId,
      );
      if (selectedNodeId === nodeId) setSelectedNodeId(null);
      void commitTopology(nextNodes, nextEdges);
    },
    [simState, pushUndo, selectedNodeId, commitTopology],
  );

  const handleDeleteEdge = useCallback(
    (edgeId: string) => {
      if (!simState) return;
      const target = simState.edges.find((e) => e.id === edgeId);
      if (!target) return;
      pushUndo(simState);
      soundEngine.play('delete');
      const nextEdges = toBlueprintEdges(simState.edges.filter((e) => e.id !== edgeId));
      void commitTopology(toBlueprintNodes(simState.nodes), nextEdges);
    },
    [simState, pushUndo, commitTopology],
  );

  const handleUpgradeNode = useCallback(
    (nodeId: string) => {
      if (!simState) return;
      const target = simState.nodes.find((n) => n.id === nodeId);
      if (!target || target.locked || target.tier >= 3) return;
      pushUndo(simState);
      soundEngine.play('toggle');
      const nextTier = (target.tier + 1) as 1 | 2 | 3;
      const nextNodes = toBlueprintNodes(simState.nodes).map((n) =>
        n.id === nodeId ? { ...n, tier: nextTier } : n,
      );
      void commitTopology(nextNodes, toBlueprintEdges(simState.edges));
    },
    [simState, pushUndo, commitTopology],
  );

  const handleUpdateConfig = useCallback(
    (nodeId: string, patch: Partial<NodeConfig>) => {
      if (!simState) return;
      pushUndo(simState);
      const nextNodes = toBlueprintNodes(simState.nodes).map((n) =>
        n.id === nodeId ? { ...n, config: { ...(n.config ?? {}), ...patch } } : n,
      );
      void commitTopology(nextNodes, toBlueprintEdges(simState.edges));
    },
    [simState, pushUndo, commitTopology],
  );

  const handleRepairNode = useCallback(
    async (nodeId: string) => {
      if (!sessionId) return;
      try {
        const res = await gameApi.repairNode(sessionId, { nodeId });
        setSimState(res.state);
        setObjectives(res.objectives);
        soundEngine.play('repair');
        showToast(
          res.repaired
            ? 'Node restored online.'
            : 'Manual repair boost applied — node recovery accelerated.',
        );
      } catch (err) {
        setConnectionNotice(err instanceof Error ? err.message : 'Unable to send repair command.');
      }
    },
    [sessionId, showToast],
  );

  const handleUndo = useCallback(() => {
    const stack = undoStackRef.current;
    if (stack.length === 0) return;
    const prev = stack[stack.length - 1];
    undoStackRef.current = stack.slice(0, -1);
    setUndoDepth(undoStackRef.current.length);
    soundEngine.play('toggle');
    void commitTopology(prev.nodes, prev.edges);
  }, [commitTopology]);

  // Simulation controls
  const handleToggleRunning = useCallback(async () => {
    if (!sessionId || !simState) return;
    try {
      const res = await gameApi.controlSession(sessionId, {
        action: simState.running ? 'pause' : 'play',
      });
      setSimState(res.state);
      setObjectives(res.objectives);
      soundEngine.play('toggle');
    } catch (err) {
      setConnectionNotice(err instanceof Error ? err.message : 'Unable to toggle playback.');
    }
  }, [sessionId, simState]);

  const handleChangeSpeed = useCallback(
    async (speed: 1 | 2 | 4) => {
      if (!sessionId) return;
      try {
        const res = await gameApi.controlSession(sessionId, { action: 'set_speed', speed });
        setSimState(res.state);
        setObjectives(res.objectives);
      } catch {
        // ignore transient error
      }
    },
    [sessionId],
  );

  const handleChangeStack = useCallback(
    async (stackProfile: StackProfileId) => {
      if (!sessionId || inSolution) return;
      try {
        const res = await gameApi.controlSession(sessionId, { action: 'set_stack', stackProfile });
        setSimState(res.state);
        setObjectives(res.objectives);
        persistProgress({ stackProfile });
        soundEngine.play('toggle');
      } catch (err) {
        setConnectionNotice(err instanceof Error ? err.message : 'Unable to change stack profile.');
      }
    },
    [sessionId, inSolution, persistProgress],
  );

  const handleChangeTraffic = useCallback(
    async (mix: TrafficMix) => {
      if (!sessionId || !simState) return;
      try {
        const res = await gameApi.controlSession(sessionId, {
          action: 'set_traffic',
          sandboxTraffic: mix,
        });
        setSimState(res.state);
        setObjectives(res.objectives);
        scheduleSaveDesign(
          res.state.missionId,
          toBlueprintNodes(res.state.nodes),
          toBlueprintEdges(res.state.edges),
          res.state.stackProfile,
          res.state.gridCols,
          res.state.gridRows,
          mix,
        );
      } catch {
        // ignore transient error
      }
    },
    [sessionId, simState, scheduleSaveDesign],
  );

  const handleTriggerChaos = useCallback(
    async (type: ChaosEventType) => {
      if (!sessionId) return;
      try {
        const res = await gameApi.triggerChaos(sessionId, { type });
        setSimState(res.state);
        setObjectives(res.objectives);
        soundEngine.play('fault');
        showToast(`Stress event active: ${res.event.title}`);
      } catch (err) {
        setConnectionNotice(err instanceof Error ? err.message : 'Unable to inject stress event.');
      }
    },
    [sessionId, showToast],
  );

  const handleChangeGridSize = useCallback(
    (cols: number, rows: number) => {
      setGridCols(cols);
      setGridRows(rows);
      persistProgress({ gridCols: cols, gridRows: rows });
      if (simState) {
        void commitTopology(toBlueprintNodes(simState.nodes), toBlueprintEdges(simState.edges), cols, rows);
      }
    },
    [simState, persistProgress, commitTopology],
  );

  // Mission switching
  const selectMission = useCallback(
    async (missionId: string) => {
      if (!curriculum || !simState) return;
      const target = missionMap.get(missionId);
      if (!target) return;

      practiceBackupRef.current = null;
      setInSolution(false);
      undoStackRef.current = [];
      setUndoDepth(0);
      setSelectedNodeId(null);
      setTool({ mode: 'select' });
      setCapAlert(null);
      setShowGhostBlueprint(false);

      const saved = savedDesigns[missionId];
      const nextNodes = saved?.nodes && saved.nodes.length > 0 ? saved.nodes : target.starterNodes;
      const nextEdges = saved?.nodes && saved.nodes.length > 0 ? saved.edges : target.starterEdges;
      const nextTraffic = saved?.sandboxTraffic ?? target.traffic;

      try {
        await startSession({
          missionId,
          stackProfile: simState.stackProfile,
          cols: gridCols,
          rows: gridRows,
          nodes: nextNodes,
          edges: nextEdges,
          sandboxTraffic: nextTraffic,
          speed: simState.speed,
        });
        persistProgress({ currentMissionId: missionId });
        soundEngine.play('toggle');
      } catch (err) {
        setConnectionNotice(err instanceof Error ? err.message : 'Unable to load lesson.');
      }
    },
    [curriculum, simState, missionMap, savedDesigns, startSession, gridCols, gridRows, persistProgress],
  );

  // Reset current mission to starter graph
  const handleResetMission = useCallback(async () => {
    if (!sessionId || !currentMission || !simState) return;
    pushUndo(simState);
    try {
      const res = await gameApi.controlSession(sessionId, { action: 'reset' });
      setSimState(res.state);
      setObjectives(res.objectives);
      setSelectedNodeId(null);
      setSavedDesigns((prev) => {
        const copy = { ...prev };
        delete copy[currentMission.id];
        return copy;
      });
      deleteLocalDesign(currentMission.id);
      void gameApi.deleteDesign(currentMission.id).catch(() => {});
      soundEngine.play('toggle');
      showToast('Board restored to lesson starter topology.');
    } catch (err) {
      setConnectionNotice(err instanceof Error ? err.message : 'Unable to reset lesson.');
    }
  }, [sessionId, currentMission, simState, pushUndo, showToast]);

  // Disposable Show Solution / Try It Yourself toggle
  const handleToggleSolution = useCallback(async () => {
    if (!sessionId || !simState || !currentMission) return;

    if (!inSolution) {
      practiceBackupRef.current = {
        nodes: toBlueprintNodes(simState.nodes),
        edges: toBlueprintEdges(simState.edges),
        undoStack: [...undoStackRef.current],
        showGhostBlueprint,
        sandboxTraffic: { ...simState.sandboxTraffic },
        selectedNodeId,
      };
      setInSolution(true);
      setSelectedNodeId(null);
      setShowGhostBlueprint(false);
      undoStackRef.current = [];
      setUndoDepth(0);
      try {
        const res = await gameApi.controlSession(sessionId, { action: 'load_solution' });
        setSimState(res.state);
        setObjectives(res.objectives);
        soundEngine.play('toggle');
      } catch (err) {
        setConnectionNotice(err instanceof Error ? err.message : 'Unable to load worked solution.');
      }
    } else {
      const backup = practiceBackupRef.current;
      practiceBackupRef.current = null;
      setInSolution(false);
      if (backup) {
        undoStackRef.current = backup.undoStack;
        setUndoDepth(backup.undoStack.length);
        setShowGhostBlueprint(backup.showGhostBlueprint);
        setSelectedNodeId(backup.selectedNodeId);
        try {
          const res = await gameApi.controlSession(sessionId, {
            action: 'switch_mission',
            missionId: currentMission.id,
            nodes: backup.nodes,
            edges: backup.edges,
            sandboxTraffic: backup.sandboxTraffic,
            solutionMode: false,
          });
          setSimState(res.state);
          setObjectives(res.objectives);
          soundEngine.play('toggle');
        } catch (err) {
          setConnectionNotice(err instanceof Error ? err.message : 'Unable to restore practice build.');
        }
      }
    }
  }, [sessionId, simState, currentMission, inSolution, showGhostBlueprint, selectedNodeId]);

  // Import JSON snapshot onto board
  const handleImportDesign = useCallback(
    async (design: SavedMissionDesign) => {
      if (!curriculum || !simState) return;
      const targetId = missionMap.has(design.missionId) ? design.missionId : simState.missionId;
      const nextStack = design.stackProfile ?? simState.stackProfile;
      const nextCols = design.gridCols ?? gridCols;
      const nextRows = design.gridRows ?? gridRows;

      practiceBackupRef.current = null;
      setInSolution(false);
      setGridCols(nextCols);
      setGridRows(nextRows);
      undoStackRef.current = [];
      setUndoDepth(0);
      setSelectedNodeId(null);

      try {
        const res = await startSession({
          missionId: targetId,
          stackProfile: nextStack,
          cols: nextCols,
          rows: nextRows,
          nodes: design.nodes,
          edges: design.edges,
          sandboxTraffic: design.sandboxTraffic,
        });
        scheduleSaveDesign(
          res.state.missionId,
          toBlueprintNodes(res.state.nodes),
          toBlueprintEdges(res.state.edges),
          res.state.stackProfile,
          res.state.gridCols,
          res.state.gridRows,
          res.state.sandboxTraffic,
        );
        persistProgress({ currentMissionId: targetId, stackProfile: nextStack, gridCols: nextCols, gridRows: nextRows });
        soundEngine.play('place');
        showToast('Imported architecture snapshot onto board.');
      } catch (err) {
        setConnectionNotice(err instanceof Error ? err.message : 'Unable to import snapshot.');
      }
    },
    [curriculum, simState, missionMap, gridCols, gridRows, startSession, scheduleSaveDesign, persistProgress, showToast],
  );

  // Reset entire studio app state
  const handleResetAppState = useCallback(async () => {
    const existingIds = Object.keys(savedDesigns);
    clearLocalAppState();
    setSavedDesigns({});
    setCompletedMissionIds([]);
    setGridCols(50);
    setGridRows(20);
    setInSolution(false);
    practiceBackupRef.current = null;
    undoStackRef.current = [];
    setUndoDepth(0);
    setSelectedNodeId(null);

    await Promise.all(existingIds.map((id) => gameApi.deleteDesign(id).catch(() => {})));
    persistProgress({
      completedMissionIds: [],
      currentMissionId: 'L1',
      stackProfile: 'onora-lightsail',
      gridCols: 50,
      gridRows: 20,
    });

    const firstMission = sortedMissions[0];
    if (firstMission) {
      await startSession({
        missionId: firstMission.id,
        stackProfile: 'onora-lightsail',
        cols: 50,
        rows: 20,
        nodes: firstMission.starterNodes,
        edges: firstMission.starterEdges,
        sandboxTraffic: firstMission.traffic,
      });
    }
    showToast('All saved boards and progress cleared.');
  }, [savedDesigns, persistProgress, sortedMissions, startSession, showToast]);

  // Prev / Next mission helpers
  const currentIdx = useMemo(() => {
    if (!currentMission) return -1;
    return sortedMissions.findIndex((m) => m.id === currentMission.id);
  }, [sortedMissions, currentMission]);

  const prevMission = currentIdx > 0 ? sortedMissions[currentIdx - 1] : null;
  const nextMission =
    currentIdx >= 0 && currentIdx < sortedMissions.length - 1
      ? sortedMissions[currentIdx + 1]
      : null;

  // Global keyboard shortcuts
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (isEditableElement(event.target)) return;

      // Cmd/Ctrl + Z -> Undo
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'z' && !event.shiftKey) {
        if (undoStackRef.current.length > 0 && !openModal) {
          event.preventDefault();
          handleUndo();
        }
        return;
      }

      if (event.metaKey || event.ctrlKey || event.altKey) return;

      // Escape: Layered dismissal
      if (event.key === 'Escape') {
        if (openModal) {
          setOpenModal(null);
          return;
        }
        if (capAlert) {
          setCapAlert(null);
          return;
        }
        if (dockDrag) {
          setDockDrag(null);
          return;
        }
        if (tool.mode !== 'select') {
          setTool({ mode: 'select' });
          return;
        }
        if (selectedNodeId) {
          setSelectedNodeId(null);
          return;
        }
        if (showChaosDeck) {
          setShowChaosDeck(false);
          return;
        }
        if (showTriangleOverlay) {
          setShowTriangleOverlay(false);
          return;
        }
        if (!isDesktopDock && !railCollapsed) {
          setRailCollapsed(true);
        }
        return;
      }

      // Skip canvas shortcuts while a full-screen modal is open
      if (openModal) return;

      const key = event.key.toLowerCase();

      if (event.key === ' ') {
        if (event.target instanceof HTMLButtonElement) return;
        event.preventDefault();
        void handleToggleRunning();
        return;
      }

      if (key === 'v') {
        setTool({ mode: 'select' });
        return;
      }

      if (key === 'w') {
        setTool({ mode: 'connect', fromNodeId: null });
        return;
      }

      if (key === 'x') {
        if (selectedNodeId && simState) {
          const sel = simState.nodes.find((n) => n.id === selectedNodeId);
          if (sel && !sel.locked) {
            handleDeleteNode(sel.id);
            return;
          }
        }
        setTool((cur) => (cur.mode === 'delete' ? { mode: 'select' } : { mode: 'delete' }));
        return;
      }

      if (event.key === 'Delete' || event.key === 'Backspace') {
        if (selectedNodeId && simState) {
          const sel = simState.nodes.find((n) => n.id === selectedNodeId);
          if (sel && !sel.locked) {
            event.preventDefault();
            handleDeleteNode(sel.id);
          }
        }
        return;
      }

      if (key === 'g') {
        if (!inSolution) setShowGhostBlueprint((prev) => !prev);
        return;
      }

      if (event.key === '[') {
        if (prevMission) void selectMission(prevMission.id);
        return;
      }

      if (event.key === ']') {
        if (nextMission) void selectMission(nextMission.id);
        return;
      }

      if (event.key === 'Enter') {
        if (
          !(event.target instanceof HTMLButtonElement) &&
          simState?.missionComplete &&
          !inSolution &&
          nextMission
        ) {
          event.preventDefault();
          void selectMission(nextMission.id);
        }
      }
    };

    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [
    openModal,
    capAlert,
    dockDrag,
    tool.mode,
    selectedNodeId,
    showChaosDeck,
    showTriangleOverlay,
    isDesktopDock,
    railCollapsed,
    simState,
    inSolution,
    prevMission,
    nextMission,
    handleUndo,
    handleToggleRunning,
    handleDeleteNode,
    selectMission,
  ]);

  // Derived active selections
  const selectedNode = useMemo(() => {
    if (!simState || !selectedNodeId) return null;
    return simState.nodes.find((n) => n.id === selectedNodeId) ?? null;
  }, [simState, selectedNodeId]);

  const activeChunkQps = useMemo(() => {
    if (!simState) return 0;
    return simState.edges.reduce((sum, edge) => sum + (edge.packetBreakdown?.chunk ?? 0), 0);
  }, [simState]);

  const blueprintNodes = useMemo(
    () => (simState ? toBlueprintNodes(simState.nodes) : []),
    [simState],
  );
  const blueprintEdges = useMemo(
    () => (simState ? toBlueprintEdges(simState.edges) : []),
    [simState],
  );

  // Loading / Backend Offline Calibrated-Notice State
  if (bootError || !curriculum || !simState || !currentMission) {
    return (
      <div className="studio-shell">
        <header className="studio-header">
          <div className="header-brand">
            <img
              src="/onora-logo.png"
              alt="Onora"
              className="onora-plaque onora-plaque-sm"
            />
            <div className="header-brand-title">
              <span className="header-brand-kicker">ONORA ARCHITECTURE STUDIO</span>
              <span className="header-brand-name">Go &amp; React Workbench</span>
            </div>
          </div>
        </header>
        <main
          className="studio-workspace"
          style={{ alignItems: 'center', justifyContent: 'center', padding: 'var(--space-6)' }}
        >
          <section className="onora-card" style={{ padding: 'var(--space-6)', maxWidth: 560, width: '100%' }}>
            <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
              {bootError ? 'BACKEND CONNECTION NOTICE' : 'INITIALIZING STUDIO'}
            </div>
            <h1 className="onora-display-m" style={{ marginTop: 6 }}>
              {bootError ? 'Go Simulation Server Unreachable' : 'Connecting to Onora Engine…'}
            </h1>
            {bootError ? (
              <div className="calibrated-notice" style={{ marginTop: 'var(--space-4)' }}>
                <div>
                  <p style={{ margin: 0 }}>{bootError}</p>
                  <p className="onora-mono" style={{ margin: '6px 0 0', color: 'var(--muted)' }}>
                    Start backend with: make dev-backend (port 8095)
                  </p>
                </div>
                <button
                  type="button"
                  className="btn-primary"
                  onClick={() => setBootAttempt((n) => n + 1)}
                >
                  <IconRefresh size={14} />
                  <span>Retry</span>
                </button>
              </div>
            ) : (
              <p className="onora-body-s" style={{ marginTop: 'var(--space-3)' }}>
                Loading the 15-mission Go + React clinic curriculum and live simulation stream…
              </p>
            )}
          </section>
        </main>
      </div>
    );
  }

  const activeStackProfile =
    curriculum.stackProfiles[simState.stackProfile] ??
    curriculum.stackProfiles['onora-lightsail'] ??
    Object.values(curriculum.stackProfiles)[0];

  const scoredLessonIndex = Math.max(
    1,
    scoredMissions.findIndex((m) => m.id === currentMission.id) + 1,
  );

  const handleToggleTheme = () => {
    const next: ThemeMode = theme === 'light' ? 'dark' : 'light';
    setTheme(next);
    persistProgress({ theme: next });
  };

  const handleToggleSound = () => {
    const next = !soundEnabled;
    setSoundEnabled(next);
    persistProgress({ soundEnabled: next });
    if (next) soundEngine.play('toggle');
  };

  return (
    <div className="studio-shell">
      <TelemetryBar
        mission={currentMission}
        state={simState}
        stackProfiles={curriculum.stackProfiles}
        soundEnabled={soundEnabled}
        theme={theme}
        showTriangleOverlay={showTriangleOverlay}
        isSyllabusOpen={openModal === 'campaign'}
        isIacOpen={openModal === 'iac'}
        isLessonRailOpen={!railCollapsed}
        inSolution={inSolution}
        canUndo={undoDepth > 0}
        onToggleLessonRail={handleToggleRail}
        onToggleTriangleOverlay={handleToggleTriangle}
        onChangeStack={(s) => void handleChangeStack(s)}
        onToggleRunning={() => void handleToggleRunning()}
        onChangeSpeed={(sp) => void handleChangeSpeed(sp)}
        onToggleSound={handleToggleSound}
        onToggleTheme={handleToggleTheme}
        onOpenCampaign={() => setOpenModal('campaign')}
        onOpenIac={() => setOpenModal('iac')}
        onOpenDebrief={() => setOpenModal('debrief')}
        onOpenSnapshots={() => setOpenModal('snapshot')}
        onToggleChaos={handleToggleChaos}
        onToggleSolution={() => void handleToggleSolution()}
        onUndo={handleUndo}
      />

      {/* Mobile Slim Collapsed Lesson Entry Strip (< 1024px) */}
      {!isDesktopDock && railCollapsed && (
        <div className="mobile-lesson-strip">
          <div style={{ minWidth: 0 }}>
            <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
              {inSolution
                ? `SOLUTION · ${currentMission.code}`
                : currentMission.act === 'sandbox'
                  ? 'CLINIC SCALE LAB'
                  : `LESSON ${scoredLessonIndex} OF ${scoredMissions.length || 14}`}
            </div>
            <div
              style={{
                font: 'var(--ui-m)',
                overflow: 'hidden',
                textOverflow: 'ellipsis',
                whiteSpace: 'nowrap',
              }}
            >
              {currentMission.title}
            </div>
          </div>
          <button type="button" className="btn-primary" onClick={handleToggleRail}>
            <IconBook size={14} />
            <span>Lesson Guide</span>
          </button>
        </div>
      )}

      <div className="studio-workspace">
        {/* Left Docked / Mobile Overlay Learning Rail */}
        <LearningRail
          mission={currentMission}
          guide={curriculum.lessonGuides[currentMission.id]}
          prediction={curriculum.predictions[currentMission.id]}
          glossary={curriculum.glossary}
          state={simState}
          objectives={objectives}
          lessonNumber={scoredLessonIndex}
          totalLessons={scoredMissions.length || 14}
          completedMissionIds={completedMissionIds}
          inSolution={inSolution}
          showGhostBlueprint={showGhostBlueprint}
          collapsed={railCollapsed}
          isOverlayMode={!isDesktopDock}
          hasPrevMission={Boolean(prevMission)}
          hasNextMission={Boolean(nextMission)}
          nextMissionTitle={nextMission?.title}
          onToggleCollapse={handleToggleRail}
          onToggleSolution={() => void handleToggleSolution()}
          onToggleRunning={() => void handleToggleRunning()}
          onToggleGhostBlueprint={() => setShowGhostBlueprint((v) => !v)}
          onOpenCampaignModal={() => setOpenModal('campaign')}
          onOpenPlaybook={() => setOpenModal('playbook')}
          onOpenDebrief={() => setOpenModal('debrief')}
          onOpenScaleLab={() => void selectMission('sandbox')}
          onResetMission={() => void handleResetMission()}
          onPrevMission={() => {
            if (prevMission) void selectMission(prevMission.id);
          }}
          onNextMission={() => {
            if (nextMission) void selectMission(nextMission.id);
          }}
        />

        {/* Center 2D Orthogonal Architecture Stage */}
        <main className="studio-canvas-stage" aria-label="Architecture drafting canvas">
          <BoardCanvas
            nodes={simState.nodes}
            edges={simState.edges}
            events={liveEvents}
            mission={currentMission}
            stackProfile={activeStackProfile}
            nodeCatalog={curriculum.nodeCatalog}
            componentGuides={curriculum.componentGuides}
            packetSpecs={curriculum.packetSpecs}
            gridCols={simState.gridCols}
            gridRows={simState.gridRows}
            onChangeGridSize={handleChangeGridSize}
            theme={theme}
            running={simState.running}
            speed={simState.speed}
            tool={tool}
            onChangeTool={setTool}
            selectedNodeId={selectedNodeId}
            onSelectNode={openInspectorFor}
            showGhostBlueprint={showGhostBlueprint}
            dockDrag={dockDrag}
            onClearDockDrag={() => setDockDrag(null)}
            onPlaceNode={handlePlaceNode}
            onMoveNode={handleMoveNode}
            onConnectNodes={handleConnectNodes}
            onDeleteNode={handleDeleteNode}
            onDeleteEdge={handleDeleteEdge}
            onUpgradeNode={handleUpgradeNode}
            onRepairNode={(id) => void handleRepairNode(id)}
            bottleneckNodeId={simState.telemetry.bottleneckNodeId}
            totalTrucksJammed={simState.telemetry.totalTrucksJammed}
          />

          {/* Top-Left Collapsible Traffic Legend */}
          <TrafficLegend
            mission={currentMission}
            traffic={simState.sandboxTraffic}
            packetSpecs={curriculum.packetSpecs}
            theme={theme}
            activeChunkQps={activeChunkQps}
          />

          {/* Top-Center Calibrated Notices (Reconnect or Cap Limit) positioned cleanly below canvas tool pill */}
          {(connectionNotice || capAlert) && (
            <div className="canvas-top-center-stack" style={{ top: 54 }}>
              {connectionNotice && (
                <div className="calibrated-notice onora-enter" role="status">
                  <span>{connectionNotice}</span>
                  <button
                    type="button"
                    className="btn-primary"
                    onClick={() =>
                      void startSession({
                        missionId: currentMission.id,
                        stackProfile: simState.stackProfile,
                        cols: simState.gridCols,
                        rows: simState.gridRows,
                        nodes: blueprintNodes,
                        edges: blueprintEdges,
                        sandboxTraffic: simState.sandboxTraffic,
                        running: simState.running,
                        speed: simState.speed,
                        solutionMode: inSolution,
                      })
                    }
                  >
                    <IconRefresh size={13} />
                    <span>Retry</span>
                  </button>
                </div>
              )}

              {capAlert && (
                <div className="calibrated-notice onora-enter" role="status">
                  <div>
                    <div className="onora-kicker" style={{ color: 'var(--accent)' }}>
                      {capAlert.title}
                    </div>
                    <div>{capAlert.reason}</div>
                    <div style={{ marginTop: 4, color: 'var(--muted)' }}>
                      <strong style={{ color: 'var(--text)' }}>Try instead: </strong>
                      {capAlert.alternative}
                    </div>
                  </div>
                  <button
                    type="button"
                    className="btn-ghost"
                    style={{ padding: '4px 6px' }}
                    aria-label="Dismiss cap notice"
                    onClick={() => setCapAlert(null)}
                  >
                    <IconClose size={14} />
                  </button>
                </div>
              )}
            </div>
          )}

          {/* Floating DDIA Health Radar */}
          {showTriangleOverlay && (
            <TriangleRadar
              state={simState}
              nodeCatalog={curriculum.nodeCatalog}
              theme={theme}
              onSelectNode={(id) => openInspectorFor(id)}
              onClose={() => setShowTriangleOverlay(false)}
            />
          )}

          {/* Floating Stress Test & Scale Lab Deck */}
          {showChaosDeck && (
            <ChaosDeck
              mission={currentMission}
              state={simState}
              scalePresets={curriculum.scalePresets}
              onTriggerChaos={(type) => void handleTriggerChaos(type)}
              onChangeTraffic={(mix) => void handleChangeTraffic(mix)}
              onClose={() => setShowChaosDeck(false)}
            />
          )}

          {/* Completion Payoff Bar (when rail collapsed) or Transient Toast */}
          {simState.missionComplete && !inSolution && railCollapsed ? (
            <div className="canvas-bottom-toast studio-toast onora-enter" role="status">
              <IconCheck size={16} style={{ color: 'var(--header-accent)' }} />
              <span>
                <strong>{currentMission.code} verified.</strong> All SLO checks held steady.
              </span>
              {nextMission && (
                <button
                  type="button"
                  className="btn-header btn-header-accent"
                  onClick={() => void selectMission(nextMission.id)}
                >
                  <span>Next Lesson</span>
                  <IconArrowRight size={13} />
                </button>
              )}
              <button
                type="button"
                className="btn-header"
                onClick={() => setOpenModal('debrief')}
              >
                <span>Debrief</span>
              </button>
            </div>
          ) : toast ? (
            <div className="canvas-bottom-toast studio-toast onora-enter" role="status">
              <span>{toast}</span>
            </div>
          ) : null}

          {/* Bottom Floating Build Dock */}
          <BuildDock
            mission={currentMission}
            nodes={simState.nodes}
            nodeCatalog={curriculum.nodeCatalog}
            componentGuides={curriculum.componentGuides}
            stackProfile={activeStackProfile}
            theme={theme}
            tool={tool}
            showChaosDeck={showChaosDeck}
            activeChaosCount={simState.activeChaos.length}
            onChangeTool={setTool}
            onStartDockDrag={setDockDrag}
            onToggleChaosDeck={handleToggleChaos}
            onCapHit={handleCapHit}
          />
        </main>

        {/* Right Docked / Overlay Node Inspector */}
        {selectedNode && curriculum.nodeCatalog[selectedNode.kind] && (
          <NodeInspector
            node={selectedNode}
            catalog={curriculum.nodeCatalog[selectedNode.kind]}
            guide={curriculum.componentGuides[selectedNode.kind]}
            stackProfile={activeStackProfile}
            isOverlayMode={!canDualRightPanels}
            onClose={() => setSelectedNodeId(null)}
            onUpdateConfig={handleUpdateConfig}
            onUpgradeNode={handleUpgradeNode}
            onRepairNode={(id) => void handleRepairNode(id)}
            onWireFromNode={(id) => {
              setTool({ mode: 'connect', fromNodeId: id });
              if (!canDualRightPanels) setSelectedNodeId(null);
            }}
            onDeleteNode={handleDeleteNode}
          />
        )}
      </div>

      {/* Lazy-Loaded Full-Screen Modals */}
      <Suspense fallback={null}>
        {openModal === 'campaign' && (
          <CampaignModal
            missions={curriculum.missions}
            scoredMissionIds={curriculum.scoredMissionIds}
            currentMissionId={currentMission.id}
            completedMissionIds={completedMissionIds}
            onSelectMission={(id) => void selectMission(id)}
            onResetAppState={() => void handleResetAppState()}
            onClose={() => setOpenModal(null)}
          />
        )}

        {openModal === 'iac' && (
          <IacModal
            missionId={currentMission.id}
            missionTitle={currentMission.title}
            stackProfileId={simState.stackProfile}
            stackProfiles={curriculum.stackProfiles}
            nodes={blueprintNodes}
            edges={blueprintEdges}
            inSolution={inSolution}
            onChangeStackProfile={(profile) => void handleChangeStack(profile)}
            onClose={() => setOpenModal(null)}
          />
        )}

        {openModal === 'debrief' && (
          <InterviewDebriefModal
            mission={currentMission}
            state={simState}
            nodes={blueprintNodes}
            edges={blueprintEdges}
            drill={curriculum.drills[currentMission.id]}
            inSolution={inSolution}
            onSwitchStack={(stack) => void handleChangeStack(stack)}
            onClose={() => setOpenModal(null)}
          />
        )}

        {openModal === 'playbook' && (
          <PlaybookModal
            missionId={currentMission.id}
            onClose={() => setOpenModal(null)}
          />
        )}

        {openModal === 'snapshot' && (
          <SnapshotModal
            mission={currentMission}
            stackProfile={simState.stackProfile}
            gridCols={simState.gridCols}
            gridRows={simState.gridRows}
            nodes={blueprintNodes}
            edges={blueprintEdges}
            sandboxTraffic={simState.sandboxTraffic}
            onImportDesign={(design) => void handleImportDesign(design)}
            onClose={() => setOpenModal(null)}
          />
        )}
      </Suspense>
    </div>
  );
}

export default App;
