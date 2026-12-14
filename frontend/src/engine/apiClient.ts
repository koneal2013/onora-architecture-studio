import type {
  ChaosRequest,
  ChaosResponse,
  CreateSessionRequest,
  CreateSnapshotRequest,
  CreateSnapshotResponse,
  CurriculumResponse,
  DeleteResponse,
  DesignSnapshot,
  ErrorResponse,
  EvaluateRequest,
  EvaluateResponse,
  HealthResponse,
  IacGenerateRequest,
  IacGenerateResponse,
  LessonPlaybook,
  RepairRequest,
  RepairResponse,
  SaveDesignResponse,
  SavedDesignsStore,
  SavedMissionDesign,
  ScaleEstimateRequest,
  ScaleEstimateResponse,
  SessionControlRequest,
  SessionSnapshotResponse,
  SimFrame,
  UpdateTopologyRequest,
  UserProgress,
} from '../types/game';

export class ApiError extends Error {
  public readonly status: number;
  public readonly code: string;
  public readonly details?: unknown;

  constructor(message: string, status: number, code = 'API_ERROR', details?: unknown) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

export interface SessionHeartbeatPayload {
  serverTimeMs?: number;
  sessionId?: string;
}

export interface SessionStreamHandlers {
  onInit?: (frame: SimFrame) => void;
  onFrame: (frame: SimFrame) => void;
  onHeartbeat?: (payload: SessionHeartbeatPayload) => void;
  onOpen?: () => void;
  onReconnect?: (attempt: number) => void;
  onError?: (error: Error) => void;
}

export interface SessionStreamOptions {
  baseUrl?: string;
  EventSourceCtor?: typeof EventSource;
  maxReconnectDelayMs?: number;
}

export interface GameApiClient {
  health: () => Promise<HealthResponse>;
  getCurriculum: () => Promise<CurriculumResponse>;
  getPlaybook: (missionId: string) => Promise<LessonPlaybook>;
  getPlaybookHtml: (missionId: string) => Promise<string>;
  getPlaybookHtmlUrl: (missionId: string) => string;
  evaluate: (req: EvaluateRequest) => Promise<EvaluateResponse>;
  createSession: (req: CreateSessionRequest) => Promise<SessionSnapshotResponse>;
  getSessionStreamUrl: (sessionId: string) => string;
  updateTopology: (sessionId: string, req: UpdateTopologyRequest) => Promise<SessionSnapshotResponse>;
  controlSession: (sessionId: string, req: SessionControlRequest) => Promise<SessionSnapshotResponse>;
  triggerChaos: (sessionId: string, req: ChaosRequest) => Promise<ChaosResponse>;
  repairNode: (sessionId: string, req: RepairRequest) => Promise<RepairResponse>;
  deleteSession: (sessionId: string) => Promise<DeleteResponse>;
  generateIac: (req: IacGenerateRequest) => Promise<IacGenerateResponse>;
  estimateScale: (req: ScaleEstimateRequest) => Promise<ScaleEstimateResponse>;
  listDesigns: () => Promise<SavedDesignsStore>;
  saveDesign: (missionId: string, design: SavedMissionDesign) => Promise<SaveDesignResponse>;
  deleteDesign: (missionId: string) => Promise<DeleteResponse>;
  getProgress: () => Promise<UserProgress>;
  saveProgress: (progress: UserProgress) => Promise<UserProgress>;
  createSnapshot: (req: CreateSnapshotRequest) => Promise<CreateSnapshotResponse>;
  getSnapshot: (id: string) => Promise<DesignSnapshot>;
}

function normalizeBaseUrl(baseUrl: string): string {
  return baseUrl.replace(/\/+$/, '');
}

async function parseErrorResponse(response: Response): Promise<ApiError> {
  const status = response.status;
  let bodyText = '';
  try {
    bodyText = await response.text();
  } catch {
    bodyText = '';
  }

  if (bodyText) {
    try {
      const parsed = JSON.parse(bodyText) as Partial<ErrorResponse>;
      if (parsed && parsed.error && typeof parsed.error.message === 'string') {
        return new ApiError(
          parsed.error.message,
          status,
          typeof parsed.error.code === 'string' ? parsed.error.code : `HTTP_${status}`,
          parsed,
        );
      }
    } catch {
      // Non-JSON error body
    }
  }

  const fallbackMessage =
    bodyText.trim().length > 0
      ? bodyText.trim().slice(0, 240)
      : response.statusText || `Request failed with status ${status}`;
  return new ApiError(fallbackMessage, status, `HTTP_${status}`);
}

export function createGameApi(baseUrl = '', fetchImpl?: typeof fetch): GameApiClient {
  const base = normalizeBaseUrl(baseUrl);
  const runFetch = (): typeof fetch => {
    const fn = fetchImpl ?? globalThis.fetch;
    if (typeof fn !== 'function') {
      throw new ApiError('Fetch API is unavailable in this environment.', 0, 'FETCH_UNAVAILABLE');
    }
    return fn;
  };

  async function requestJson<T>(
    method: 'GET' | 'POST' | 'PUT' | 'DELETE',
    path: string,
    body?: unknown,
  ): Promise<T> {
    const url = `${base}${path}`;
    const headers: Record<string, string> = {
      Accept: 'application/json',
    };
    let encodedBody: string | undefined;
    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      encodedBody = JSON.stringify(body);
    }

    let response: Response;
    try {
      response = await runFetch()(url, {
        method,
        headers,
        body: encodedBody,
      });
    } catch (err) {
      const message =
        err instanceof Error && err.message
          ? `Unable to reach simulation server: ${err.message}`
          : 'Unable to reach simulation server.';
      throw new ApiError(message, 0, 'NETWORK_ERROR', err);
    }

    if (!response.ok) {
      throw await parseErrorResponse(response);
    }

    try {
      return (await response.json()) as T;
    } catch (err) {
      throw new ApiError('Received invalid JSON from simulation server.', response.status, 'INVALID_JSON', err);
    }
  }

