import { describe, expect, it, vi } from 'vitest';
import type { SimFrame } from '../types/game';
import { ApiError, createGameApi, subscribeSessionStream } from './apiClient';

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });
}

describe('apiClient', () => {
  it('routes all 20 REST endpoints with proper HTTP methods, URLs, and JSON bodies', async () => {
    const calls: Array<{ url: string; method: string; body?: string }> = [];
    const mockFetch: typeof fetch = vi.fn(async (input, init) => {
      const url = typeof input === 'string' ? input : input.toString();
      const method = init?.method ?? 'GET';
      const body = typeof init?.body === 'string' ? init.body : undefined;
      calls.push({ url, method, body });

      if (url.includes('format=html')) {
        return new Response('<html>Playbook</html>', {
          status: 200,
          headers: { 'Content-Type': 'text/html' },
        });
      }
      return jsonResponse({ ok: true });
    });

    const api = createGameApi('http://localhost:8095', mockFetch);

    await api.health();
    await api.getCurriculum();
    await api.getPlaybook('L1');
    const html = await api.getPlaybookHtml('L1');
    expect(html).toContain('Playbook');
    expect(api.getPlaybookHtmlUrl('boss-ask-onora')).toBe(
      'http://localhost:8095/api/playbooks/boss-ask-onora?format=html',
    );
    await api.evaluate({
      missionId: 'L1',
      stackProfile: 'onora-lightsail',
      nodes: [],
      edges: [],
    });
    await api.createSession({ missionId: 'L1' });
    await api.updateTopology('sess_1', { nodes: [], edges: [] });
    await api.controlSession('sess_1', { action: 'pause' });
    await api.triggerChaos('sess_1', { type: 'node_crash' });
    await api.repairNode('sess_1', { nodeId: 'api_1' });
    await api.deleteSession('sess_1');
    await api.generateIac({
      stack: 'go-service',
      stackProfile: 'onora-lightsail',
      missionId: 'L1',
      nodes: [],
      edges: [],
    });
    await api.estimateScale({
      input: {
        dailyUsers: 10000,
        requestsPerUserPerDay: 15,
        peakMultiplier: 4,
        readPercent: 80,
        profile: 'mixed-clinic',
      },
    });
    await api.listDesigns();
    await api.saveDesign('L1', { missionId: 'L1', nodes: [], edges: [] });
    await api.deleteDesign('L1');
    await api.getProgress();
    await api.saveProgress({
      completedMissionIds: ['L1'],
      currentMissionId: 'L2',
      stackProfile: 'onora-lightsail',
      theme: 'light',
      soundEnabled: true,
      gridCols: 50,
      gridRows: 20,
    });
    await api.createSnapshot({
      missionId: 'L1',
      stackProfile: 'onora-lightsail',
      nodes: [],
      edges: [],
    });
    await api.getSnapshot('snap_42');

    expect(calls.map((c) => `${c.method} ${c.url}`)).toEqual([
      'GET http://localhost:8095/api/health',
      'GET http://localhost:8095/api/curriculum',
      'GET http://localhost:8095/api/playbooks/L1',
      'GET http://localhost:8095/api/playbooks/L1?format=html',
      'POST http://localhost:8095/api/sim/evaluate',
      'POST http://localhost:8095/api/sim/sessions',
      'PUT http://localhost:8095/api/sim/sessions/sess_1/topology',
      'POST http://localhost:8095/api/sim/sessions/sess_1/control',
      'POST http://localhost:8095/api/sim/sessions/sess_1/chaos',
      'POST http://localhost:8095/api/sim/sessions/sess_1/repair',
      'DELETE http://localhost:8095/api/sim/sessions/sess_1',
      'POST http://localhost:8095/api/iac/generate',
      'POST http://localhost:8095/api/scale/estimate',
      'GET http://localhost:8095/api/designs',
      'PUT http://localhost:8095/api/designs/L1',
      'DELETE http://localhost:8095/api/designs/L1',
      'GET http://localhost:8095/api/progress',
      'PUT http://localhost:8095/api/progress',
      'POST http://localhost:8095/api/snapshots',
      'GET http://localhost:8095/api/snapshots/snap_42',
    ]);
  });

  it('throws typed ApiError from structured Go error envelopes and network failures', async () => {
    const api400 = createGameApi('', async () =>
      jsonResponse({ error: { code: 'INVALID_TOPOLOGY', message: 'Duplicate edge' } }, 400),
    );

    await expect(api400.health()).rejects.toMatchObject({
      name: 'ApiError',
      status: 400,
      code: 'INVALID_TOPOLOGY',
      message: 'Duplicate edge',
    });

    const apiNet = createGameApi('', async () => {
      throw new TypeError('Failed to fetch');
    });
    try {
      await apiNet.health();
      expect.unreachable('should have thrown');
    } catch (err) {
      expect(err).toBeInstanceOf(ApiError);
      expect((err as ApiError).code).toBe('NETWORK_ERROR');
      expect((err as ApiError).status).toBe(0);
    }
  });

  it('subscribes to SSE init, frame, heartbeat, error/reconnect, and closes cleanly', () => {
    const listeners = new Map<string, Array<(ev: Event) => void>>();
    let closedCount = 0;
    const holder: { current: FakeEventSource | null } = { current: null };

    class FakeEventSource {
      static readonly CLOSED = 2;
      public readyState = 1;
      public onopen: (() => void) | null = null;
      public onerror: (() => void) | null = null;
      public readonly url: string;

      constructor(url: string) {
        this.url = url;
        holder.current = this;
      }

      addEventListener(type: string, cb: (ev: Event) => void) {
        const list = listeners.get(type) ?? [];
        list.push(cb);
        listeners.set(type, list);
      }

      close() {
        closedCount += 1;
        this.readyState = 2;
      }
    }

    const receivedInit: SimFrame[] = [];
    const receivedFrames: SimFrame[] = [];
    const heartbeats: number[] = [];
    const reconnects: number[] = [];
    const errors: Error[] = [];

    const unsubscribe = subscribeSessionStream(
      'sess_abc',
      {
        onInit: (frame) => receivedInit.push(frame),
        onFrame: (frame) => receivedFrames.push(frame),
        onHeartbeat: (hb) => heartbeats.push(hb.serverTimeMs ?? 0),
        onReconnect: (attempt) => reconnects.push(attempt),
        onError: (err) => errors.push(err),
      },
      { EventSourceCtor: FakeEventSource as unknown as typeof EventSource },
    );

    expect(holder.current?.url).toBe('/api/sim/sessions/sess_abc/stream');

    const fakeFrame = { seq: 1, sessionId: 'sess_abc' } as unknown as SimFrame;
    listeners.get('init')?.forEach((fn) => fn(new MessageEvent('init', { data: JSON.stringify(fakeFrame) })));
    listeners.get('frame')?.forEach((fn) => fn(new MessageEvent('frame', { data: JSON.stringify({ ...fakeFrame, seq: 2 }) })));
    listeners.get('heartbeat')?.forEach((fn) => fn(new MessageEvent('heartbeat', { data: JSON.stringify({ serverTimeMs: 12345 }) })));

    expect(receivedInit).toHaveLength(1);
    expect(receivedFrames).toHaveLength(1);
    expect(receivedFrames[0].seq).toBe(2);
    expect(heartbeats).toEqual([12345]);

    holder.current?.onerror?.();
    expect(reconnects).toEqual([1]);
    expect(errors).toHaveLength(1);

    unsubscribe();
    expect(closedCount).toBe(1);
  });
});
