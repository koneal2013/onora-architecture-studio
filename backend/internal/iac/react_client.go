package iac

import (
	"fmt"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func generateReactClient(
	mission MissionContext,
	profile model.StackProfileId,
	stack model.IacStackOption,
	provider model.IacProviderSummary,
	topo topologySummary,
) string {
	var b strings.Builder

	fmt.Fprintf(&b, "// ============================================================================\n")
	fmt.Fprintf(&b, "// STACK: %s (%s)\n", stack.Label, stack.Filename)
	fmt.Fprintf(&b, "// Lesson: %s · %s | Profile: %s\n", mission.Code, mission.Title, provider.StackName)
	fmt.Fprintf(&b, "// Topology: %d components · %d connections\n", len(topo.items), topo.connectionCount)
	fmt.Fprintf(&b, "// ============================================================================\n\n")

	if len(topo.items) == 0 {
		b.WriteString("// No infrastructure components placed yet.\n")
		b.WriteString("// Place Go API, Cache, CDN, or Ask Onora SSE nodes to emit a tailored React 19 client.\n")
		b.WriteString("export const API_BASE_URL = '/api';\n")
		return b.String()
	}

	hasCDN := topo.has(model.NodeCDN)
	hasCache := topo.has(model.NodeCache)
	hasReplica := topo.has(model.NodeReadReplica)
	hasGateway := topo.has(model.NodeGateway)
	hasSSE := topo.has(model.NodeWSGateway)
	hasWriteStore := topo.has(model.NodeSQLDB) || topo.has(model.NodeShardedDB) || topo.has(model.NodeQueue)
	hasChunker := topo.has(model.NodeChunker) || topo.has(model.NodeObjectStorage)

	cacheStrategy := "cache-aside"
	staleTimeMs := 30_000
	if c, ok := topo.first(model.NodeCache); ok {
		cacheStrategy = defaultStr(c.cfg.CacheStrategy, "cache-aside")
		switch cacheStrategy {
		case "write-through":
			staleTimeMs = 60_000
		case "read-through":
			staleTimeMs = 45_000
		default:
			staleTimeMs = 30_000
		}
	}

	rateLimitRps := 900
	if gw, ok := topo.first(model.NodeGateway); ok {
		rateLimitRps = effectiveRateLimitRps(gw.cfg)
	}

	chunkFactor := 4
	if ch, ok := topo.first(model.NodeChunker); ok {
		chunkFactor = effectiveChunkFactor(ch.cfg)
	}

	b.WriteString("import { useCallback, useEffect, useRef, useState } from 'react';\n")
	if hasCache || hasReplica {
		b.WriteString("import { QueryClient } from '@tanstack/react-query';\n")
	}
	b.WriteString("\n")

	b.WriteString("export const ONORA_CLIENT_CONFIG = {\n")
	fmt.Fprintf(&b, "  profile: %q,\n", profile)
	b.WriteString("  apiOrigin: import.meta.env.VITE_ONORA_API_URL ?? '/api',\n")
	if hasCDN {
		b.WriteString("  cdnOrigin: import.meta.env.VITE_ONORA_CDN_URL ?? 'https://cdn.onora.health',\n")
	}
	if hasSSE {
		b.WriteString("  aiStreamOrigin: import.meta.env.VITE_ONORA_AI_URL ?? '/ai',\n")
	}
	if hasGateway {
		fmt.Fprintf(&b, "  gatewayBudgetRps: %d,\n", rateLimitRps)
	}
	if hasChunker {
		fmt.Fprintf(&b, "  uploadChunkConcurrency: %d,\n", chunkFactor)
	}
	b.WriteString("} as const;\n\n")

	if hasCDN {
		b.WriteString("/** Resolve immutable lab PDFs and React SPA assets through the Edge CDN. */\n")
		b.WriteString("export function assetUrl(path: string): string {\n")
		b.WriteString("  const normalized = path.startsWith('/') ? path : `/${path}`;\n")
		b.WriteString("  return `${ONORA_CLIENT_CONFIG.cdnOrigin}${normalized}`;\n")
		b.WriteString("}\n\n")
	}

	if hasCache || hasReplica {
		fmt.Fprintf(&b, "/** TanStack Query client tuned for server %s (and read-replica SWR). */\n", cacheStrategy)
		b.WriteString("export const onoraQueryClient = new QueryClient({\n")
		b.WriteString("  defaultOptions: {\n")
		b.WriteString("    queries: {\n")
		fmt.Fprintf(&b, "      staleTime: %d, // Reuses cached chart & vitality reads before background SWR\n", staleTimeMs)
		b.WriteString("      gcTime: 5 * 60_000,\n")
		b.WriteString("      refetchOnWindowFocus: false,\n")
		b.WriteString("      retry: (failureCount, err) => !(err instanceof ApiClientError && err.status === 429) && failureCount < 2,\n")
		b.WriteString("    },\n")
		b.WriteString("  },\n")
		b.WriteString("});\n\n")
		b.WriteString("/** Tenant-scoped query keys ensure sign-out/member switches never leak PHI across caches. */\n")
		b.WriteString("export const queryKeys = {\n")
		b.WriteString("  vitality: (viewerId: string, memberId: string) => ['onora', viewerId, 'vitality', memberId] as const,\n")
		b.WriteString("  roster: (viewerId: string, role: string) => ['onora', viewerId, 'roster', role] as const,\n")
		b.WriteString("};\n\n")
	}

	// Calibrated error class
	b.WriteString("export class ApiClientError extends Error {\n")
	b.WriteString("  readonly status: number;\n")
	b.WriteString("  readonly code: string;\n")
	b.WriteString("  readonly retryAfterSec?: number;\n\n")
	b.WriteString("  constructor(status: number, code: string, message: string, retryAfterSec?: number) {\n")
	b.WriteString("    super(message);\n")
	b.WriteString("    this.name = 'ApiClientError';\n")
	b.WriteString("    this.status = status;\n")
	b.WriteString("    this.code = code;\n")
	b.WriteString("    this.retryAfterSec = retryAfterSec;\n")
	b.WriteString("  }\n")
	b.WriteString("}\n\n")

	// Core fetch wrapper
	b.WriteString("export async function onoraFetch<T>(path: string, init: RequestInit = {}): Promise<T> {\n")
	b.WriteString("  const url = `${ONORA_CLIENT_CONFIG.apiOrigin}${path}`;\n")
	if hasGateway {
		b.WriteString("  for (let attempt = 0; attempt < 3; attempt += 1) {\n")
		b.WriteString("    const res = await fetch(url, {\n")
		b.WriteString("      ...init,\n")
		b.WriteString("      headers: { Accept: 'application/json', 'Content-Type': 'application/json', ...init.headers },\n")
		b.WriteString("    });\n")
		b.WriteString("    if (res.status === 429 && attempt < 2) {\n")
		b.WriteString("      const retryAfter = Number(res.headers.get('Retry-After') ?? '1');\n")
		b.WriteString("      const jitterMs = Math.round(Math.random() * 180);\n")
		b.WriteString("      await new Promise((resolve) => setTimeout(resolve, retryAfter * 1000 + jitterMs));\n")
		b.WriteString("      continue;\n")
		b.WriteString("    }\n")
		b.WriteString("    if (!res.ok) {\n")
		b.WriteString("      throw new ApiClientError(res.status, 'request_failed', `Request failed (${res.status})`);\n")
		b.WriteString("    }\n")
		b.WriteString("    return (await res.json()) as T;\n")
		b.WriteString("  }\n")
		b.WriteString("  throw new ApiClientError(429, 'rate_limited', 'Clinic API temporarily throttled. Retry shortly.');\n")
	} else {
		b.WriteString("  const res = await fetch(url, {\n")
		b.WriteString("    ...init,\n")
		b.WriteString("    headers: { Accept: 'application/json', 'Content-Type': 'application/json', ...init.headers },\n")
		b.WriteString("  });\n")
		b.WriteString("  if (!res.ok) {\n")
		b.WriteString("    throw new ApiClientError(res.status, 'request_failed', `Request failed (${res.status})`);\n")
		b.WriteString("  }\n")
		b.WriteString("  return (await res.json()) as T;\n")
	}
	b.WriteString("}\n\n")

	// useClinicalRead (Onora's real monotonic sequence + AbortController + scope guard)
	b.WriteString("/**\n")
	b.WriteString(" * Mirrors Onora Care Portal's useClinicalRead:\n")
	b.WriteString(" * Combines AbortController with a monotonic sequence guard and scope key so late\n")
	b.WriteString(" * in-flight responses after patient switching or sign-out are always discarded.\n")
	b.WriteString(" */\n")
	b.WriteString("export function useClinicalRead<T>(scopeKey: string | null, loader: (signal: AbortSignal) => Promise<T>) {\n")
	b.WriteString("  const seqRef = useRef(0);\n")
	b.WriteString("  const activeScopeRef = useRef<string | null>(scopeKey);\n")
	b.WriteString("  const [state, setState] = useState<{ data: T | null; loading: boolean; error: string | null }>({\n")
	b.WriteString("    data: null,\n")
	b.WriteString("    loading: Boolean(scopeKey),\n")
	b.WriteString("    error: null,\n")
	b.WriteString("  });\n\n")
	b.WriteString("  useEffect(() => {\n")
	b.WriteString("    activeScopeRef.current = scopeKey;\n")
	b.WriteString("    if (!scopeKey) {\n")
	b.WriteString("      setState({ data: null, loading: false, error: null });\n")
	b.WriteString("      return;\n")
	b.WriteString("    }\n")
	b.WriteString("    const reqSeq = ++seqRef.current;\n")
	b.WriteString("    const controller = new AbortController();\n")
	b.WriteString("    setState((prev) => ({ ...prev, loading: true, error: null }));\n")
	b.WriteString("    loader(controller.signal)\n")
	b.WriteString("      .then((data) => {\n")
	b.WriteString("        if (seqRef.current !== reqSeq || activeScopeRef.current !== scopeKey) return;\n")
	b.WriteString("        setState({ data, loading: false, error: null });\n")
	b.WriteString("      })\n")
	b.WriteString("      .catch((err: unknown) => {\n")
	b.WriteString("        if (controller.signal.aborted || seqRef.current !== reqSeq) return;\n")
	b.WriteString("        setState({ data: null, loading: false, error: err instanceof Error ? err.message : 'Unable to load chart' });\n")
	b.WriteString("      });\n")
	b.WriteString("    return () => controller.abort();\n")
	b.WriteString("  }, [scopeKey, loader]);\n\n")
	b.WriteString("  return state;\n")
	b.WriteString("}\n\n")

	if hasWriteStore {
		b.WriteString("export interface OptimisticMutationOptions<TBody> {\n")
		b.WriteString("  path: string;\n")
		b.WriteString("  body: TBody;\n")
		b.WriteString("  expectedVersion: number;\n")
		b.WriteString("  requestId?: string;\n")
		b.WriteString("}\n\n")
		b.WriteString("/** Idempotent write with X-Request-Id and optimistic conflict detection (MealWorkspaceController pattern). */\n")
		b.WriteString("export async function mutateIdempotent<TBody, TRes>(opts: OptimisticMutationOptions<TBody>): Promise<TRes> {\n")
		b.WriteString("  const requestId = opts.requestId ?? crypto.randomUUID();\n")
		b.WriteString("  try {\n")
		b.WriteString("    return await onoraFetch<TRes>(opts.path, {\n")
		b.WriteString("      method: 'PUT',\n")
		b.WriteString("      headers: {\n")
		b.WriteString("        'X-Request-Id': requestId,\n")
		b.WriteString("        'If-Match': String(opts.expectedVersion),\n")
		b.WriteString("      },\n")
		b.WriteString("      body: JSON.stringify({ ...opts.body, requestId, expectedVersion: opts.expectedVersion }),\n")
		b.WriteString("    });\n")
		b.WriteString("  } catch (err) {\n")
		b.WriteString("    if (err instanceof ApiClientError && err.status === 409) {\n")
		b.WriteString("      throw new ApiClientError(409, 'version_conflict', 'Another clinician updated this record. Review latest before saving.');\n")
		b.WriteString("    }\n")
		b.WriteString("    throw err;\n")
		b.WriteString("  }\n")
		b.WriteString("}\n\n")
	}

	if hasChunker {
		fmt.Fprintf(&b, "/** Splits heavy wearable/lab uploads into %d-part idempotent chunks. */\n", chunkFactor)
		b.WriteString("export async function uploadLabBatchChunked(memberId: string, file: Blob, signal?: AbortSignal): Promise<void> {\n")
		fmt.Fprintf(&b, "  const totalChunks = %d;\n", chunkFactor)
		b.WriteString("  const chunkSize = Math.ceil(file.size / totalChunks);\n")
		b.WriteString("  const uploadId = crypto.randomUUID();\n")
		b.WriteString("  for (let i = 0; i < totalChunks; i += 1) {\n")
		b.WriteString("    const slice = file.slice(i * chunkSize, (i + 1) * chunkSize);\n")
		b.WriteString("    await fetch(`${ONORA_CLIENT_CONFIG.apiOrigin}/v1/ingest/wearables`, {\n")
		b.WriteString("      method: 'POST',\n")
		b.WriteString("      signal,\n")
		b.WriteString("      headers: { 'X-Upload-Id': uploadId, 'X-Chunk-Index': String(i), 'X-Member-Id': memberId },\n")
		b.WriteString("      body: slice,\n")
		b.WriteString("    });\n")
		b.WriteString("  }\n")
		b.WriteString("}\n\n")
	}

	if hasSSE {
		b.WriteString("export interface SSEFrame {\n")
		b.WriteString("  event: string;\n")
		b.WriteString("  data: string;\n")
		b.WriteString("}\n\n")
		b.WriteString("/** Incremental SSE chunk parser handling arbitrary byte splits and CRLF frames (apps/mobile pattern). */\n")
		b.WriteString("export async function parseSSEStream(\n")
		b.WriteString("  stream: ReadableStream<Uint8Array>,\n")
		b.WriteString("  onFrame: (frame: SSEFrame) => void,\n")
		b.WriteString("): Promise<void> {\n")
		b.WriteString("  const reader = stream.getReader();\n")
		b.WriteString("  const decoder = new TextDecoder();\n")
		b.WriteString("  let buffer = '';\n")
		b.WriteString("  while (true) {\n")
		b.WriteString("    const { value, done } = await reader.read();\n")
		b.WriteString("    if (done) break;\n")
		b.WriteString("    buffer += decoder.decode(value, { stream: true }).replace(/\\r\\n/g, '\\n');\n")
		b.WriteString("    let boundary = buffer.indexOf('\\n\\n');\n")
		b.WriteString("    while (boundary !== -1) {\n")
		b.WriteString("      const raw = buffer.slice(0, boundary);\n")
		b.WriteString("      buffer = buffer.slice(boundary + 2);\n")
		b.WriteString("      let event = 'message';\n")
		b.WriteString("      const dataLines: string[] = [];\n")
		b.WriteString("      for (const line of raw.split('\\n')) {\n")
		b.WriteString("        if (line.startsWith('event:')) event = line.slice(6).trim();\n")
		b.WriteString("        if (line.startsWith('data:')) dataLines.push(line.slice(5).trimStart());\n")
		b.WriteString("      }\n")
		b.WriteString("      if (dataLines.length > 0) onFrame({ event, data: dataLines.join('\\n') });\n")
		b.WriteString("      boundary = buffer.indexOf('\\n\\n');\n")
		b.WriteString("    }\n")
		b.WriteString("  }\n")
		b.WriteString("}\n\n")
		b.WriteString("export function useAskOnoraStream() {\n")
		b.WriteString("  const [output, setOutput] = useState('');\n")
		b.WriteString("  const [guardrailNotice, setGuardrailNotice] = useState<string | null>(null);\n")
		b.WriteString("  const send = useCallback(async (prompt: string, signal?: AbortSignal) => {\n")
		b.WriteString("    setOutput('');\n")
		b.WriteString("    setGuardrailNotice(null);\n")
		b.WriteString("    const res = await fetch(`${ONORA_CLIENT_CONFIG.aiStreamOrigin}/chat/stream`, {\n")
		b.WriteString("      method: 'POST',\n")
		b.WriteString("      headers: { 'Content-Type': 'application/json', Accept: 'text/event-stream' },\n")
		b.WriteString("      body: JSON.stringify({ prompt }),\n")
		b.WriteString("      signal,\n")
		b.WriteString("    });\n")
		b.WriteString("    if (!res.body) return;\n")
		b.WriteString("    await parseSSEStream(res.body, (frame) => {\n")
		b.WriteString("      if (frame.event === 'guardrail') {\n")
		b.WriteString("        setGuardrailNotice('Coach Taylor will review this clinical question directly.');\n")
		b.WriteString("      } else if (frame.event === 'delta') {\n")
		b.WriteString("        const parsed = JSON.parse(frame.data) as { text?: string };\n")
		b.WriteString("        if (parsed.text) setOutput((prev) => `${prev}${prev ? ' ' : ''}${parsed.text}`);\n")
		b.WriteString("      }\n")
		b.WriteString("    });\n")
		b.WriteString("  }, []);\n")
		b.WriteString("  return { output, guardrailNotice, send };\n")
		b.WriteString("}\n\n")
	}

	fmt.Fprintf(&b, "// Verify & build: %s\n", stack.DeployCommand)
	return b.String()
}