  async function requestText(path: string, accept: string): Promise<string> {
    const url = `${base}${path}`;
    let response: Response;
    try {
      response = await runFetch()(url, {
        method: 'GET',
        headers: { Accept: accept },
      });
    } catch (err) {
      const message =
        err instanceof Error && err.message
          ? `Unable to reach simulation server: ${err.message}`
          : 'Unable to reach simulation server.';
      throw new ApiError(message, 0, 'NETWORK_ERROR', err);
    }

    if (!response.ok) {
      throw await parseErrorResponse(response);
    }
    return response.text();
  }

  return {
    health: () => requestJson<HealthResponse>('GET', '/api/health'),

    getCurriculum: () => requestJson<CurriculumResponse>('GET', '/api/curriculum'),

    getPlaybook: (missionId) =>
      requestJson<LessonPlaybook>('GET', `/api/playbooks/${encodeURIComponent(missionId)}`),

    getPlaybookHtml: (missionId) =>
      requestText(`/api/playbooks/${encodeURIComponent(missionId)}?format=html`, 'text/html'),

    getPlaybookHtmlUrl: (missionId) =>
      `${base}/api/playbooks/${encodeURIComponent(missionId)}?format=html`,

    evaluate: (req) => requestJson<EvaluateResponse>('POST', '/api/sim/evaluate', req),

    createSession: (req) => requestJson<SessionSnapshotResponse>('POST', '/api/sim/sessions', req),

    getSessionStreamUrl: (sessionId) =>
      `${base}/api/sim/sessions/${encodeURIComponent(sessionId)}/stream`,

    updateTopology: (sessionId, req) =>
      requestJson<SessionSnapshotResponse>(
        'PUT',
        `/api/sim/sessions/${encodeURIComponent(sessionId)}/topology`,
        req,
      ),

    controlSession: (sessionId, req) =>
      requestJson<SessionSnapshotResponse>(
        'POST',
        `/api/sim/sessions/${encodeURIComponent(sessionId)}/control`,
        req,
      ),

    triggerChaos: (sessionId, req) =>
      requestJson<ChaosResponse>(
        'POST',
        `/api/sim/sessions/${encodeURIComponent(sessionId)}/chaos`,
        req,
      ),

    repairNode: (sessionId, req) =>
      requestJson<RepairResponse>(
        'POST',
        `/api/sim/sessions/${encodeURIComponent(sessionId)}/repair`,
        req,
      ),

    deleteSession: (sessionId) =>
      requestJson<DeleteResponse>('DELETE', `/api/sim/sessions/${encodeURIComponent(sessionId)}`),

    generateIac: (req) => requestJson<IacGenerateResponse>('POST', '/api/iac/generate', req),

    estimateScale: (req) => requestJson<ScaleEstimateResponse>('POST', '/api/scale/estimate', req),

    listDesigns: () => requestJson<SavedDesignsStore>('GET', '/api/designs'),

    saveDesign: (missionId, design) =>
      requestJson<SaveDesignResponse>(
        'PUT',
        `/api/designs/${encodeURIComponent(missionId)}`,
        design,
      ),

    deleteDesign: (missionId) =>
      requestJson<DeleteResponse>('DELETE', `/api/designs/${encodeURIComponent(missionId)}`),

    getProgress: () => requestJson<UserProgress>('GET', '/api/progress'),

    saveProgress: (progress) => requestJson<UserProgress>('PUT', '/api/progress', progress),

    createSnapshot: (req) => requestJson<CreateSnapshotResponse>('POST', '/api/snapshots', req),

    getSnapshot: (id) =>
      requestJson<DesignSnapshot>('GET', `/api/snapshots/${encodeURIComponent(id)}`),
  };
}

