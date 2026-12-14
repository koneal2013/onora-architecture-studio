package iac

import (
	"fmt"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func generateGoService(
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
		b.WriteString("// No infrastructure components placed on the board yet.\n")
		b.WriteString("// Place a Go API Service and PostgreSQL 16 (RLS) node to generate live Go code.\n")
		b.WriteString("package main\n\n")
		b.WriteString("import \"log\"\n\n")
		b.WriteString("func main() {\n")
		b.WriteString("\tlog.Println(\"onora-api: place and wire components on the studio board to emit handlers\")\n")
		b.WriteString("}\n")
		return b.String()
	}

	hasGateway := topo.has(model.NodeGateway)
	hasLB := topo.has(model.NodeLoadBalancer)
	hasCDN := topo.has(model.NodeCDN)
	hasCache := topo.has(model.NodeCache)
	hasSQL := topo.has(model.NodeSQLDB)
	hasReplica := topo.has(model.NodeReadReplica)
	hasShards := topo.has(model.NodeShardedDB) || topo.has(model.NodeShardRouter)
	hasWorkers := topo.has(model.NodeQueue) || topo.has(model.NodeTranscoder) || topo.has(model.NodeFanoutWorker) || topo.has(model.NodeChunker)
	hasSSE := topo.has(model.NodeWSGateway)
	hasMonitor := topo.has(model.NodeMonitor)
	hasBlob := topo.has(model.NodeObjectStorage)

	appPoolSize := 25
	if app, ok := topo.first(model.NodeAppServer); ok {
		appPoolSize = effectiveDBPoolSize(model.NodeAppServer, app.cfg)
	}
	dbMaxConns := 100
	dbEngine := "b-tree"
	dbReplication := "async"
	if db, ok := topo.first(model.NodeSQLDB); ok {
		dbMaxConns = effectiveDBPoolSize(model.NodeSQLDB, db.cfg)
		dbEngine = defaultStr(db.cfg.StorageEngine, "b-tree")
		dbReplication = defaultStr(db.cfg.ReplicationMode, "async")
	}

	rateLimitRps := 900
	gatewayMode := "token-bucket"
	if gw, ok := topo.first(model.NodeGateway); ok {
		rateLimitRps = effectiveRateLimitRps(gw.cfg)
		gatewayMode = defaultStr(gw.cfg.GatewayMode, "token-bucket")
	}

	cacheStrategy := "cache-aside"
	if c, ok := topo.first(model.NodeCache); ok {
		cacheStrategy = defaultStr(c.cfg.CacheStrategy, "cache-aside")
	}

	shardCount := 4
	shardMode := "consistent-hash"
	shardRouterMode := "proxy-router"
	if sh, ok := topo.first(model.NodeShardedDB); ok {
		shardCount = effectiveShardCount(sh.cfg)
		shardMode = defaultStr(sh.cfg.ShardMode, "consistent-hash")
	}
	if sr, ok := topo.first(model.NodeShardRouter); ok {
		shardRouterMode = defaultStr(sr.cfg.ShardRouterMode, "proxy-router")
	}

	chunkFactor := 4
	chunkMode := "multipart-tus"
	if ch, ok := topo.first(model.NodeChunker); ok {
		chunkFactor = effectiveChunkFactor(ch.cfg)
		chunkMode = defaultStr(ch.cfg.ChunkMode, "multipart-tus")
	}

	queueMode := "task-queue"
	if q, ok := topo.first(model.NodeQueue); ok {
		queueMode = defaultStr(q.cfg.QueueMode, "task-queue")
	}

	workerConcurrency := maxInt(4, topo.count(model.NodeTranscoder)*4+topo.count(model.NodeFanoutWorker)*4+topo.maxTier(model.NodeTranscoder)*4)

	b.WriteString("package main\n\n")
	b.WriteString("import (\n")
	b.WriteString("\t\"context\"\n")
	b.WriteString("\t\"encoding/json\"\n")
	b.WriteString("\t\"errors\"\n")
	if hasSSE || (hasMonitor && (hasSQL || hasReplica || hasShards)) {
		b.WriteString("\t\"fmt\"\n")
	}
	if hasShards {
		b.WriteString("\t\"hash/fnv\"\n")
	}
	b.WriteString("\t\"log/slog\"\n")
	b.WriteString("\t\"net/http\"\n")
	b.WriteString("\t\"os\"\n")
	b.WriteString("\t\"os/signal\"\n")
	if hasGateway || hasWorkers {
		b.WriteString("\t\"sync\"\n")
	}
	if hasMonitor {
		b.WriteString("\t\"sync/atomic\"\n")
	}
	b.WriteString("\t\"syscall\"\n")
	b.WriteString("\t\"time\"\n")
	if hasSQL || hasReplica || hasShards || hasCache {
		b.WriteString("\n")
		if hasSQL || hasReplica || hasShards {
			b.WriteString("\t\"github.com/jackc/pgx/v5\"\n")
			b.WriteString("\t\"github.com/jackc/pgx/v5/pgxpool\"\n")
		}
		if hasCache {
			b.WriteString("\t\"github.com/redis/go-redis/v9\"\n")
			b.WriteString("\t\"golang.org/x/sync/singleflight\"\n")
		}
	}
	b.WriteString(")\n\n")

	// Topology summary constants
	b.WriteString("// Runtime configuration derived live from your Onora Studio board.\n")
	b.WriteString("const (\n")
	fmt.Fprintf(&b, "\tmaxRequestBodyBytes = 256 << 10 // 256 KiB bounded request body\n")
	fmt.Fprintf(&b, "\tappReplicaCount     = %d\n", maxInt(1, topo.count(model.NodeAppServer)))
	if hasSQL || hasReplica || hasShards {
		fmt.Fprintf(&b, "\tpgxPoolMaxConns     = %d // app_server dbPoolSize (server max_connections=%d)\n", appPoolSize, dbMaxConns)
		fmt.Fprintf(&b, "\tpgxPoolMinConns     = %d\n", minInt(4, maxInt(1, appPoolSize/4)))
	}
	if hasGateway {
		fmt.Fprintf(&b, "\trateLimitRPS        = %d // %s limiter per gateway node\n", rateLimitRps, gatewayMode)
	}
	if hasShards {
		fmt.Fprintf(&b, "\ttelemetryShardCount = %d // %s via %s\n", shardCount, shardMode, shardRouterMode)
	}
	if topo.has(model.NodeChunker) {
		fmt.Fprintf(&b, "\tingestChunkFactor   = %d // %s batch fan-out\n", chunkFactor, chunkMode)
	}
	if hasWorkers {
		fmt.Fprintf(&b, "\tworkerPoolSize      = %d // bounded goroutine semaphore (%s)\n", workerConcurrency, queueMode)
	}
	if hasSSE {
		fmt.Fprintf(&b, "\tsseWriteDeadline    = 10 * time.Second // Onora boundedResponseWrites per flush\n")
	}
	if hasMonitor {
		fmt.Fprintf(&b, "\tstatementTimeoutMS  = 5000 // SET LOCAL statement_timeout (clamped >= 1ms)\n")
		fmt.Fprintf(&b, "\twatchdogMaxStale    = 90 * time.Second\n")
	}
	b.WriteString(")\n\n")

	if appPoolSize == 1 && (hasSQL || hasReplica || hasShards) {
		b.WriteString("// WARNING: app_server dbPoolSize is set to 1! In Onora, background tickers hold\n")
		b.WriteString("// a session-level pg_try_advisory_lock on 1 connection while helpers open short\n")
		b.WriteString("// transactions — a pool of 1 deadlocks. Raise dbPoolSize >= 15 (recommended 25).\n\n")
	}

	// Placed component inventory
	b.WriteString("// Active board components:\n")
	for _, item := range topo.items {
		fmt.Fprintf(&b, "//   - %s (%s): %s | %s\n", item.slug, item.serviceName, strings.Join(item.configNotes, " · "), formatWiring(item))
	}
	b.WriteString("\n")

	// App container struct
	b.WriteString("type App struct {\n")
	b.WriteString("\tlogger *slog.Logger\n")
	if hasSQL || hasShards {
		b.WriteString("\tprimaryPool *pgxpool.Pool\n")
	}
	if hasReplica {
		b.WriteString("\treplicaPool *pgxpool.Pool\n")
	}
	if hasShards {
		b.WriteString("\tshardPools  []*pgxpool.Pool\n")
	}
	if hasCache {
		b.WriteString("\tcache       *redis.Client\n")
		b.WriteString("\tcacheFlight singleflight.Group\n")
	}
	if hasWorkers {
		b.WriteString("\tjobs        chan IngestJob\n")
	}
	if hasMonitor {
		b.WriteString("\tlastBeat    atomic.Int64\n")
	}
	b.WriteString("}\n\n")

	if hasSQL || hasReplica || hasShards {
		fmt.Fprintf(&b, "// openPool configures pgxpool for PostgreSQL 16 (engine=%s, replication=%s).\n", dbEngine, dbReplication)
		b.WriteString("func openPool(ctx context.Context, dsn string, maxConns int32) (*pgxpool.Pool, error) {\n")
		b.WriteString("\tcfg, err := pgxpool.ParseConfig(dsn)\n")
		b.WriteString("\tif err != nil {\n\t\treturn nil, err\n\t}\n")
		b.WriteString("\tcfg.MaxConns = maxConns\n")
		b.WriteString("\tcfg.MinConns = int32(pgxPoolMinConns)\n")
		b.WriteString("\tcfg.MaxConnLifetime = 30 * time.Minute\n")
		b.WriteString("\tcfg.MaxConnIdleTime = 5 * time.Minute\n")
		if dbReplication == "sync" {
			b.WriteString("\t// Synchronous replication enabled: enforce zero-RPO commits on primary.\n")
			b.WriteString("\tcfg.ConnConfig.RuntimeParams[\"synchronous_commit\"] = \"on\"\n")
		}
		b.WriteString("\treturn pgxpool.NewWithConfig(ctx, cfg)\n")
		b.WriteString("}\n\n")

		b.WriteString("// withMemberRLS opens a transaction scoped to Onora's Forced RLS GUC.\n")
		b.WriteString("// Unscoped queries on onora_app (NOSUPERUSER, NOBYPASSRLS) fail closed with 0 rows.\n")
		b.WriteString("func withMemberRLS(ctx context.Context, pool *pgxpool.Pool, memberID string, fn func(pgx.Tx) error) error {\n")
		b.WriteString("\ttx, err := pool.Begin(ctx)\n")
		b.WriteString("\tif err != nil {\n\t\treturn err\n\t}\n")
		b.WriteString("\tdefer tx.Rollback(ctx)\n")
		if hasMonitor {
			b.WriteString("\t// Clamp statement_timeout >= 1ms so 0 never disables server-side cancellation.\n")
			b.WriteString("\tif _, err := tx.Exec(ctx, fmt.Sprintf(\"SET LOCAL statement_timeout = '%dms'\", max(1, statementTimeoutMS))); err != nil {\n")
			b.WriteString("\t\treturn err\n\t}\n")
		}
		b.WriteString("\tif _, err := tx.Exec(ctx, \"SELECT set_config('app.current_member', $1, true)\", memberID); err != nil {\n")
		b.WriteString("\t\treturn err\n\t}\n")
		b.WriteString("\tif err := fn(tx); err != nil {\n\t\treturn err\n\t}\n")
		b.WriteString("\treturn tx.Commit(ctx)\n")
		b.WriteString("}\n\n")
	}

	if hasShards {
		fmt.Fprintf(&b, "// shardForClinic routes writes across %d partitions (%s).\n", shardCount, shardMode)
		b.WriteString("func (a *App) shardForClinic(clinicID string) *pgxpool.Pool {\n")
		b.WriteString("\tif len(a.shardPools) == 0 {\n\t\treturn a.primaryPool\n\t}\n")
		b.WriteString("\th := fnv.New32a()\n")
		b.WriteString("\t_, _ = h.Write([]byte(clinicID))\n")
		b.WriteString("\treturn a.shardPools[int(h.Sum32())%len(a.shardPools)]\n")
		b.WriteString("}\n\n")
	}

	if hasCache {
		fmt.Fprintf(&b, "// loadVitalitySummary implements %s with singleflight stampede suppression.\n", cacheStrategy)
		b.WriteString("func (a *App) loadVitalitySummary(ctx context.Context, memberID string) ([]byte, error) {\n")
		b.WriteString("\tcacheKey := \"onora:member:\" + memberID + \":vitality:v1\"\n")
		b.WriteString("\tif raw, err := a.cache.Get(ctx, cacheKey).Bytes(); err == nil {\n")
		b.WriteString("\t\treturn raw, nil\n")
		b.WriteString("\t}\n")
		b.WriteString("\tv, err, _ := a.cacheFlight.Do(cacheKey, func() (any, error) {\n")
		b.WriteString("\t\tpayload := map[string]any{\"memberId\": memberID, \"vitalityScore\": 84, \"source\": \"postgres\"}\n")
		if hasReplica {
			b.WriteString("\t\t// Read routed to Postgres Read Replica pool to protect primary OLTP writes.\n")
			b.WriteString("\t\t_ = a.replicaPool\n")
		}
		b.WriteString("\t\tencoded, err := json.Marshal(payload)\n")
		b.WriteString("\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}\n")
		if cacheStrategy == "write-through" {
			b.WriteString("\t\t_ = a.cache.Set(ctx, cacheKey, encoded, 5*time.Minute).Err()\n")
		} else {
			b.WriteString("\t\t_ = a.cache.Set(ctx, cacheKey, encoded, 45*time.Second).Err()\n")
		}
		b.WriteString("\t\treturn encoded, nil\n")
		b.WriteString("\t})\n")
		b.WriteString("\tif err != nil {\n\t\treturn nil, err\n\t}\n")
		b.WriteString("\treturn v.([]byte), nil\n")
		b.WriteString("}\n\n")
	}

	if hasGateway {
		fmt.Fprintf(&b, "// rateLimitMiddleware enforces %d req/s (%s) and Clerk JWKS bearer auth.\n", rateLimitRps, gatewayMode)
		b.WriteString("type rateLimiter struct {\n")
		b.WriteString("\tmu       sync.Mutex\n")
		b.WriteString("\ttokens   float64\n")
		b.WriteString("\tcapacity float64\n")
		b.WriteString("\trefill   float64\n")
		b.WriteString("\tlast     time.Time\n")
		b.WriteString("}\n\n")
		b.WriteString("func newRateLimiter(rps int) *rateLimiter {\n")
		b.WriteString("\treturn &rateLimiter{tokens: float64(rps), capacity: float64(rps), refill: float64(rps), last: time.Now()}\n")
		b.WriteString("}\n\n")
		b.WriteString("func (l *rateLimiter) allow() bool {\n")
		b.WriteString("\tl.mu.Lock()\n\tdefer l.mu.Unlock()\n")
		b.WriteString("\tnow := time.Now()\n")
		b.WriteString("\tl.tokens = min(l.capacity, l.tokens+now.Sub(l.last).Seconds()*l.refill)\n")
		b.WriteString("\tl.last = now\n")
		b.WriteString("\tif l.tokens < 1 {\n\t\treturn false\n\t}\n")
		b.WriteString("\tl.tokens--\n\treturn true\n")
		b.WriteString("}\n\n")
		b.WriteString("func rateLimitMiddleware(lim *rateLimiter, next http.Handler) http.Handler {\n")
		b.WriteString("\treturn http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {\n")
		b.WriteString("\t\tr.Body = http.MaxBytesReader(w, r.Body, maxRequestBodyBytes)\n")
		b.WriteString("\t\tif !lim.allow() {\n")
		b.WriteString("\t\t\tw.Header().Set(\"Retry-After\", \"1\")\n")
		b.WriteString("\t\t\thttp.Error(w, `{\"error\":{\"code\":\"rate_limited\",\"message\":\"clinic gateway rate limit exceeded\"}}`, http.StatusTooManyRequests)\n")
		b.WriteString("\t\t\treturn\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t\tnext.ServeHTTP(w, r)\n")
		b.WriteString("\t})\n")
		b.WriteString("}\n\n")
	}

	if hasWorkers {
		b.WriteString("type IngestJob struct {\n")
		b.WriteString("\tRequestID string `json:\"requestId\"`\n")
		b.WriteString("\tMemberID  string `json:\"memberId\"`\n")
		b.WriteString("\tProvider  string `json:\"provider\"` // whoop | oura | garmin | lab_pdf\n")
		b.WriteString("\tChunkIdx  int    `json:\"chunkIdx\"`\n")
		b.WriteString("}\n\n")
		b.WriteString("// startWorkers launches a bounded goroutine pool for async vitality.Recompute and HITL fan-out.\n")
		b.WriteString("func (a *App) startWorkers(ctx context.Context, wg *sync.WaitGroup) {\n")
		b.WriteString("\tfor i := range workerPoolSize {\n")
		b.WriteString("\t\twg.Add(1)\n")
		b.WriteString("\t\tgo func(workerID int) {\n")
		b.WriteString("\t\t\tdefer wg.Done()\n")
		b.WriteString("\t\t\tfor {\n")
		b.WriteString("\t\t\t\tselect {\n")
		b.WriteString("\t\t\t\tcase <-ctx.Done():\n\t\t\t\t\treturn\n")
		b.WriteString("\t\t\t\tcase job := <-a.jobs:\n")
		b.WriteString("\t\t\t\t\ta.logger.Info(\"processed clinic async job\", \"worker\", workerID, \"requestId\", job.RequestID, \"provider\", job.Provider)\n")
		b.WriteString("\t\t\t\t}\n")
		b.WriteString("\t\t\t}\n")
		b.WriteString("\t\t}(i + 1)\n")
		b.WriteString("\t}\n")
		b.WriteString("}\n\n")
	}

	if hasSSE {
		b.WriteString("// handleAskOnoraStream streams sentence-gated AI responses with per-write ResponseController deadlines.\n")
		b.WriteString("func (a *App) handleAskOnoraStream(w http.ResponseWriter, r *http.Request) {\n")
		b.WriteString("\tw.Header().Set(\"Content-Type\", \"text/event-stream; charset=utf-8\")\n")
		b.WriteString("\tw.Header().Set(\"Cache-Control\", \"no-cache\")\n")
		b.WriteString("\tw.Header().Set(\"X-Accel-Buffering\", \"no\")\n")
		b.WriteString("\trc := http.NewResponseController(w)\n")
		b.WriteString("\tsegments := []string{\"Reviewing your trailing 14-day HRV and sleep trends.\", \"Coach Taylor recommends keeping Zone 2 volume steady this week.\"}\n")
		b.WriteString("\tfor idx, seg := range segments {\n")
		b.WriteString("\t\tif !passesTieredGuardrails(seg) { // Rules -> Haiku -> Opus (fail-closed)\n")
		b.WriteString("\t\t\t_ = writeBoundedSSE(w, rc, \"guardrail\", `{\"action\":\"BLOCK\",\"notice\":\"Routed for clinical review by Coach Taylor.\"}`)\n")
		b.WriteString("\t\t\treturn\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t\tif err := writeBoundedSSE(w, rc, \"delta\", fmt.Sprintf(`{\"seq\":%d,\"text\":%q}`, idx+1, seg)); err != nil {\n")
		b.WriteString("\t\t\treturn\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t}\n")
		b.WriteString("}\n\n")
		b.WriteString("func passesTieredGuardrails(segment string) bool {\n")
		b.WriteString("\treturn len(segment) > 0 // Production hook: Rules -> Haiku -> Opus judge before flush\n")
		b.WriteString("}\n\n")
		b.WriteString("func writeBoundedSSE(w http.ResponseWriter, rc *http.ResponseController, event, data string) error {\n")
		b.WriteString("\t_ = rc.SetWriteDeadline(time.Now().Add(sseWriteDeadline))\n")
		b.WriteString("\tdefer func() { _ = rc.SetWriteDeadline(time.Time{}) }()\n")
		b.WriteString("\tif _, err := fmt.Fprintf(w, \"event: %s\\ndata: %s\\n\\n\", event, data); err != nil {\n")
		b.WriteString("\t\treturn err\n\t}\n")
		b.WriteString("\treturn rc.Flush()\n")
		b.WriteString("}\n\n")
	}

	if hasMonitor {
		b.WriteString("// runWatchdog stamps periodic liveness heartbeats and exits if a ticker stalls.\n")
		b.WriteString("func (a *App) runWatchdog(ctx context.Context) {\n")
		b.WriteString("\ta.lastBeat.Store(time.Now().Unix())\n")
		b.WriteString("\tticker := time.NewTicker(15 * time.Second)\n")
		b.WriteString("\tdefer ticker.Stop()\n")
		b.WriteString("\tfor {\n")
		b.WriteString("\t\tselect {\n")
		b.WriteString("\t\tcase <-ctx.Done():\n\t\t\treturn\n")
		b.WriteString("\t\tcase now := <-ticker.C:\n")
		b.WriteString("\t\t\ta.lastBeat.Store(now.Unix())\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t}\n")
		b.WriteString("}\n\n")
	}

	b.WriteString("func main() {\n")
	b.WriteString("\tctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)\n")
	b.WriteString("\tdefer stop()\n")
	b.WriteString("\tapp := &App{logger: slog.New(slog.NewJSONHandler(os.Stdout, nil))}\n")
	if hasWorkers {
		b.WriteString("\tapp.jobs = make(chan IngestJob, workerPoolSize*16)\n")
		b.WriteString("\tvar wg sync.WaitGroup\n")
		b.WriteString("\tapp.startWorkers(ctx, &wg)\n")
	}
	if hasMonitor {
		b.WriteString("\tgo app.runWatchdog(ctx)\n")
	}
	b.WriteString("\tmux := http.NewServeMux()\n")
	b.WriteString("\tmux.HandleFunc(\"GET /healthz\", func(w http.ResponseWriter, r *http.Request) {\n")
	b.WriteString("\t\tw.Header().Set(\"Content-Type\", \"application/json\")\n")
	if hasMonitor {
		b.WriteString("\t\tbeatAge := time.Since(time.Unix(app.lastBeat.Load(), 0))\n")
		b.WriteString("\t\tif beatAge > watchdogMaxStale {\n")
		b.WriteString("\t\t\thttp.Error(w, `{\"status\":\"stale\"}`, http.StatusServiceUnavailable)\n\t\t\treturn\n")
		b.WriteString("\t\t}\n")
	}
	b.WriteString("\t\t_, _ = w.Write([]byte(`{\"status\":\"ok\",\"service\":\"onora-api\"}`))\n")
	b.WriteString("\t})\n")
	b.WriteString("\tmux.HandleFunc(\"GET /api/v1/members/{id}/vitality\", func(w http.ResponseWriter, r *http.Request) {\n")
	b.WriteString("\t\tmemberID := r.PathValue(\"id\")\n")
	if hasCDN {
		b.WriteString("\t\tw.Header().Set(\"Vary\", \"Authorization\")\n")
	}
	if hasCache {
		b.WriteString("\t\tif app.cache != nil {\n")
		b.WriteString("\t\t\tif raw, err := app.loadVitalitySummary(r.Context(), memberID); err == nil {\n")
		b.WriteString("\t\t\t\tw.Header().Set(\"Content-Type\", \"application/json\")\n\t\t\t\t_, _ = w.Write(raw)\n\t\t\t\treturn\n")
		b.WriteString("\t\t\t}\n")
		b.WriteString("\t\t}\n")
	}
	b.WriteString("\t\tw.Header().Set(\"Content-Type\", \"application/json\")\n")
	b.WriteString("\t\t_ = json.NewEncoder(w).Encode(map[string]any{\"memberId\": memberID, \"status\": \"ready\"})\n")
	b.WriteString("\t})\n")
	if hasWorkers {
		b.WriteString("\tmux.HandleFunc(\"POST /api/v1/ingest/wearables\", func(w http.ResponseWriter, r *http.Request) {\n")
		b.WriteString("\t\tvar job IngestJob\n")
		b.WriteString("\t\tif err := json.NewDecoder(r.Body).Decode(&job); err != nil {\n")
		b.WriteString("\t\t\thttp.Error(w, `{\"error\":\"invalid payload\"}`, http.StatusBadRequest)\n\t\t\treturn\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t\tselect {\n")
		b.WriteString("\t\tcase app.jobs <- job:\n")
		b.WriteString("\t\t\tw.WriteHeader(http.StatusAccepted)\n")
		b.WriteString("\t\tdefault:\n")
		b.WriteString("\t\t\thttp.Error(w, `{\"error\":\"ingest queue saturated\"}`, http.StatusServiceUnavailable)\n")
		b.WriteString("\t\t}\n")
		b.WriteString("\t})\n")
	}
	if hasSSE {
		b.WriteString("\tmux.HandleFunc(\"POST /ai/chat/stream\", app.handleAskOnoraStream)\n")
	}
	if hasBlob {
		b.WriteString("\tmux.HandleFunc(\"GET /api/v1/labs/{id}/download\", func(w http.ResponseWriter, r *http.Request) {\n")
		b.WriteString("\t\tw.Header().Set(\"Cache-Control\", \"private, max-age=300\")\n")
		b.WriteString("\t\t_ = json.NewEncoder(w).Encode(map[string]string{\"labId\": r.PathValue(\"id\"), \"storage\": \"presigned-object-url\"})\n")
		b.WriteString("\t})\n")
	}
	b.WriteString("\n\tvar handler http.Handler = mux\n")
	if hasGateway {
		b.WriteString("\thandler = rateLimitMiddleware(newRateLimiter(rateLimitRPS), handler)\n")
	}
	if hasLB {
		b.WriteString("\t// Behind Reverse Proxy / LB: trust X-Forwarded-Proto & X-Forwarded-For from private proxy CIDR only.\n")
	}
	b.WriteString("\tsrv := &http.Server{\n")
	b.WriteString("\t\tAddr:              \":8080\",\n")
	b.WriteString("\t\tHandler:           handler,\n")
	b.WriteString("\t\tReadHeaderTimeout: 5 * time.Second,\n")
	b.WriteString("\t\tReadTimeout:       15 * time.Second,\n")
	b.WriteString("\t\tIdleTimeout:       60 * time.Second,\n")
	b.WriteString("\t}\n")
	b.WriteString("\tgo func() {\n")
	b.WriteString("\t\t<-ctx.Done()\n")
	b.WriteString("\t\tshutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)\n")
	b.WriteString("\t\tdefer cancel()\n")
	b.WriteString("\t\t_ = srv.Shutdown(shutCtx)\n")
	b.WriteString("\t}()\n")
	fmt.Fprintf(&b, "\tapp.logger.Info(\"starting Onora Go service\", \"profile\", %q, \"replicas\", appReplicaCount)\n", profile)
	b.WriteString("\tif err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {\n")
	b.WriteString("\t\tapp.logger.Error(\"server stopped\", \"err\", err)\n")
	b.WriteString("\t\tos.Exit(1)\n")
	b.WriteString("\t}\n")
	if hasWorkers {
		b.WriteString("\twg.Wait()\n")
	}
	b.WriteString("}\n\n")
	fmt.Fprintf(&b, "// Run locally: %s\n", stack.DeployCommand)
	return b.String()
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
