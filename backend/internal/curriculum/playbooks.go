package curriculum

import "github.com/koneal2013/onora-architecture-studio/backend/internal/model"

// GetPlaybook returns the 3-page study playbook for the given mission ID.
func GetPlaybook(missionID string) (model.LessonPlaybook, bool) {
	if pb, ok := foundationPlaybooks()[missionID]; ok {
		return pb, true
	}
	if pb, ok := scalePlaybooks()[missionID]; ok {
		return pb, true
	}
	if pb, ok := bossPlaybooks()[missionID]; ok {
		return pb, true
	}
	return model.LessonPlaybook{}, false
}

func foundationPlaybooks() map[string]model.LessonPlaybook {
	return map[string]model.LessonPlaybook{
		"L1": {
			MissionID:        "L1",
			Code:             "01",
			Title:            "First Clinic API & Chart Store",
			Subtitle:         "Stateless Go 1.26 Compute, Forced Postgres RLS & Query Budgets",
			ArchitectureFlow: "React Mobile / Care Portal --TLS--> Go API (services/api) --pgxpool--> PostgreSQL 16 (Forced RLS + WAL)",
			TopologyDiagram: `React 19 Care Portal / Expo Mobile
   |  1. DNS lookup api.onora.clinic (TTL 60s; off request path)
   v
Go API Service (services/api :8080, Stateless, RequestBudget 30s)
   |  2. Verify Clerk JWT (JWKS) -> open *sql.Tx
   |  3. SET LOCAL app.current_member = $1; SET LOCAL statement_timeout = '5s';
   v
PostgreSQL 16 + pgvector (onora_app NOSUPERUSER NOBYPASSRLS)
   [B-Tree Indexes]  [Forced RLS Policies]  [Sequential WAL]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go Transaction-Local Forced RLS & Clamped Statement Timeout",
				Language: model.LangGo,
				Code: `func WithMemberTx(ctx context.Context, db *sql.DB, memberID string, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Fail-closed Forced RLS scope (transaction-local via is_local = true)
	if _, err := tx.ExecContext(ctx, "SELECT set_config('app.current_member', $1, true)", memberID); err != nil {
		return err
	}
	// Clamp >= 1ms because pgx context cancel does not cancel Postgres backend execution
	if _, err := tx.ExecContext(ctx, "SET LOCAL statement_timeout = '5000ms'"); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "One direct line from Members & Care Portal into Go API Service and PostgreSQL 16, hiding TLS termination, React bundle execution, and connection pool boundaries.",
				ProdReality:   "Browsers execute compiled React 19 Vite bundles locally, resolve **Route 53** once per TTL, connect over **TLS 1.3** to Caddy, and query **PostgreSQL 16** through bounded Go pools (**SetMaxOpenConns(25)**) with Forced RLS.",
				BiggestCaveat: "Leaving Go's **db.SetMaxOpenConns** unset (0 = unlimited) lets a short burst spawn hundreds of Postgres processes (~8 MB each), exhausting RAM and locking out clinicians.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{
					Lead: "Keep Go compute completely stateless from day one",
					Details: []string{
						"Store zero clinical files or user sessions in container RAM or local disk; Onora's Go containers even run with read-only root filesystems.",
						"Every request carries a signed Clerk JWT verified locally via JWKS so scaling out later takes minutes with zero rewrite.",
					},
				},
				{
					Lead: "Enforce HIPAA tenant isolation inside PostgreSQL itself",
					Details: []string{
						"Connecting as **onora_app** (`NOSUPERUSER NOBYPASSRLS`) with **ENABLE + FORCE ROW LEVEL SECURITY** means an accidental missing `WHERE member_id = $1` returns 0 rows instead of leaking charts.",
					},
				},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{
					Lead:    "1. Configure explicit Go HTTP & SQL timeouts",
					Details: []string{"Enforce ReadHeader 5s, Read 15s, Write 35s, RequestBudget(30s), and clamped `SET LOCAL statement_timeout` on every transaction."},
				},
				{
					Lead:    "2. Bound Go pgxpool / sql.DB pools explicitly",
					Details: []string{"Set `MaxOpenConns(25)` (>= 2 so session-lock tickers never deadlock) and `ConnMaxLifetime(30m)`."},
				},
				{
					Lead:    "3. Separate migration admin credentials from runtime credentials",
					Details: []string{"Run Atlas checksummed migrations with `DATABASE_ADMIN_URL`; run `services/api` strictly under `onora_app`."},
				},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "B-Tree (Postgres Default)", WhenItWins: "Default for clinical charts, sorted lab timelines, bookings, and ACID credit ledgers.", WatchOut: "Random updates rewrite 8KB pages and require healthy autovacuum on high-churn tables."},
				{Option: "LSM-Tree", WhenItWins: "Sustained append-only wearable telemetry streams saturating disk IOPS.", WatchOut: "Read amplification across SSTables and compaction jitter hurt predictable chart p99."},
				{Option: "Single Postgres Primary", WhenItWins: "Single-clinic launch (< 500 req/s) prioritizing ACID correctness and low ops cost.", WatchOut: "Remains a SPOF until synchronous standby + read replicas are introduced."},
			},
			CapacityMath: []string{
				"**Go API ceiling**: 1 container (1 vCPU, 512MB) spending 3ms CPU/req serves ~330 req/s theoretical (~230 req/s safe at 70% CPU)—plenty for 75 req/s.",
				"**Pool RAM savings**: Bounding 25 Go connections vs. 500 unbounded saves `475 * 8 MB = 3.8 GB` of PostgreSQL backend RAM.",
				"**Chart dataset size**: 1,000 members x 500 clinical rows x 1 KB = 500 MB—fits comfortably inside 1 GB shared buffers.",
			},
			RulesOfThumb: []string{
				"**Start boring with PostgreSQL 16**: well-indexed B-Trees serve thousands of clinic queries/sec before caching or sharding is needed.",
				"**Always set `SET LOCAL statement_timeout`**: Go context cancel alone does not stop an unindexed query inside Postgres.",
				"**Fail closed on auth & RLS**: missing member or staff context must return 0 rows, never all rows.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Single Go API hits ~140-230 req/s CPU ceiling and stays a SPOF", Details: []string{"Next step: place Caddy / ALB in front of 2-3 stateless Go replicas (Lesson 2)."}},
				{Lead: "Repeated roster reads saturate PG-16 CPU (>70%)", Details: []string{"Next step: add Valkey Cache-Aside + React client caching (Lesson 3)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Unbounded Go sql.DB pool exhausts Postgres max_connections during morning login burst", Guardrail: "Set `SetMaxOpenConns(25)` in Go and place PgBouncer in transaction pooling mode at multi-replica scale."},
				{Failure: "Setting `statement_timeout = 0` accidentally disables query timeout completely", Guardrail: "Clamp derived remaining request deadlines to `>= 1ms` in `data/timeout.go`."},
				{Failure: "Application role granted SUPERUSER silently bypasses every RLS policy", Guardrail: "Audit `pg_roles` in CI/startup to verify `rolsuper = false AND rolbypassrls = false`."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why does Onora need SET LOCAL statement_timeout if every Go handler already passes r.Context() with a 30s timeout?",
					ShortAnswer: "Cancelling a pgx v5 context closes the client socket without guaranteeing immediate backend query cancellation in Postgres.",
					KeyPoints:   []string{"Postgres keeps scanning disk on orphaned queries until it attempts to write a row back.", "`SET LOCAL statement_timeout` instructs the Postgres executor itself to abort the query deterministically."},
				},
				{
					Question:    "How does Forced RLS protect a multi-tenant healthcare app against developer bugs?",
					ShortAnswer: "Even if a Go resolver omits `WHERE member_id = $1`, PostgreSQL enforces the tenant predicate at the storage layer.",
					KeyPoints:   []string{"Runtime role `onora_app` has `NOBYPASSRLS`.", "Transaction-local `set_config(..., true)` automatically clears on commit/rollback so pooled connections never leak identity."},
				},
				{
					Question:    "Why avoid setting dbPoolSize = 1 in Onora's Go services?",
					ShortAnswer: "Background tickers hold 1 checked-out connection for session advisory locks while sub-queries open short transactions—pool size 1 deadlocks instantly.",
					KeyPoints:   []string{"Always keep `MaxOpenConns >= 2` (20-40 sweet spot in production).", "Clean up session locks via `context.WithoutCancel` or poison the socket on unlock failure."},
				},
			},
			InterviewSoundbite: "Launch with stateless Go compute, Forced PostgreSQL 16 RLS (`onora_app NOBYPASSRLS`), explicit `SetMaxOpenConns(25)`, and clamped `SET LOCAL statement_timeout` so day-one simplicity stays HIPAA-safe and scale-ready.",
		},

		"L2": {
			MissionID:        "L2",
			Code:             "02",
			Title:            "Horizontal Go API & Reverse Proxy",
			Subtitle:         "Caddy L7 Routing, Stateless Clerk JWKS Auth & Zero-502 Graceful Drains",
			ArchitectureFlow: "Clients --TLS 1.3--> Caddy / ALB (L7 /health) --> 3x Stateless Go APIs --> PostgreSQL 16 (Tier 3)",
			TopologyDiagram: `Members (Mobile) & Clinicians (Care Portal)
   |  HTTPS TLS 1.3 (zstd/gzip)
   v
Caddy Reverse Proxy / ALB (L7: /api/*, /ai/*, /*; active /health)
   +---> Go API Replica A (stateless, Clerk JWKS cached) --+
   +---> Go API Replica B (stateless, Clerk JWKS cached) --+--> PG-16 (Tier 3)
   +---> Go API Replica C (draining on SIGTERM: 10s+30s) --+`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Caddy Reverse Proxy + Go Zero-Downtime SIGTERM Drain",
				Language: model.LangGo,
				Code: `// Graceful drain: fail /ready first so LB stops sending traffic, then finish in-flight calls.
ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
defer stop()

<-ctx.Done()
ready.Store(false)                  // /ready immediately returns 503 for LB probes
time.Sleep(10 * time.Second)        // Wait for Caddy/ALB health check propagation lag
shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()
_ = httpServer.Shutdown(shutdownCtx) // Drain active GraphQL/REST requests cleanly`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "One Reverse Proxy cleanly splitting 220 req/s evenly across 3 Go API nodes with instant cutover.",
				ProdReality:   "Onora's **Caddyfile.template** routes `/api/*` to Go API, `/ai/*` to AI-SSE, and `/*` to `staff-web`; multi-replica AWS/K8s deployments require `/ready` drain windows so rolling deploys don't emit **502 Bad Gateway** errors.",
				BiggestCaveat: "Scaling Go replicas from 1 to 10 multiplies open PostgreSQL sockets by 10x unless each replica caps `MaxOpenConns` or routes through PgBouncer.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{
					Lead: "Always scale the saturated tier—not healthy downstream storage",
					Details: []string{"At 220 req/s, Tier-3 PG-16 runs cool while a single 140 req/s Go API drops 36% of requests. Adding 2 sibling Go APIs behind a Load Balancer fixes drops immediately."},
				},
				{
					Lead: "Prefer Least-Busy / Least-Outstanding-Requests over blind Round-Robin",
					Details: []string{"A complex Care Portal roster query takes far longer than a simple check-in ping; least-busy routing keeps slow resolvers from stacking on one Go replica."},
				},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Separate /health (liveness) from /ready (readiness)", Details: []string{"Never query Postgres inside `/health` liveness—otherwise a brief DB blip triggers orchestrators to kill every Go container simultaneously."}},
				{Lead: "2. Add 10s pre-shutdown readiness drain before server.Shutdown", Details: []string{"Eliminates 502 spikes during blue/green or rolling container updates."}},
				{Lead: "3. Budget total DB connections across replicas", Details: []string{"Enforce `replicas * MaxOpenConns <= 0.8 * postgres.max_connections`."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "L7 Application Proxy (Caddy / ALB)", WhenItWins: "Path-based routing (`/api/*`, `/ai/*`, `/*`), TLS 1.3, CORS, and HTTP health checks.", WatchOut: "+3ms overhead and lower raw TCP ceiling than L4 under extreme socket counts."},
				{Option: "L4 Network LB (NLB)", WhenItWins: "Massive concurrent SSE/WebSocket pools needing raw TCP forwarding speed.", WatchOut: "Cannot inspect HTTP paths, headers, or terminate per-route WAF rules."},
				{Option: "Scale-Out vs. Scale-Up", WhenItWins: "Scale-out adds crash survival and zero-downtime deploys alongside capacity.", WatchOut: "Requires stateless auth (Clerk JWKS) and externalized session/cache state."},
			},
			CapacityMath: []string{
				"**Replica sizing**: 220 req/s / 3 Go APIs = 73.3 req/s per replica (~52% load)—survives 1 replica crash (110 req/s each = 79% load) with zero drops.",
				"**Connection budget**: 3 Go replicas x 25 MaxOpenConns = 75 max DB sockets (< 100 default Postgres ceiling).",
			},
			RulesOfThumb: []string{
				"**Size compute for N+1**: always keep enough capacity to absorb 1 replica deploy or crash cleanly.",
				"**Never use sticky sessions for stateless APIs**: JWT + JWKS lets every replica serve any member.",
				"**Delete direct DNS -> App wires**: leaving a bypass route undermines balancer health checks.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Multiplying Go replicas shifts bottleneck to PostgreSQL reads (~300+ reads/s)", Details: []string{"Next step: add Valkey Cache-Aside (Lesson 3)."}},
				{Lead: "Single Reverse Proxy remains a SPOF", Details: []string{"Next step: pair twin cross-wired proxies in Lesson 9."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Container exits immediately on SIGTERM, causing 502s during every deploy", Guardrail: "Fail `/ready` for 10s before calling `httpServer.Shutdown(30s)`."},
				{Failure: "Liveness probe runs `SELECT 1` on Postgres, causing fleet-wide restart cascade during DB failover", Guardrail: "Keep `/health` process-local (plus local ticker heartbeat); reserve DB checks for metrics/readiness."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why does DNS round-robin fail as a replacement for a Load Balancer?",
					ShortAnswer: "Recursive resolvers and OS stubs cache DNS IPs for the full TTL, so crashed Go containers keep getting traffic.",
					KeyPoints:   []string{"Clients ignore server health changes until TTL expires.", "A Reverse Proxy actively probes `/ready` every few seconds and stops routing to unhealthy nodes immediately."},
				},
				{
					Question:    "How do you deploy a new Go API binary with zero dropped Care Portal requests?",
					ShortAnswer: "Use rolling updates with `/ready` fail-first drain, graceful `http.Server.Shutdown`, and backward-compatible schema migrations.",
					KeyPoints:   []string{"Mark `/ready` unhealthy, sleep through LB deregistration delay (5-10s), then drain active HTTP handlers.", "Ship expand-and-contract Atlas SQL migrations so old and new Go binaries run cleanly side-by-side."},
				},
				{
					Question:    "When would you switch a Load Balancer from L7 (Caddy/ALB) to L4 (NLB)?",
					ShortAnswer: "When forwarding hundreds of thousands of long-lived TCP/WebSocket/SSE connections where HTTP parsing overhead becomes the bottleneck.",
					KeyPoints:   []string{"L7 wins for `/api/*` vs `/ai/*` path splits and TLS/CORS.", "Large platforms often pair L4 at the outer edge feeding a horizontally scaled L7 Envoy/Caddy tier."},
				},
			},
			InterviewSoundbite: "Target the red bottleneck: put an L7 Reverse Proxy ahead of N+1 stateless Go replicas with Clerk JWKS auth, bounded `MaxOpenConns`, and fail-`/ready` graceful drains for zero-502 deploys.",
		},

		"L3": {
			MissionID:        "L3",
			Code:             "03",
			Title:            "Care Portal Cache-Aside & React Query",
			Subtitle:         "Relieving Serialized GraphQL RLS Resolvers with Valkey, singleflight & Race-Safe React",
			ArchitectureFlow: "React (TanStack Query + useClinicalRead) --> Go API (singleflight) --> Valkey Cache (4ms) --> PG-16 (RLS)",
			TopologyDiagram: `Care Portal (React 19: stale-while-revalidate + useClinicalRead seq guard)
   v
4x Go API Services (gql/server.go per-tx sync.Mutex on SQL misses)
   +--(Read: 320/s)--> Valkey Cache (4ms RAM, tenant+role keys, TTL jitter)
   |                      | (Miss ~20% via Go singleflight)
   +--(Write: 40/s)-------+--> PostgreSQL 16 Primary (Forced RLS)
                          |
              [tx.Commit() -> AfterCommit -> DEL cache keys]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go singleflight Cache-Aside + React Race-Safe Read Guard",
				Language: model.LangGo,
				Code: `// Go: tenant + role-scoped cache key with singleflight stampede protection
func (s *VitalitySvc) GetSummary(ctx context.Context, memberID, roleTier string) (Summary, error) {
	key := fmt.Sprintf("vitality:v1:%s:%s", memberID, roleTier)
	if hit, ok := s.valkey.Get(ctx, key); ok {
		return hit, nil
	}
	v, err, _ := s.sf.Do(key, func() (any, error) {
		summary, err := s.loadFromRLSTx(ctx, memberID)
		if err != nil {
			return Summary{}, err
		}
		// +/-15% TTL jitter avoids synchronized morning expirations
		ttl := 120*time.Second + time.Duration(rand.IntN(36)-18)*time.Second
		_ = s.valkey.Set(ctx, key, summary, ttl)
		return summary, nil
	})
	if err != nil {
		return Summary{}, err
	}
	return v.(Summary), nil
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "One Valkey Cache node absorbing ~80% of reads in 4ms with clean hit-rate telemetry.",
				ProdReality:   "Onora's **gql/server.go** serializes sub-resolvers under a per-tx `sync.Mutex`, and **apps/staff-web** currently refetches entire charts on every navigation. Pairing Valkey Cache-Aside (Go `singleflight` + post-commit `DEL`) with React normalized caching slashes both server and network load.",
				BiggestCaveat: "Caching clinical PHI with unscoped keys (missing `roleTier` or `memberID`) can leak physician notes to `front_desk`—and failing to guard React renders leaks old patient charts on rapid tab switching.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Why invalidate (DEL) instead of overwriting Valkey on write", Details: []string{"Concurrent updates can commit in order A->B in Postgres but arrive B->A at Valkey, pinning stale data until TTL. Issuing `DEL` inside `data.AfterCommit` closes that race window."}},
				{Lead: "Protect React clients from out-of-order responses", Details: []string{"Mirror `apps/staff-web`'s `useClinicalRead` (monotonic sequence ref + scope identity check) and clear client caches synchronously on sign-out."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Introduce role-scoped Cache-Aside keys on top read queries", Details: []string{"Start with Vitality summary cards and Care Portal roster rows; include schema version (`v1`) for clean deploys."}},
				{Lead: "2. Wrap miss loaders in singleflight + TTL jitter", Details: []string{"Prevents morning thundering herds when keys expire together."}},
				{Lead: "3. Wire data.AfterCommit cache invalidation", Details: []string{"Delete affected keys only after `tx.Commit()` succeeds so rolled-back writes never evict valid data."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Cache-Aside (Lazy)", WhenItWins: "Default for Care Portal charts and rosters; resilient to Valkey restart; only hot keys use RAM.", WatchOut: "First miss pays full SQL latency; needs singleflight + DEL invalidation."},
				{Option: "Write-Through", WhenItWins: "Active usage leases and presence state where immediate freshness after write matters.", WatchOut: "+3ms cache path latency and stores write-once keys rarely read."},
				{Option: "Read-Through", WhenItWins: "Shared hot keys (6 AM moments) with centralized coalescing.", WatchOut: "Couples loader tightly to Postgres RLS context."},
			},
			CapacityMath: []string{
				"**Load reduction**: At 81% hit rate (Tier 2), 320 reads/s becomes just **61 misses/s + 40 writes/s = 101 req/s** on PG-16 (< 130 cap).",
				"**Memory footprint**: 10,000 members x 4 KB Vitality + roster summary = **40 MB RAM**—trivially fits in a 512 MB Valkey instance.",
			},
			RulesOfThumb: []string{
				"**Never cache PHI without tenant + role scope in the key**.",
				"**Delete on AfterCommit, never write-then-cache before commit**.",
				"**Always pair Valkey with singleflight + +/-15% TTL jitter**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Static bundles & lab PDFs still burn Go API compute", Details: []string{"Next step: offload static files to Edge CDN + Object Store (Lesson 4)."}},
				{Lead: "Uncacheable long-tail chart queries exceed Primary PG-16", Details: []string{"Next step: add Postgres Read Replicas (Lesson 5)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Hot clinic roster key expires at 8:00 AM, triggering 300 simultaneous Postgres queries", Guardrail: "Wrap misses in `singleflight.Group`, add +/-15% TTL jitter, and consider early soft-TTL background refresh."},
				{Failure: "Clinician switches from James Whitfield to another member; slow in-flight fetch overwrites the new screen", Guardrail: "Use `useClinicalRead` monotonic sequence refs + AbortController and key React views on `memberId`."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why does gql/server.go hold a per-request sync.Mutex, and how does it amplify Care Portal read latency?",
					ShortAnswer: "A single *sql.Tx cannot execute parallel queries from gqlgen's concurrent field resolvers, forcing nested fields to run serially.",
					KeyPoints:   []string{"Every uncached nested subfield waits for the prior SQL query on the same connection.", "Caching aggregated Vitality cards in Valkey or batching via Go DataLoaders collapses 10 serial trips into 1."},
				},
				{
					Question:    "Why delete a cache key on write instead of updating it with the new value?",
					ShortAnswer: "Deleting avoids concurrent write-order races that permanently pin stale values until TTL expiry.",
					KeyPoints:   []string{"Execute `DEL` inside `data.AfterCommit` so failed transactions never touch Valkey.", "Short TTLs provide an automatic safety net if a delete call drops over the network."},
				},
				{
					Question:    "How do you stop attackers from bypassing Valkey by querying millions of random non-existent IDs?",
					ShortAnswer: "Validate UUID format and auth ownership first, cache short-lived negative tombstones (30-60s), or guard hot public lookups with a Bloom filter.",
					KeyPoints:   []string{"Onora's Forced RLS + Clerk auth blocks unauthenticated enumeration before cache lookup even starts."},
				},
			},
			InterviewSoundbite: "Shield Onora's serialized GraphQL RLS transactions with role-scoped Valkey Cache-Aside, Go `singleflight` + TTL jitter, `AfterCommit` invalidation, and React `useClinicalRead` race guards.",
		},

		"L4": {
			MissionID:        "L4",
			Code:             "04",
			Title:            "React SPA & Lab PDFs via Edge CDN",
			Subtitle:         "Immutable Vite Chunk Caching, Signed Clinical PDFs & Commit-Before-Bytes Audits",
			ArchitectureFlow: "Clients --> Clinic DNS --> Edge CDN (SPA & Signed PDFs) --> S3 Object Store | Dynamic --> LB --> Go APIs",
			TopologyDiagram: `React 19 Browser / Expo Mobile
   |  DNS: portal.onora.clinic / cdn.onora.clinic
   +--(Static: 260/s)--> Edge CDN (12ms, 86-92% hit) --> KMS Object Store (S3)
   |                         * Vite JS/CSS: public, max-age=31536000, immutable
   |                         * Lab PDFs: 5m signed URL/cookie after Forced RLS
   +--(Dynamic: 210/s)--> Caddy LB --> 2x Go APIs --> Valkey --> PG-16`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go Commit-Before-Bytes Audited Export + Vite Cache Headers",
				Language: model.LangGo,
				Code: `// care/download.go invariant: commit audit row BEFORE writing a single PHI byte.
func (h *ReportHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed) // Block phantom audit rows
		return
	}
	payload, err := h.buildAndCommitAudit(r.Context(), staffActor, reportName)
	if err != nil {
		http.Error(w, "export failed", http.StatusInternalServerError)
		return
	}
	// Private clinical data must NEVER sit in shared public CDN caches
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	_, _ = w.Write(payload)
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "One top lane `DNS -> Edge CDN -> Object Store` draining 260 static req/s effortlessly at 12ms.",
				ProdReality:   "Public `apps/staff-web` Vite assets (`assets/PatientDetail-8f3a.js`) cache globally for 1 year (`immutable`), while private clinical lab PDFs require a fast Go RLS check minting a short-lived signed CloudFront/S3 URL—and audited CSVs enforce **commit-before-bytes**.",
				BiggestCaveat: "Misconfiguring `Cache-Control: public` on a clinical PDF or authenticated API route can expose one member's PHI to another user via a shared edge cache.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Versioned Vite filenames eliminate scary global CDN purges", Details: []string{"Every build hashes JS/CSS filenames; browsers fetch `index.html` (`no-cache`) and immediately pull new hashed chunks while old sessions finish cleanly."}},
				{Lead: "Use Origin Shield when launching to multi-region clinics", Details: []string{"Collapses misses from hundreds of edge PoPs into a single calm regional fetch against S3."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Split public SPA assets bucket from KMS-encrypted PHI lab bucket", Details: []string{"Apply strict Block Public Access and KMS encryption to the clinical vault."}},
				{Lead: "2. Set immutable headers on Vite /assets/* and no-cache on index.html", Details: []string{"Guarantees instant Care Portal updates with >= 90% edge hit ratio."}},
				{Lead: "3. Mint short-lived signed URLs (5m) for clinical PDF downloads", Details: []string{"Verify Forced RLS + role permission in Go and commit an audit entry first."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Pull CDN + Content Hash", WhenItWins: "Default for React SPAs, images, and dynamically uploaded lab PDFs.", WatchOut: "First viewer in a new PoP pays one origin fetch unless Origin Shield is active."},
				{Option: "Signed Edge URLs vs. Go Streaming", WhenItWins: "Signed URLs keep multi-MB PDFs completely off Go API RAM and bandwidth.", WatchOut: "Revoked access stays valid until the 5m URL TTL expires."},
			},
			CapacityMath: []string{
				"**Egress savings**: 260 static req/s x 300 KB = **78 MB/s (~6.7 TB/day)**—moving 86%+ onto CDN saves massive Go compute and Lightsail bandwidth.",
				"**Cost impact**: Edge CDN ($6/hr) + Object Store ($7/hr) = **$13/hr** total, avoiding $24+/hr in extra Go API replicas.",
			},
			RulesOfThumb: []string{
				"**Never serve static SPA assets or multi-MB PDFs through Go API handlers**.",
				"**Never set `Cache-Control: public` on any response containing PHI**.",
				"**Commit audit rows before streaming a single byte of clinical exports**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Uncached dynamic chart queries grow past single Postgres primary (>400 reads/s)", Details: []string{"Next step: add streaming PostgreSQL Read Replicas (Lesson 5)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Caching `index.html` for 1 year traps clinicians on broken old JS chunk hashes after deploy", Guardrail: "Serve `index.html` with `Cache-Control: no-cache` and only `/assets/*` hashed files as `immutable`."},
				{Failure: "Shared CDN caches an authenticated lab response", Guardrail: "Enforce `Cache-Control: private, no-store` on all dynamic/PHI routes and isolate static vs. signed PHI origins."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why serve compiled React Vite chunks as immutable for 1 year while keeping index.html uncached?",
					ShortAnswer: "Hashed filenames never change contents, while uncached index.html points browsers to the new hashes right after deploy.",
					KeyPoints:   []string{"Eliminates CDN cache purge race conditions.", "Older open tabs keep fetching their old hashed lazy chunks smoothly until refresh."},
				},
				{
					Question:    "How do you serve private HIPAA lab PDFs over a CDN without leaking PHI or routing megabytes through Go?",
					ShortAnswer: "Authorize the member/clinician via Forced RLS in Go, commit the access audit row, and issue a 5-minute signed CloudFront/S3 URL.",
					KeyPoints:   []string{"Private S3 bucket uses Origin Access Control (OAC)—never publicly readable.", "Signed URLs offload multi-MB transfers off Go memory while bounding revocation windows."},
				},
				{
					Question:    "Why does Onora's care/download.go explicitly reject HTTP HEAD requests with 405?",
					ShortAnswer: "So browser prefetchers or health checks cannot trigger phantom audit log rows or wasted CSV query execution.",
					KeyPoints:   []string{"Combined with commit-before-bytes, every exported PHI byte corresponds to a committed `report_exports` record."},
				},
			},
			InterviewSoundbite: "Offload immutable Vite SPA bundles and signed KMS-encrypted clinical PDFs to Edge CDN + Object Storage—never public-cache PHI, and commit export audits before bytes leave Go.",
		},

		"L5": {
			MissionID:        "L5",
			Code:             "05",
			Title:            "Read Replicas for Vitality Charts",
			Subtitle:         "Streaming WAL Followers, Replication Lag, Read-Your-Writes & Monotonic Reads",
			ArchitectureFlow: "Go APIs --> Valkey Cache (Misses) --> 2x Postgres Read Replicas <--WAL-- Primary PG-16 (Writes)",
			TopologyDiagram: `4x Go API Services (Read-Your-Writes router)
   |--(Writes + 10s post-write reads)--> Primary PostgreSQL 16 (65 writes/s)
   |                                        | Async Streaming WAL (~25-65ms lag)
   |--(Hot reads)--> Valkey Cache           v
                        |--(Misses)--> Read Replica A (260 reads/s, 18ms)
                        +--(Misses)--> Read Replica B (260 reads/s, 18ms)`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go Read-Your-Writes LSN Router (Primary vs. Read Replica)",
				Language: model.LangGo,
				Code: `// Route fresh post-write reads to Primary PG-16 so async replica lag never hides a saved note.
func (p *DBPool) SelectReader(ctx context.Context, memberID string, minLSN string) *sql.DB {
	if minLSN == "" || p.hasRecentWrite(memberID, 10*time.Second) {
		return p.Primary // Read-Your-Writes guarantee
	}
	rep := p.stickyReplicaFor(memberID) // Sticky hash preserves Monotonic Reads
	if p.replicaCaughtUp(ctx, rep, minLSN) {
		return rep
	}
	return p.Primary // Graceful fallback if follower lags behind WAL LSN
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Valkey Cache misses fanning smoothly into 2 Read Replicas at 18ms while Primary handles 65 writes/s.",
				ProdReality:   "Asynchronous WAL streaming carries real lag (tens of ms normally; seconds under heavy migrations or bulk imports). Go must explicitly route post-mutation reads to Primary and keep Forced RLS enabled identically on every replica.",
				BiggestCaveat: "Sending a write or booking advisory lock to a read-only replica immediately errors out—and reading from an async replica right after signing an encounter can display stale Draft status.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Add Read Replicas when uncacheable reads outgrow one primary", Details: []string{"Longitudinal lab charts, filterable Care Portal rosters, and admin CSV exports vary too much per query for 100% cache hits—streaming followers absorb those scans cleanly."}},
				{Lead: "Treat Read-Your-Writes and Monotonic Reads as explicit product contracts", Details: []string{"Pin the writer's own session to Primary for 5-10s (or check `pg_last_wal_replay_lsn()`), and sticky-route each clinician to one healthy replica."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Split Go DB pools cleanly into rwPool (Primary) and roPool (Replicas)", Details: []string{"Ensure mutations, advisory locks, and credit debits ALWAYS use `rwPool`."}},
				{Lead: "2. Monitor replication lag (`pg_wal_lsn_diff`) as a first-class metric", Details: []string{"Automatically pull replicas out of `roPool` if lag exceeds 2 seconds."}},
				{Lead: "3. Materialize 4-pillar Vitality summary snapshots", Details: []string{"Turn expensive multi-table roster joins into fast primary-key replica reads."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Async Read Replicas", WhenItWins: "High read scaling (5x-10x) with zero impact on primary write latency.", WatchOut: "Brief stale reads during lag; recent commits lost if primary disk dies before WAL ships."},
				{Option: "Semi-Sync (1 Sync Standby + Async Readers)", WhenItWins: "Zero-loss durability on bookings/credits plus scalable read pools.", WatchOut: "+12ms primary write latency waiting on the single sync standby."},
				{Option: "Sync All Replicas", WhenItWins: "Rarely—only strict small-quorum ledgers.", WatchOut: "One rebooting replica stalls every write across the entire clinic."},
			},
			CapacityMath: []string{
				"**Read offload**: 420 reads/s x 24% cache miss = **~101 misses/s** across 2 Replicas (520 req/s capacity) = **~19% replica load**.",
				"**Primary relief**: Dropping misses off Primary leaves just **65 writes/s** on Primary (50% utilization—ample burst headroom).",
			},
			RulesOfThumb: []string{
				"**Cache first, Read Replicas second**: without Valkey, repetitive reads waste expensive replica count.",
				"**Never send writes or advisory locks to a Read Replica**.",
				"**Always plan for Read-Your-Writes after clinician saves**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Heavy 7 AM wearable/lab uploads jam synchronous APIs", Details: []string{"Next step: decouple batch ingestion with Splitter + Queue + Workers (Lesson 6)."}},
				{Lead: "Sustained writes exceed one Primary (>130-260 writes/s)", Details: []string{"Next step: shard high-write telemetry horizontally (Lesson 8)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Long analytical CSV query on replica causes `hot_standby_feedback` bloat or query cancellation conflict", Guardrail: "Set `SET LOCAL statement_timeout` on replicas and isolate heavy admin exports onto a dedicated reporting follower."},
				{Failure: "Clinician refreshes twice and sees Vitality score jump backward between Replica A and Replica B", Guardrail: "Preserve Monotonic Reads by consistently hashing clinician sessions to one replica and checking LSN floor."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "How do you guarantee Dr. Elena Vasquez immediately sees her newly signed encounter when Read Replicas lag by 80ms?",
					ShortAnswer: "Implement Read-Your-Writes routing: return the commit WAL LSN or pin her session to Primary for 5-10 seconds after any write.",
					KeyPoints:   []string{"Other staff viewing the roster 80ms later tolerate brief lag cleanly.", "For strict correctness, compare `pg_last_wal_replay_lsn() >= minLSN` before allowing a replica read."},
				},
				{
					Question:    "Why shouldn't you add 15 Read Replicas instead of a Valkey Cache?",
					ShortAnswer: "Every replica consumes primary WAL streaming bandwidth and costs far more per QPS than RAM caching for repeated keys.",
					KeyPoints:   []string{"Valkey answers repeated Vitality/roster lookups in 4ms for 750 req/s per node.", "Pair Valkey for hot repeat reads with 2-3 Read Replicas for diverse uncached scans."},
				},
				{
					Question:    "Does Forced RLS still work on PostgreSQL streaming Read Replicas?",
					ShortAnswer: "Yes—physical WAL replication copies table policies verbatim, so `onora_app` still requires transaction-local `set_config` on every read-only replica tx.",
					KeyPoints:   []string{"Begin a `READ ONLY` transaction on the replica, set `app.current_member`/`app.staff_actor`, and run `SET LOCAL statement_timeout`."},
				},
			},
			InterviewSoundbite: "Offload diverse longitudinal Vitality reads onto streaming PostgreSQL Read Replicas behind Valkey, guarding clinician saves with Read-Your-Writes primary routing and sticky Monotonic Reads.",
		},
	}
}
