package curriculum

import "github.com/koneal2013/onora-architecture-studio/backend/internal/model"

func bossPlaybooks() map[string]model.LessonPlaybook {
	return map[string]model.LessonPlaybook{
		"boss-wearables": {
			MissionID:        "boss-wearables",
			Code:             "B1",
			Title:            "Onora Wearable & Biomarker Lake",
			Subtitle:         "Bulk Lab Imports, AES-256-GCM OAuth Tokens & Async 4-Pillar Vitality Lake",
			ArchitectureFlow: "Clients --> Edge CDN --> Object Store | Clients --> Auth GW --> (Splitter -> Queue -> 2x Vitality Workers -> Blob) + (LB -> 3x Go API -> Valkey + 8-Shard DB) + Watchdog",
			TopologyDiagram: `Members & Wearables (880 req/s: 420 static, 80 batch, 260 read, 60 write, 60 abuse)
   |
   +--(Static: 420/s)--> Edge CDN (signed PDFs & SPA) -------+
   |                                                          v
   +--(Dynamic + Batch + Abuse)--> Auth Gateway (700 rps)   Encrypted Object Store
          |                                                   ^
          +--(80 batch/s)--> Splitter (4x) -> Queue -> 2x Vitality Workers
          |
          +--(320 API/s)---> Reverse Proxy -> 3x Go API (Lv2)
                                |               |
                                v               v
                           Valkey Cache ---> Biomarker Shards (8s, B-Tree)   [Watchdog]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Onora AES-256-GCM Wearable Token Encryption & Weight Renormalization",
				Language: model.LangGo,
				Code: `// secrets/crypto.go pattern: authenticated encryption for Whoop/Oura/Garmin OAuth tokens.
func EncryptToken(key32 []byte, plaintext string) ([]byte, error) {
	block, err := aes.NewCipher(key32)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, []byte(plaintext), nil), nil
}
// vitality.Recompute: redistribute missing signal weights pro-rata rather than scoring 0.`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Three clean lanes separating 420/s PDF/SPA reads, 80/s batch chunks, and 320/s biomarker metadata queries under $260/hr.",
				ProdReality:   "In production, wearable OAuth refresh tokens are AES-256-GCM encrypted at rest (`TOKEN_ENC_KEY`), lab reference ranges support nullable high/low bounds (`labrange`), and private lab PDFs serve via 5-minute signed CloudFront URLs rather than public buckets.",
				BiggestCaveat: "Storing multi-MB lab PDFs inside database `BYTEA` columns balloons WAL backups and destroys buffer cache hit ratios—always separate blobs from structured analyte metadata.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Separate the binary/batch plane from interactive chart metadata", Details: []string{"CDN + Object Storage handle 420/s static bytes effortlessly while 2 parallel Vitality Workers process 80/s chunks asynchronously and 3 Tier-2 Go APIs + Valkey + 8-shard B-Tree DB keep chart queries under 220ms."}},
				{Lead: "Keep 4-pillar Vitality recomputation deterministic and idempotent", Details: []string{"Body (45%), Mind (30%), Soul (15%), Adherence (10%) recompute purely from stored timestamped facts so worker retries never drift scores."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Enforce KMS encryption on Object Storage and AES-256-GCM on OAuth tokens", Details: []string{"Rotate `TOKEN_ENC_KEY` via envelope key versions so old tokens decrypt smoothly during rotation."}},
				{Lead: "2. Switch bulk /ingest/labs to 202 Accepted + queue + Vitality workers", Details: []string{"Coalesce repeated member syncs within 30s to minimize redundant DB writes."}},
				{Lead: "3. Serve lab PDFs through 5-minute signed CDN URLs after Forced RLS check", Details: []string{"Record access audits before signing downloads."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "B-Tree on Biomarker Metadata Shards", WhenItWins: "Read-heavy analyte range queries (260 reads/s vs 60 writes/s) needing steady p99.", WatchOut: "Lower raw append ceiling than LSM if continuous 1Hz sensor data arrives later."},
				{Option: "2x Vitality Workers vs. 1x Tier-3 Worker", WhenItWins: "Two workers eliminate single-pool SPOF and scale cleanly on queue lag.", WatchOut: "Ensure idempotent upserts across concurrent workers."},
			},
			CapacityMath: []string{
				"**Worker math**: 80 batches/s x 4 chunks = **320 chunks/s** -> needs **2 Vitality Workers** (2 x 220 = 440 chunks/s capacity).",
				"**Compute math**: 320 dynamic req/s across **3 Tier-2 Go APIs** (3 x 245 = 735 req/s) keeps load ~44% even with spikes.",
				"**Reference spend**: ~$196/hr baseline (well inside $260/hr cap).",
			},
			RulesOfThumb: []string{
				"**Keep blobs on S3 + CDN; keep structured analytes in indexed tables**.",
				"**Size async workers by `batches/s * chunkFactor`, not raw batch count**.",
				"**Encrypt third-party OAuth tokens with AES-256-GCM + unique nonces**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "High-frequency CGM / continuous PPG streams (>5k writes/s)", Details: []string{"Switch telemetry shards from B-Tree to LSM-Tree + columnar Parquet cold archive."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Single Vitality Worker stalls under 320 chunks/s, filling Queue and dropping 7 AM syncs", Guardrail: "Run >= 2 Vitality Worker pools (or Window-Aligned Splitter) and autoscale on oldest queue message age."},
				{Failure: "OAuth refresh race from two concurrent workers revokes a member's Whoop token", Guardrail: "Serialize token refresh per `(member_id, provider)` with a short Postgres advisory lock."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why did Boss 1 need 2 Vitality Workers instead of 1 when only 80 batches/s arrived?",
					ShortAnswer: "Each batch splits into 4 chunks (80 * 4 = 320 chunks/s), exceeding a single Tier-1 Vitality Worker's 220 req/s cap.",
					KeyPoints:   []string{"Always trace post-chunking fan-out QPS through the Queue into downstream workers.", "Two workers also prevent a single-worker SPOF."},
				},
				{
					Question:    "How do you handle nullable lab reference bounds (e.g., ApoB has an upper optimal bound only, no lower bound)?",
					ShortAnswer: "Model `low_bound` and `high_bound` as nullable SQL columns in `labrange` and evaluate only non-null bounds in Go without coercing nil to 0.",
					KeyPoints:   []string{"Onora explicitly preserves nullable reference bounds and renders missing bounds as `—` in React."},
				},
				{
					Question:    "How do you prevent duplicate Whoop/Oura OAuth token refreshes under concurrent worker polls?",
					ShortAnswer: "Acquire a per-`(member_id, provider)` advisory lock around token refresh, re-check expiry inside the lock, and persist AES-256-GCM ciphertext atomically.",
					KeyPoints:   []string{"Prevents rotating-refresh-token invalidation bugs common with OAuth2 providers."},
				},
			},
			InterviewSoundbite: "Build Onora's Wearable Lake as three clean lanes—CDN + KMS Object Store for PDFs, Splitter -> Queue -> 2x Vitality Workers for 320 chunks/s, and Valkey + 8-shard Metadata DB—while encrypting OAuth tokens with AES-256-GCM.",
		},

		"boss-moments": {
			MissionID:        "boss-moments",
			Code:             "B2",
			Title:            "6 AM Daily Moments & HITL RAG Fan-Out",
			Subtitle:         "Hybrid Fan-Out, Prompt-Cached Opus + Voice/Clinical Evals & pgvector HNSW",
			ArchitectureFlow: "Clients + 6AM Burst --> 2x Auth GW --> LB --> 3x Go API --> 2x Valkey Cache + Queue --> 2x HITL Workers --> 12-Shard LSM DB + Watchdog",
			TopologyDiagram: `Members & Portal + 6 AM Moments Burst (1,000 req/s: 340 R, 140 W, 260 S, 180 Burst, 80 Abuse)
   |--(Static 260/s)--> Edge CDN
   +--(Dynamic + Burst)--> Auth GW A/B (900 rps) --> LB --> 3x Go API (Lv2)
                               |                                |
                               |                    +-----------+-----------+
                               |                    v                       v
                               |          Valkey Cache A (Lv2)     Durable Queue
                               |          Valkey Cache B (Lv2,         |
                               |           Read-Through Hot-Key)       v
                               |                    |         2x HITL Workers
                               |                    |         (Opus + Voice/Clinical)
                               |                    +--------+---------+
                               |                             v
                               +------------------> Moments & RAG Shards (12s, LSM) [Watchdog]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Onora Prompt-Cached HITL Generation & Retry-Once Eval Pipeline",
				Language: model.LangGo,
				Code: `// hitl.Pipeline pattern: byte-stable core voice prefix (>4,096 tokens) + Voice/Clinical evals.
func (p *Pipeline) DraftMoment(ctx context.Context, m MemberBrief) (ReviewItem, error) {
	// Non-PHI voice exemplars fetched via pgvector cosine/HNSW stay in cached system prefix
	sysPrefix := p.cachedVoicePrefix() // CacheControl: ephemeral
	draft, err := p.opus.Generate(ctx, sysPrefix, m.VolatileUserTurn(), WithMaxRetries(0))
	if err != nil {
		return ReviewItem{}, err
	}
	eval := p.runVoiceAndClinicalJudges(ctx, draft, m)
	if !eval.Passed {
		// Retry once with judge critique; NEVER silently drop — persist pending_review for Coach Taylor
		draft, _ = p.opus.Generate(ctx, sysPrefix, m.RetryTurn(eval.Feedback), WithMaxRetries(0))
		eval = p.runVoiceAndClinicalJudges(ctx, draft, m)
	}
	return p.savePendingReview(ctx, m.ID, draft, eval)
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Twin Auth Gateways absorbing both locked sources, dual Tier-2 Valkey Caches shielding hot reads, and 2 HITL Workers draining the Queue.",
				ProdReality:   "Today `moments.Ticker` runs a single-node serial loop on PostgreSQL with exact cosine scan over `coach_corpus_chunks`. Scaling to 10,000 members replaces serial scans with keyset pagination, a Durable Queue + Anthropic RPM/TPM token-bucket workers, and an HNSW `pgvector` index once the non-PHI corpus exceeds ~50k rows.",
				BiggestCaveat: "Never index member PHI inside a shared `pgvector` table—keep `coach_corpus_chunks` strictly non-PHI voice exemplars and inject consent-gated member context only inside each isolated prompt turn.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Hybrid Fan-Out solves morning coaching bursts cleanly", Details: []string{"Async HITL Workers pre-generate and judge per-member drafts into Coach Taylor's review queue, while dual Valkey Caches (Cache-Aside + Read-Through) serve shared hot morning opens in 4ms."}},
				{Lead: "Respect tier daily caps and human approval invariants", Details: []string{"Enforce Restore (1/day), Perform (3/day), and Thrive (5/day) moment caps durably and always require clinician approval before delivery."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Replace serial ticker scan with keyset pagination -> Durable Queue", Details: []string{"Enqueue 200 members per page (`WHERE id > $cursor`) with deterministic `(member_id, local_date)` dedupe keys."}},
				{Lead: "2. Enable Anthropic ephemeral prompt caching on >4,096-token voice prefix", Details: []string{"Keep system prompt byte-identical across members so prompt-cache hit rates stay >95%."}},
				{Lead: "3. Add pgvector HNSW index once coach_corpus_chunks > 50k rows", Details: []string{"Tune `m=16, ef_construction=64` and benchmark recall vs. latency before cutover."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Exact Cosine Scan (< 50k vectors)", WhenItWins: "100% exact recall, zero index build RAM, fast for small curated voice corpora.", WatchOut: "Linear scan slows down past ~50k-100k embeddings."},
				{Option: "pgvector HNSW Index (> 50k vectors)", WhenItWins: "Sub-2ms retrieval across large multi-clinic coaching corpora.", WatchOut: "Consumes significant RAM and trades tiny approximate-recall variance."},
				{Option: "Read-Through Hot-Key Cache", WhenItWins: "Synchronized 6 AM opens where hundreds read the same template/summary.", WatchOut: "Must respect tenant/role scoping on personalized items."},
			},
			CapacityMath: []string{
				"**Anthropic pacing**: 10,000 members across a 2-hour 5:00-7:00 AM window = **~1.4 drafts/sec** (84/min)—smoothly fits inside rate-limited HITL worker pools without spiking APIs.",
				"**Cache math**: 2x Tier-2 Valkey Caches (2 x 1,312 = 2,625 req/s) absorb 340 reads/s + 180 burst/s with >75% hit rate under 180ms p99.",
			},
			RulesOfThumb: []string{
				"**Never put PHI into shared RAG vector tables**.",
				"**Never silently drop failed eval drafts—surface `pending_review` to clinicians**.",
				"**Keep prompt-cached system prefixes byte-stable; put volatile patient data in the user turn**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Care Portal HITL review queue reaches thousands of drafts/morning", Details: []string{"Add React virtualized list rendering, SLA priority sorting, and cohort coach assignment."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Anthropic 429 rate-limit burst stalls synchronous API handlers", Guardrail: "Run generation strictly in async HITL workers behind a shared RPM/TPM token bucket with `WithMaxRetries(0)` + queue backoff."},
				{Failure: "Member revokes clinical AI consent after draft enters queue", Guardrail: "Re-check consent at Approve/Send time and invalidate stale drafts immediately."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "How does Onora keep prompt caching effective across 10,000 completely different patient charts?",
					ShortAnswer: "Put byte-stable Coach Taylor voice rules and RAG exemplars in the >4,096-token system prefix with `CacheControl`, and keep volatile patient context strictly in the user turn.",
					KeyPoints:   []string{"Any single-character timestamp in the system prompt invalidates the cache—keep dynamic strings out of the prefix."},
				},
				{
					Question:    "Why wire BOTH Members & Care Portal AND 6 AM Moments Burst into twin Auth Gateways?",
					ShortAnswer: "Both ingress paths need rate limiting, WAF protection, and zero-SPOF failover before fanning into the Load Balancer and Go API fleet.",
					KeyPoints:   []string{"Twin Gateways prevent an edge crash during peak 6 AM morning delivery."},
				},
				{
					Question:    "Why does Onora pair a Cache-Aside Valkey node with a Read-Through Valkey node in Boss 2?",
					ShortAnswer: "Separating general Care Portal queue lookups from Read-Through morning hot-key bursts prevents viral morning opens from evicting clinician working sets.",
					KeyPoints:   []string{"Provides workload isolation inside the caching tier."},
				},
			},
			InterviewSoundbite: "Scale 6 AM Daily Moments with keyset-paginated HITL workers, byte-stable Anthropic prompt caching, non-PHI `pgvector` HNSW, dual Valkey hot-key shields, and fail-safe clinician `pending_review`.",
		},

		"boss-ask-onora": {
			MissionID:        "boss-ask-onora",
			Code:             "B3",
			Title:            "Ask Onora Live SSE & Tiered Guardrails",
			Subtitle:         "http.ResponseController Per-Write Deadlines, Rules -> Haiku -> Opus & React parseSSEChunk",
			ArchitectureFlow: "Clients --> DNS --> (Edge CDN) + (2x AI-SSE --> Queue & Write-Through Cache --> 16s LSM DB) + (GW -> Meal Splitter -> Blob & LB -> 2x Go API) + Watchdog",
			TopologyDiagram: `Ask Onora Mobile & Care Portal (950 req/s: 460 SSE, 160 R, 120 W, 120 S, 20 Meal, 70 Abuse)
   v
Clinic DNS
   |--(Static 120/s)-------> Edge CDN -----------------> Encrypted Meal & Asset Vault
   |                                                               ^
   |--(Live SSE 460/s)-----> Ask Onora SSE A/B                     |
   |                         * Sentence buffer + Rules->Haiku->Opus|
   |                         * ResponseController 10s write deadline
   |                            |--(Leases)--> Write-Through Valkey|
   |                            +--(Turns)---> Durable Queue ----->+--> 16-Shard LSM Chat DB
   |                                                               |       ^
   +--(API/Meal/Abuse)-----> Auth GW --(Meal 20/s)--> Splitter ----+       |
                                +--(API)--> LB --> 2x Go API (Lv2) --------+   [Watchdog]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go http.ResponseController Per-Write Deadline (boundedResponseWrites) & Fail-Closed Guardrails",
				Language: model.LangGo,
				Code: `// services/ai/cmd/ai/server.go pattern: bound each SSE flush without killing slow LLM pauses.
func FlushSSESegment(w http.ResponseWriter, segment string) error {
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(time.Now().Add(10 * time.Second)); err != nil {
		return err
	}
	defer rc.SetWriteDeadline(time.Time{}) // Clear between sentences while LLM generates

	if _, err := fmt.Fprintf(w, "event: delta\ndata: %s\n\n", segment); err != nil {
		return err
	}
	return rc.Flush()
}
// Every sentence passes Rules -> Haiku -> Opus before FlushSSESegment;
// any error floors to BLOCK and logs guardrail_incidents via context.WithoutCancel(5s).`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Two Ask Onora SSE nodes handling 460/s realtime streams under 150ms p99 while meal photos take an out-of-band Splitter -> Object Store lane.",
				ProdReality:   "Live AI chat runs a 30-turn history window, consent-gated clinical context (`Load` vs `LoadWithClinical`), Thrive dining intent gating, durable Postgres `usage.Begin` leases (10 gen/min, 2m lease, fail-closed, never refunded on drop), sentence-gated `Rules -> Haiku -> Opus`, and React Native incremental `parseSSEChunk` framing.",
				BiggestCaveat: "Setting a global `http.Server.WriteTimeout` kills legitimate 45-second streaming answers mid-sentence, while omitting per-write deadlines lets dead mobile sockets leak thousands of goroutines.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Two SSE nodes are mandatory past 450/s live streams", Details: []string{"A single SSE gateway caps at 450 req/s and creates a SPOF. Running 2+ SSE nodes behind DNS/L4 LB keeps p99 <= 150ms with failover."}},
				{Lead: "Never stream multi-MB meal vision photos through chat SSE", Details: []string{"Upload meal photos out-of-band through Ingestion Splitter -> KMS Object Storage -> CDN, referencing only the signed object key inside chat."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Enforce boundedResponseWrites(10s) on every SSE Write/Flush", Details: []string{"Evicts stalled cellular readers in 10s while allowing arbitrary upstream LLM think time."}},
				{Lead: "2. Persist guardrail_incidents via context.WithoutCancel(5s)", Details: []string{"Guarantees client disconnects never erase clinical safety audit records."}},
				{Lead: "3. Implement pure incremental parseSSEChunk in React / React Native", Details: []string{"Buffer arbitrary UTF-8 stream chunks across CRLF boundaries and render calm `GUARDRAIL_NOTICE_TEXT` when blocked."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Sentence-Buffered Guardrails", WhenItWins: "Clinical AI where unsafe dosage/diagnosis advice must NEVER flash on screen.", WatchOut: "Adds ~150-300ms Time-to-First-Sentence vs. unguarded raw token streaming."},
				{Option: "SSE vs. Bidirectional WebSockets", WhenItWins: "SSE rides plain HTTP/2 TLS with trivial proxy/Caddy compatibility for request->stream AI chat.", WatchOut: "Unidirectional (client sends next prompt via HTTP POST)."},
				{Option: "Write-Through Cache for Usage Leases", WhenItWins: "Fast concurrency/rate-limit checks across multiple AI-SSE replicas.", WatchOut: "Pair with Postgres `usage.Begin` durable ledger as source of truth."},
			},
			CapacityMath: []string{
				"**SSE fleet math**: 460 streams/s / 2 AI-SSE nodes (900 req/s cap) = **51% load** with clean sub-150ms delivery.",
				"**Goroutine RAM math**: 5,000 concurrent SSE streams x ~8 KB Go stack + sentence buffer = **~40 MB RAM** per Go container.",
			},
			RulesOfThumb: []string{
				"**Always clear `SetWriteDeadline(time.Time{})` after each SSE flush**.",
				"**Guardrails MUST fail closed**: judge timeout or error = `BLOCK`, never `ALLOW`.",
				"**Keep binary meal photos out-of-band on Object Storage + CDN**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "LLM provider outage or latency spike during peak clinic hours", Details: []string{"Isolate AI-SSE behind circuit breakers and degrade to calm calibrated-notice in React (Boss 5)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Mobile user disconnects mid-response while Opus judge fires ESCALATE, losing the safety incident", Guardrail: "Write `guardrail_incidents` using `context.WithoutCancel(ctx)` with an explicit 5s timeout."},
				{Failure: "React `fetch` reader assumes one chunk == one JSON line and throws `SyntaxError` on split frames", Guardrail: "Accumulate text in an incremental `parseSSEChunk` buffer splitting strictly on double-newline event boundaries."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why does Ask Onora run Rules -> Haiku -> Opus instead of sending every sentence straight to Opus?",
					ShortAnswer: "Tiered escalation resolves 90%+ of routine sentences in microseconds (Rules) or ~80ms (Haiku), reserving expensive Opus judge latency strictly for ambiguous clinical edge cases.",
					KeyPoints:   []string{"Prior `ESCALATE` verdicts are monotonic—later stages can never downgrade them to `ALLOW`.", "Any judge error fails closed to `BLOCK`."},
				},
				{
					Question:    "How does `usage.Begin` stop a member from exhausting Anthropic spend by opening 50 parallel tabs and disconnecting?",
					ShortAnswer: "It acquires a durable Postgres lease (`ai_usage_budgets`, 10 gen/min, 2m lease, fail-closed) before calling Claude and intentionally does NOT refund the lease on client disconnect.",
					KeyPoints:   []string{"RLS restricts `ai_usage_budgets` strictly to `system:usage` and revokes `DELETE`."},
				},
				{
					Question:    "Why use an LSM-tree 16-shard DB for Ask Onora chat history?",
					ShortAnswer: "Chat turns are append-heavy sequential writes paired with reading the latest 30 turns—ideal for LSM-tree append throughput and per-member partitioning.",
					KeyPoints:   []string{"Keeps chat write bursts completely off Onora's primary ACID clinical PostgreSQL."},
				},
			},
			InterviewSoundbite: "Run 2+ dedicated Go SSE gateways with `http.ResponseController` 10s per-write deadlines, fail-closed sentence-gated `Rules -> Haiku -> Opus`, detached `WithoutCancel` safety audits, `parseSSEChunk` framing, and out-of-band S3 meal uploads.",
		},

		"boss-concierge": {
			MissionID:        "boss-concierge",
			Code:             "B4",
			Title:            "Concierge Booking, Credits & Stripe Checkout",
			Subtitle:         "Deadlock-Free Dual Advisory Locks, Sync ACID Durability & Replay-Proof Webhooks",
			ArchitectureFlow: "Clients --> 2x Sliding-Window GW --> 2x LB --> 3x Go API --> 2x Sync PG-16 + Read Replica + Outbox Queue + Watchdog",
			TopologyDiagram: `Booking & Stripe Requests (550 req/s: 160 ACID, 180 R, 90 W, 120 Abuse · Chaos 9s)
   v
Auth & Idempotency GW A/B (Sliding Window, 600 rps -> <= 5/s leaked)
   v  (cross-wired)
Checkout Reverse Proxy A/B
   v  (cross-wired)
3x Tier-2 Go Booking & Billing APIs (CommitResponseWriter + AfterCommit)
   |--(Dual Locks: member: -> provider:/resource:)--> Sync PG-16 A/B (Lv2, B-Tree, >= 99.5% Dur)
   |--(Schedule Reads: 180/s)-----------------------> Postgres Read Replica
   +--(Transactional Outbox)------------------------> Stripe & Push Queue   [Watchdog]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Onora Deadlock-Free Dual Advisory Locks & Replay-Proof Stripe Webhook",
				Language: model.LangGo,
				Code: `// booking/booking.go: global total lock ordering prevents deadlocks AND double-bookings.
func LockBookingTargets(ctx context.Context, tx *sql.Tx, memberID, targetKey string) error {
	// Rule: ALWAYS acquire member lock strictly BEFORE provider: or resource: lock!
	if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext('member:' || $1))", memberID); err != nil {
		return err
	}
	// targetKey is either "provider:<id>" or "resource:<id>" (e.g., Infrared Sauna room)
	_, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", targetKey)
	return err
}
// payments/webhook.go: HMAC verify FIRST (256KB cap) -> INSERT processed_stripe_events ON CONFLICT DO NOTHING
// -> status-predicated UPDATE (pending|processing only) -> rollback dedupe row on handler error.`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Cross-wired Sliding-Window Gateways, 3 Tier-2 Go APIs, and 2 Tier-2 Sync PG-16 primaries sustaining >= 99.5% durability through live 9-second Chaos.",
				ProdReality:   "Onora enforces a 7-state appointment lifecycle (`scheduled -> confirmed -> in_lobby -> in_room -> seen`, `no_show`, `cancelled`), symmetric `max(new, existing)` turnover buffers (e.g., 15m Sauna reset), Restore/Perform/Thrive credit ledgers, `CommitResponseWriter` (2MB buffer), `AfterCommit` Stripe expiration hooks, and periodic Stripe reconciliation.",
				BiggestCaveat: "Calling Stripe or publishing a webhook BEFORE `tx.Commit()` creates irreversible ghost charges when a concurrent transaction rolls back—always use `data.AfterCommit` or a Transactional Outbox.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Why Sync PG-16 is non-negotiable for bookings and Stripe credits", Details: []string{"Async replication can lose the last 50ms of committed charges during a primary crash; Synchronous replication guarantees >= 99.5% durability at just +12ms latency."}},
				{Lead: "Why dual advisory locks beat rigid SQL EXCLUDE constraints at Onora", Details: []string{"Member self-booking hard-blocks conflicts, 24h lead times, and capacity-1 rooms—while Care Portal staff retain warn-never-block concierge overrides."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Enforce total lock ordering (`member:` -> `provider:`/`resource:`)", Details: []string{"Eliminates AB-BA deadlocks across concurrent booking transactions."}},
				{Lead: "2. Wrap GraphQL mutations in CommitResponseWriter + AfterCommit", Details: []string{"Zero HTTP 200-on-rollback responses and zero leaked Stripe API side effects."}},
				{Lead: "3. Run periodic Stripe reconciliation + humane dunning tasks", Details: []string{"Reconciles `pending_unknown` card timeouts cleanly and assigns gentle follow-up tasks on failed autopay invoices."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Sync PostgreSQL 16 Twins", WhenItWins: "Bookings, service credits, and Stripe ledgers requiring >= 99.5% zero-loss durability.", WatchOut: "+12ms commit latency waiting on synchronous standby WAL flush."},
				{Option: "Dual Advisory Locks vs. btree_gist EXCLUDE", WhenItWins: "Advisory locks allow staff warn-never-block overrides while hard-blocking member self-booking.", WatchOut: "Requires disciplined Go code enforcing total lock ordering everywhere."},
				{Option: "Transactional Outbox vs. Dual Write", WhenItWins: "Outbox writes booking + event in ONE SQL tx—zero lost webhooks on crash.", WatchOut: "Requires an outbox relay polling or CDC stream to push into the Queue."},
			},
			CapacityMath: []string{
				"**SQL write capacity**: 160 ACID + 90 writes = **250 writes/s** -> needs **2x Tier-2 Sync PG-16** (2 x 227 = 455 req/s) so losing 1 node during Chaos still keeps durability >= 99.5%.",
				"**Read offload**: 180/s schedule reads shift to the **Read Replica** (260 req/s cap), protecting primary lock latency.",
			},
			RulesOfThumb: []string{
				"**Never call Stripe inside an uncommitted SQL transaction**.",
				"**Always verify Stripe HMAC signature BEFORE touching PostgreSQL**.",
				"**Roll back `processed_stripe_events` on error so Stripe retries succeed cleanly**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "National clinic network combines billing with all 7 other clinical workloads", Details: []string{"Advance to Boss 5 to isolate Sync PG-16 Billing inside a full 11-lane platform."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Booking A locks Sauna then Member, while Booking B locks Member then Sauna -> Postgres deadlock", Guardrail: "Enforce global total lock order (`member:` strictly before `provider:` or `resource:`)."},
				{Failure: "Out-of-order Stripe webhook (`payment_intent.processing` arrives after `succeeded`) regresses paid booking", Guardrail: "Guard updates with status predicates (`WHERE status IN ('pending', 'processing')`)."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "How does Onora prevent a member from double-spending their $800/mo Perform service credit across two rapid taps?",
					ShortAnswer: "Acquiring `pg_advisory_xact_lock('member:' || id)` serializes concurrent bookings for that member inside an ACID transaction, combined with idempotent request keys and an append-only credit ledger.",
					KeyPoints:   []string{"Balance checks and credit debits execute atomically inside the locked transaction.", "`CommitResponseWriter` guarantees the client sees success only after `tx.Commit()` finishes."},
				},
				{
					Question:    "Why must `processed_stripe_events` insert happen inside the SAME transaction as the payment state update?",
					ShortAnswer: "If the dedupe row committed separately and the handler crashed before updating the invoice, Stripe's retry would see the dedupe row and skip applying the payment forever.",
					KeyPoints:   []string{"One atomic tx means handler errors roll back the dedupe row so Stripe's retry processes cleanly."},
				},
				{
					Question:    "How does Onora enforce that a physical room booking (Infrared Sauna) never also books a care provider by mistake?",
					ShortAnswer: "A database `CHECK` constraint enforces `XOR(care_staff_id, resource_id)` alongside symmetric `max(new, existing)` turnover buffers (e.g., 15 minutes for Sauna cleanup).",
					KeyPoints:   []string{"Schema invariants catch domain bugs even if multiple endpoints create bookings."},
				},
			},
			InterviewSoundbite: "Guard concierge bookings and Stripe credits with total-order dual advisory locks (`member:` -> `resource:`), `CommitResponseWriter`, `AfterCommit` + Outbox Queue, HMAC-first replay-proof webhooks, and Sync PG-16 twins (>= 99.5% durability).",
		},

		"boss-national": {
			MissionID:        "boss-national",
			Code:             "B5",
			Title:            "Onora National Multi-Clinic Platform",
			Subtitle:         "All 11 Clinical Lanes, Bulkhead Isolation, Cell Rollouts & Nonstop Chaos Survival",
			ArchitectureFlow: "Clients + 6AM Burst --> DNS(Lv2) --> CDN/Blob + AI-SSE + 2x GW --> (Splitter->Q->Vitality->Blob) + 2x LB --> (3x Go API Lv3 + HITL Lv2) --> Valkey Lv2 + Sharded LSM Lv2 + Sync PG-16 Lv2 + Watchdog",
			TopologyDiagram: `National Network + 6 AM Multi-Clinic Burst (1,530 req/s · ALL 8 Traffic Classes · Chaos 10s)
   v
National Anycast DNS (Lv2)
   |--(Static 520/s)-------> Edge CDN -----------------> Encrypted Clinical Vault
   |--(Live AI 120/s)------> Ask Onora AI-SSE ---------> Queue / 16-Shard LSM DB
   +--(Dynamic/Batch/ACID)-> Auth GW A/B (900 rps)
          |--(Batch 70/s)--> Splitter -> Queue -> Vitality Pool (Lv2) -> Vault
          +--(API/ACID)----> LB A/B (cross-wired)
                                |--(Burst)--> HITL Pool (Lv2) ---> Valkey / Sharded DB
                                +--(Core)---> 3x Go API (Lv3)
                                                 |--(Reads)----> Valkey Cache (Lv2)
                                                 |--(Telemetry)-> 16-Shard LSM DB (Lv2)
                                                 +--(ACID 60/s)-> Sync PG-16 Billing (Lv2)  [Watchdog]`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "React useSyncExternalStore MealWorkspaceController + Optimistic Conflict Preservation",
				Language: model.LangTypeScript,
				Code: `// apps/staff-web pattern: optimistic conflict preservation via useSyncExternalStore.
export function useMealPlanWorkspace(controller: MealWorkspaceController) {
  const snapshot = useSyncExternalStore(
    controller.subscribe,
    controller.getSnapshot,
  );
  // Every mutation carries an idempotent UUID requestId + expectedVersion.
  // On HTTP 409 CONFLICT, local clinician text stays intact for explicit Reapply or Use Latest.
  return {
    ...snapshot,
    saveWeek: (draft: WeekDraft) =>
      controller.commit({
        requestId: crypto.randomUUID(),
        expectedVersion: snapshot.version,
        draft,
      }),
  };
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "All 11 clinical infrastructure lanes isolated on one canvas surviving node crashes, 2.2x morning spikes, and DDoS waves every 10 seconds under $420/hr.",
				ProdReality:   "At national multi-clinic scale, Onora deploys identical self-contained regional **cells** (starting with the Chattanooga cell), gates progressive deploys on clinical North-Star SLIs, isolates Anthropic/Voyage/Stripe behind circuit breakers, and keeps React calm via calibrated-notice degradation and `useSyncExternalStore` conflict preservation.",
				BiggestCaveat: "Letting one shared database or one shared Go worker pool carry billing, AI streaming, wearable batches, and static assets creates catastrophic correlated failures during peak chaos.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Polyglot persistence matches each clinical workload to its ideal store", Details: []string{"KMS Object Store + CDN for lab PDFs/SPA; Valkey for 4ms Care Portal reads; 16-shard LSM for wearable/chat telemetry; Sync PG-16 (B-Tree) strictly for ACID bookings and Stripe billing."}},
				{Lead: "Circuit breakers + bulkheads contain external vendor outages", Details: []string{"If Anthropic or Expo Push degrades, Ask Onora shows a calm calibrated-notice while Care Portal charting and Stripe checkouts remain at 99.99% uptime."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Deploy cell-by-cell gated on North-Star clinical SLIs", Details: []string{"Canary 1% -> Chattanooga cell -> regional cells; auto-rollback on chart 5xx, booking commit errors, or guardrail failures."}},
				{Lead: "2. Enforce Adaptive Concurrency + Little's Law load shedding", Details: []string{"Shed non-critical analytics/AI drafts before clinical charting or booking latency degrades."}},
				{Lead: "3. Rehearse Chaos Game Days across every lane quarterly", Details: []string{"Test node kills, Anthropic timeouts, Stripe webhook replays, and PG-16 failover promotion."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Regional Clinic Cells", WhenItWins: "Bounding bad-release and outage blast radius across 10+ cities.", WatchOut: "Adds cell routing control plane and cross-cell reporting aggregation."},
				{Option: "Polyglot Data Planes", WhenItWins: "1,500+ req/s mixed clinical workloads with conflicting ACID vs. append needs.", WatchOut: "Higher operational surface area—earn each store via real bottlenecks."},
			},
			CapacityMath: []string{
				"**Peak compute**: 3x Tier-3 Go APIs = **1,092 req/s** capacity—absorbing 380 R + 110 W + 140 Burst + 60 ACID = **690 req/s** even if 1 Go node crashes (728 req/s remaining!).",
				"**Budget headroom**: Full 11-lane reference costs **~$338/hr** (leaving $82/hr headroom under the $420/hr national ceiling).",
			},
			RulesOfThumb: []string{
				"**Isolate ACID billing/bookings from every noisy neighbor**.",
				"**Degrade AI calmly (calibrated-notice); never block clinical charting on LLM calls**.",
				"**Roll out changes to one clinic cell before touching the national fleet**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "1M+ daily sessions and 2x peak launch stress testing", Details: []string{"Proceed to the Onora Clinic Scale Lab (∞) to validate DAU -> QPS sizing interactively."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Anthropic 10s latency spike exhausts shared API goroutines across Care Portal", Guardrail: "Isolate `services/ai` in its own deployment with `WithMaxRetries(0)`, circuit breakers, and `boundedResponseWrites(10s)`."},
				{Failure: "Two coaches edit James Whitfield's weekly meal plan concurrently and overwrite each other", Guardrail: "Use `MealWorkspaceController` (`useSyncExternalStore`) + optimistic `expectedVersion` + Postgres `SAVEPOINT`."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why keep Sync PostgreSQL 16 strictly separate from the 16-shard LSM Telemetry DB in Boss 5?",
					ShortAnswer: "Bulkhead isolation and polyglot persistence: 6 AM wearable surges and chat writes must never trigger lock contention or compaction pauses on ACID concierge bookings and Stripe billing.",
					KeyPoints:   []string{"Billing only needs ~60 ACID req/s—fitting cleanly on Tier-2 Sync PG-16 at >= 98% durability.", "Telemetry and moments burst wildly—fitting Valkey + 16-shard LSM DB."},
				},
				{
					Question:    "How do you roll out a risky Go or Postgres migration safely across 20 Onora clinics?",
					ShortAnswer: "Ship backward-compatible expand-and-contract Atlas migrations and promote Go binaries progressively: 1% canary -> 1 regional cell -> remaining cells, gated automatically on clinical SLIs.",
					KeyPoints:   []string{"Never run destructive `DROP COLUMN` until every cell runs code that no longer reads the column."},
				},
				{
					Question:    "What makes Onora's `MealWorkspaceController` a Staff-level React pattern?",
					ShortAnswer: "Wiring an external state machine via `useSyncExternalStore` handles per-week in-flight ops, idempotent `requestId` UUIDs, optimistic version conflict recovery preserving coach text, and dirty-form leave guards tear-free.",
					KeyPoints:   []string{"Keeps complex clinical conflict semantics testable in pure TypeScript outside React render cycles."},
				},
			},
			InterviewSoundbite: "Run Onora nationally as bulkhead-isolated regional cells with polyglot persistence (CDN/S3, AI-SSE, Queue+Workers, Valkey+LSM Telemetry, isolated Sync PG-16 Billing), Watchdog healing, and progressive SLI-gated rollouts.",
		},

		"sandbox": {
			MissionID:        "sandbox",
			Code:             "∞",
			Title:            "Onora Clinic Scale Lab",
			Subtitle:         "Back-of-the-Envelope DAU -> Peak QPS Sizing, PACELC & Incremental Evolution",
			ArchitectureFlow: "Demand Model (DAU x req/day x peak) --> Measure Bottleneck --> Evolve 1 Tier --> Record Baseline Delta --> Crash Drill",
			TopologyDiagram: `Onora Clinic Scale Lab Formula:
   Requests/Day  = DailyUsers * RequestsPerUserPerDay
   Average QPS   = Requests/Day / 86,400
   Peak QPS      = Average QPS * PeakMultiplier  (4x-5x at 7 AM clinic opening)

Workload Profiles:
   * Mixed Clinic (Default): Reads = 60% Static SPA/PDF + 40% GraphQL
                             Writes = 90% Chart/Check-In + 10% Wearable Batches
   * Portal & API Only:      100% Dynamic GraphQL/REST Reads & Writes

1M National Example: 1,000,000 * 20 / 86,400 * 5x = 1,158 Peak req/s`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go Back-of-the-Envelope Clinic Demand Sizing Helper",
				Language: model.LangGo,
				Code: `// Exact Scale Lab formula mirrored on the Go backend (POST /api/scale/estimate):
func PeakClinicQPS(dailyUsers, reqPerUserPerDay, peakMultiplier float64) (avgQPS, peakQPS float64) {
	reqPerDay := dailyUsers * reqPerUserPerDay
	avgQPS = reqPerDay / 86400.0
	peakQPS = avgQPS * peakMultiplier
	return avgQPS, peakQPS
}
// 10k Clinic:   10,000 * 15 / 86,400 * 4x =     7 peak req/s (single Lightsail box!)
// 100k Network: 100,000 * 20 / 86,400 * 5x =   116 peak req/s (Caddy + 2 Go + Valkey + PG16)
// 1M National:  1,000,000 * 20 / 86,400 * 5x = 1,158 peak req/s (CDN + HA + Replicas/Shards)`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Instant bottleneck diagnosis, Recorded Baseline delta comparisons, 5-stack cost/p99 comparison, and live Lose a Server crash drills.",
				ProdReality:   "Real engineering teams rarely start at 1M daily sessions—winning Staff designs prove you can start lean on Lightsail at 10k members, measure the first true saturation point, and evolve cleanly along seams to 1M and 2x Peak without rewrites.",
				BiggestCaveat: "Over-engineering a 10k-member clinic with 16 shards and 5 queues burns budget and creates needless failure modes; under-sizing a 1M peak without CDN or HA causes immediate outages.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Always compute demand in the first 5 minutes of an architecture review", Details: []string{"Rounding 1 day to ~100,000s (86,400s exact) instantly shows whether CPU, static egress, DB reads, or DB writes is your true limiting factor."}},
				{Lead: "Change ONE variable at a time and compare against Recorded Baseline", Details: []string{"Measure how much p99, availability, and $/hr move per architectural change—and know which tier you intentionally defer until 2x Peak."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Apply 1M National (Mixed Clinic) and click Record Baseline", Details: []string{"Observe why CDN misses and batch uploads stall the starter graph."}},
				{Lead: "2. Wire Object Store behind CDN + Ingestion Splitter behind Gateway", Details: []string{"Watch availability and p99 recover while comparing $/hr deltas."}},
				{Lead: "3. Switch to Portal & API Only and run Lose a Server", Details: []string{"Verify twin Gateways, LBs, upgraded Cache/PG-16, and Watchdog hold >= 97% uptime through crashes."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Onora Lightsail Stack", WhenItWins: "Lowest hourly cost for single-clinic and early regional growth.", WatchOut: "Manual HA/managed add-ons once scaling to national density."},
				{Option: "AWS / GCP Production", WhenItWins: "Managed multi-AZ Aurora/AlloyDB, CloudFront/Cloud CDN, and HIPAA BAA turnkeys.", WatchOut: "Cross-AZ transfer fees and higher baseline DB floors."},
				{Option: "Kubernetes OSS", WhenItWins: "Cloud portability, fine-grained HPA/KEDA/Envoy control at large fleet density.", WatchOut: "Highest Day-2 platform engineering ownership."},
			},
			CapacityMath: []string{
				"**10k Clinic**: 150k req/day -> **~2 avg / 7 peak req/s** (1 Lightsail host runs comfortably!).",
				"**100k Network**: 2M req/day -> **~23 avg / 116 peak req/s** (2 Go APIs + Valkey + PG-16).",
				"**1M National**: 20M req/day -> **~232 avg / 1,158 peak req/s** (CDN + HA multi-lane).",
				"**2x Peak**: 40M req/day -> **~463 avg / 2,315 peak req/s** (Tier-2/3 HA + Shards).",
			},
			RulesOfThumb: []string{
				"**Use 86,400s/day (approx 10^5s) for rapid mental QPS checks**.",
				"**Never pay for sharding before writes actually saturate a tuned primary**.",
				"**State what you intentionally defer as clearly as what you build today**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Moving from 1M National to 2x Peak (2,315 peak req/s)", Details: []string{"Test both Mixed Clinic and Portal & API Only profiles, then inspect your Code & IaC export across all 5 stacks."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Sizing infrastructure for average QPS (232/s) instead of 5x morning peak (1,158/s)", Guardrail: "Always size active capacity for peak multiplier plus N+1 node-loss headroom."},
				{Failure: "Adding 5 tiers simultaneously without a baseline makes cost and latency regressions impossible to attribute", Guardrail: "Record Baseline before each step and isolate one change per experiment."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why does PACELC matter more than CAP alone when presenting your Scale Lab architecture?",
					ShortAnswer: "Network partitions are rare, whereas every single day your clinic chooses Latency vs. Consistency (EL vs. EC): fast cached/replica dashboards vs. strictly synchronous ACID bookings.",
					KeyPoints:   []string{"Explicitly classify each store: Sync PG-16 = PC/EC; Valkey + LSM Telemetry = PA/EL."},
				},
				{
					Question:    "At 1,158 peak req/s (90% reads, 10% writes), why would a Staff Engineer intentionally defer database sharding?",
					ShortAnswer: "Only ~116 writes/s hit storage—well within a single Tier-2 Sync PostgreSQL 16 primary—while CDN and Valkey absorb the 1,042 reads/s without paying the permanent join/ops tax of sharding.",
					KeyPoints:   []string{"Defer sharding until sustained writes approach primary capacity (2x Peak or continuous wearable streams)."},
				},
				{
					Question:    "How do you compare Onora Lightsail, AWS, GCP, and Kubernetes OSS fairly in a Staff debrief?",
					ShortAnswer: "Compare total hourly/monthly spend, p99 latency, HIPAA BAA compliance, managed HA failover speed, and Day-2 platform engineering headcount required.",
					KeyPoints:   []string{"The Studio Debrief evaluates all 5 stacks using the exact same `NodeHourlyCost` function so trade-offs are transparent."},
				},
			},
			InterviewSoundbite: "Size from DAU x req/day / 86,400 x peak, prove every tier against a recorded baseline, survive a server loss cleanly, and defend simplicity by naming exactly which complexity you defer until 2x Peak.",
		},
	}
}