export const gameApi: GameApiClient = createGameApi();

/**
 * Subscribes to the Go backend's 10 Hz SSE stream (`init`, `frame`, `heartbeat`).
 * Returns an idempotent unsubscribe callback that cleanly closes the EventSource and
 * cancels any pending reconnect backoff timer.
 */
export function subscribeSessionStream(
  sessionId: string,
  handlers: SessionStreamHandlers,
  options: SessionStreamOptions = {},
): () => void {
  const ES = options.EventSourceCtor ?? globalThis.EventSource;
  if (typeof ES !== 'function') {
    handlers.onError?.(new ApiError('EventSource is unavailable in this environment.', 0, 'SSE_UNAVAILABLE'));
    return () => undefined;
  }

  const base = normalizeBaseUrl(options.baseUrl ?? '');
  const streamUrl = `${base}/api/sim/sessions/${encodeURIComponent(sessionId)}/stream`;
  const maxDelay = options.maxReconnectDelayMs ?? 5000;

  let source: EventSource | null = null;
  let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
  let closed = false;
  let reconnectAttempt = 0;

  const parseFrame = (raw: string): SimFrame | null => {
    try {
      return JSON.parse(raw) as SimFrame;
    } catch (err) {
      handlers.onError?.(
        new ApiError('Malformed SSE simulation frame.', 0, 'SSE_PARSE_ERROR', err),
      );
      return null;
    }
  };

  const cleanupSource = () => {
    if (!source) return;
    try {
      source.close();
    } catch {
      // Ignore close errors
    }
    source = null;
  };

  const connect = () => {
    if (closed) return;
    cleanupSource();

    const es = new ES(streamUrl);
    source = es;

    const handleInit = (event: Event) => {
      if (closed) return;
      const msg = event as MessageEvent<string>;
      const frame = parseFrame(msg.data);
      if (!frame) return;
      reconnectAttempt = 0;
      if (handlers.onInit) {
        handlers.onInit(frame);
      } else {
        handlers.onFrame(frame);
      }
    };

    const handleFrame = (event: Event) => {
      if (closed) return;
      const msg = event as MessageEvent<string>;
      const frame = parseFrame(msg.data);
      if (!frame) return;
      reconnectAttempt = 0;
      handlers.onFrame(frame);
    };

    const handleHeartbeat = (event: Event) => {
      if (closed) return;
      const msg = event as MessageEvent<string>;
      let payload: SessionHeartbeatPayload = {};
      if (typeof msg.data === 'string' && msg.data.trim().length > 0) {
        try {
          payload = JSON.parse(msg.data) as SessionHeartbeatPayload;
        } catch {
          payload = {};
        }
      }
      handlers.onHeartbeat?.(payload);
    };

    es.addEventListener('init', handleInit);
    es.addEventListener('frame', handleFrame);
    es.addEventListener('heartbeat', handleHeartbeat);

    es.onopen = () => {
      if (closed) return;
      reconnectAttempt = 0;
      handlers.onOpen?.();
    };

    es.onerror = () => {
      if (closed) return;
      reconnectAttempt += 1;
      handlers.onError?.(
        new ApiError('Simulation stream interrupted; attempting reconnect.', 0, 'SSE_DISCONNECTED'),
      );
      handlers.onReconnect?.(reconnectAttempt);

      // If browser permanently closed the stream, schedule a clean backoff reconnect
      const closedState = typeof ES.CLOSED === 'number' ? ES.CLOSED : 2;
      if (es.readyState === closedState) {
        cleanupSource();
        const delay = Math.min(maxDelay, 500 * Math.pow(2, Math.min(reconnectAttempt - 1, 4)));
        reconnectTimer = setTimeout(() => {
          reconnectTimer = null;
          connect();
        }, delay);
      }
    };
  };

  connect();

  return () => {
    closed = true;
    if (reconnectTimer !== null) {
      clearTimeout(reconnectTimer);
      reconnectTimer = null;
    }
    cleanupSource();
  };
}
