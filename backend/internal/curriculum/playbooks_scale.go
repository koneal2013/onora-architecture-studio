package curriculum

import "github.com/koneal2013/onora-architecture-studio/backend/internal/model"

func scalePlaybooks() map[string]model.LessonPlaybook {
	return map[string]model.LessonPlaybook{
		"L6": {
			MissionID:        "L6",
			Code:             "06",
			Title:            "7 AM Wearable & Lab Ingestion Pipeline",
			Subtitle:         "Chunked Uploads, Durable Queues & Bounded Go Vitality Worker Pools",
			ArchitectureFlow: "Reverse Proxy --> Ingestion Splitter --> Durable Queue --> Vitality Workers --> Object Store & PG-16",
			TopologyDiagram: `7:00 AM Whoop / Oura / Garmin Webhooks + /ingest/labs (45 batches/s)
   v
Reverse Proxy (L7: /ingest/* split from /query)
   |
   +--(Chart Reads: 140/s)--> 2x Go APIs --> Valkey --> PG-16
   |
   +--(Bulk Batches: 45/s)--> Ingestion Splitter (4 chunks, SHA-256)
                                 | (HTTP 202 Accepted)
                                 v
                              Durable Job Queue (NATS / SQS + DLQ)
                                 v
                              Bounded Go Vitality Workers (idempotent upsert +
                              4-pillar weight renormalization) --> Object Store / CDN`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go Bounded Worker Pool + Idempotent Biomarker Upsert",
				Language: model.LangGo,
				Code: `// Bounded Go worker pool drains wearable/lab chunks without saturating pgxpool.
func RunVitalityWorkers(ctx context.Context, jobs <-chan LabChunkJob, workers int, db *sql.DB) {
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					// Idempotent upsert keyed on (member_id, batch_id, analyte_code)
					_ = upsertAndRecomputeVitality(ctx, db, job)
				}
			}
		}()
	}
	wg.Wait()
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Heavy batch trucks splitting into crisp sub-chunks along `LB -> Splitter -> Queue -> Vitality Worker -> Object Store`.",
				ProdReality:   "Today Onora's `POST /ingest/labs` runs `vitality.Recompute` synchronously under a 1MB/500-row cap. At multi-clinic scale, issuing presigned S3 upload links (or accepting webhook payloads with HTTP 202), queueing jobs on NATS/SQS, and coalescing per-member recomputes keeps live charts unaffected.",
				BiggestCaveat: "At-least-once queues WILL redeliver jobs when a worker restarts mid-batch; without idempotent `ON CONFLICT` keys, retries corrupt lab counts and waste CPU.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Decouple arrival spikes from database write pace", Details: []string{"7 AM wearable bursts arrive 10x faster than average; a Durable Job Queue buffers arrival spikes while bounded Go workers keep Postgres below 60% load."}},
				{Lead: "Coalesce rapid updates per member before recomputing Vitality", Details: []string{"If Whoop pushes sleep, HRV, and recovery within 20 seconds, coalesce them into one deterministic 4-pillar `vitality.Recompute` run."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Bound HTTP ingress strictly (1MB/500 rows) and return 202 Accepted", Details: []string{"Verify webhook HMAC or Clerk JWT first, write raw payload to Object Store, persist `ACCEPTED` status, and enqueue."}},
				{Lead: "2. Configure Dead-Letter Queue (DLQ) after 5 exponential-backoff retries", Details: []string{"Malformed external vendor payloads quarantine safely instead of blocking healthy members."}},
				{Lead: "3. Surface calm async sync status in React", Details: []string{"Show 'Syncing labs...' with optimistic progress instead of spinning a 30-second HTTP spinner."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Work Queue (SQS / NATS WorkQueue)", WhenItWins: "Independent wearable/lab jobs needing simple scaling and per-message DLQs.", WatchOut: "Acknowledged jobs vanish; no multi-consumer replay."},
				{Option: "Event Log (Kafka / NATS Stream)", WhenItWins: "Multiple downstream consumers (Vitality, HITL, analytics) needing ordered replay.", WatchOut: "+2ms broker latency and partition-count scaling discipline."},
				{Option: "Resumable Multipart vs. Aligned Slices", WhenItWins: "Multipart works for any file; Window-Aligned slices maximize parallel worker throughput (+25%).", WatchOut: "Aligned slicing requires parsing payload headers at ingest."},
			},
			CapacityMath: []string{
				"**Chunk fan-out**: 45 batches/s x 4 chunks = **180 chunks/s**—comfortably inside 1 Queue (800 req/s) and 1 Vitality Worker (220 req/s).",
				"**Queue burst headroom**: 10x 7 AM spike for 60s = 27,000 jobs -> drains in ~2 minutes with 1-2 autoscaled Go worker pools.",
			},
			RulesOfThumb: []string{
				"**Never block interactive HTTP APIs on heavy parsing or scoring**.",
				"**Design every queue consumer for at-least-once duplicate delivery**.",
				"**Isolate poison payloads into a DLQ with alerting**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Single Vitality Worker hits 220 chunks/s ceiling during multi-clinic expansion", Details: []string{"Add a second Vitality Worker pool or switch Splitter to Window-Aligned mode (Boss 1)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Poison malformed lab JSON retries infinitely and starves worker pool", Guardrail: "Cap maxReceiveCount=5 and route failures to an audited Dead-Letter Queue."},
				{Failure: "Unbounded goroutine spawning (`go recompute(job)`) OOM-kills Go container at 7:00 AM", Guardrail: "Use a fixed-size worker pool (or weighted semaphore) matched to `pgxpool.MaxConns`."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why return HTTP 202 Accepted on bulk lab/wearable ingestion instead of waiting for vitality.Recompute?",
					ShortAnswer: "Decoupling admission from scoring prevents 7 AM spikes from pinning API goroutines and exhausting Postgres connections.",
					KeyPoints:   []string{"Clients poll or subscribe to status while workers drain the queue smoothly.", "Failed vendor retries safely hit the idempotent `batch_id` state machine."},
				},
				{
					Question:    "How do you preserve Onora's honest-data Vitality math when partial wearable signals arrive out of order?",
					ShortAnswer: "Upsert immutable timestamped signal facts idempotently first, then recompute the 4-pillar score deterministically with pro-rata weight renormalization.",
					KeyPoints:   []string{"Order of arrival no longer corrupts final score because recompute reads the canonical normalized window."},
				},
				{
					Question:    "When should clients upload directly to S3 via presigned URLs instead of posting through Go?",
					ShortAnswer: "For multi-MB lab PDFs and meal photos—so gigabytes of binary bytes bypass Go RAM and network interfaces completely.",
					KeyPoints:   []string{"Go verifies auth, mints a short-lived KMS-encrypted presigned PUT URL, and validates S3 completion events asynchronously."},
				},
			},
			InterviewSoundbite: "Move 7 AM wearable syncs and `vitality.Recompute` off synchronous HTTP handlers: return 202 Accepted into a Durable Queue drained by a bounded, idempotent Go worker pool with a DLQ.",
		},

		"L7": {
			MissionID:        "L7",
			Code:             "07",
			Title:            "Dual-Surface Auth Gateway, Rate Limits & PHI Shield",
			Subtitle:         "Clerk JWKS, GraphQL Static AST Cost Guards & Defense-in-Depth HIPAA Privacy",
			ArchitectureFlow: "Clients + Probes --> Clinic DNS --> Auth Gateway (WAF + AST Guard + 429) --> LB --> Go APIs (Forced RLS)",
			TopologyDiagram: `Members, Staff & 160/s Abuse Probes
   v
Clinic DNS (NO direct bypass wire to LB!)
   +--(Static: 100/s)--> Edge CDN --> Object Store
   +--(Dynamic + Probes)--> Auth Gateway & PHI Shield (rateLimitRps: 750)
                               * WAF bot rules + HTTP 429 Token Bucket / Sliding Window
                               * Clerk JWKS JWT verify + gql/limits.go AST cost <= 20,000
                               v
                            Protected Reverse Proxy --> 3x Go APIs --> PG-16 (Forced RLS)`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Go GraphQL Static AST Cost & Depth Guard (Onora gql/limits.go Pattern)",
				Language: model.LangGo,
				Code: `// Pre-execution GraphQL DoS guard: reject expensive ASTs before opening a Postgres tx.
type QueryLimits struct {
	MaxBodyBytes       int64 // 256 KiB
	MaxTokens          int   // 16,384
	MaxDepth           int   // 12
	MaxSelections      int   // 2,000 expanded fields
	MaxEstimatedCost   int   // 20,000 (accounts for list fan-out, e.g., 70 meals/week)
}

func EnforceGraphQLGuard(doc *ast.QueryDocument, lim QueryLimits) error {
	if err := detectCyclicFragments(doc); err != nil {
		return err
	}
	depth, selections, cost := walkStaticCost(doc)
	if depth > lim.MaxDepth || selections > lim.MaxSelections || cost > lim.MaxEstimatedCost {
		return ErrQueryComplexityExceeded // HTTP 400/429 before any SQL query executes
	}
	return nil
}`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "One Auth Gateway node dropping >= 85% of red attack packets cleanly once the direct DNS -> LB bypass wire is deleted.",
				ProdReality:   "Onora layers edge WAF + **Clerk JWKS** JWT checks + **gql/limits.go** static AST complexity guards + **apps/staff-web** role-parameterized GraphQL (`rosterQuery(deskOnly)`) + **PostgreSQL Forced RLS** + zero-PHI lock-screen push copy.",
				BiggestCaveat: "A single forgotten bypass route (an un-firewalled origin IP or direct LB wire) completely defeats your edge WAF—lock origin security groups strictly to gateway/CDN CIDRs.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Why GraphQL requires AST cost analysis in addition to HTTP rate limits", Details: []string{"One single HTTP POST can request 100 patients x 70 meals x nested protocols, burning seconds of Postgres CPU while counting as just '1 request' in an IP rate limiter."}},
				{Lead: "Scrub PHI from every gateway log and notification payload", Details: []string{"Never log Authorization headers, lab values, or member emails; lock-screen push notifications use generic text ('You have an update. Open Onora to view it.')."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Lock origin ingress to Auth Gateway / CDN only (zero direct bypass)", Details: []string{"Verify security groups and DNS aliases eliminate direct origin access."}},
				{Lead: "2. Enable pre-execution GraphQL AST limits + 100-entry LRU doc cache", Details: []string{"Keeps static cost checks sub-millisecond on repeated Care Portal queries."}},
				{Lead: "3. Configure distributed atomic rate limiting (Valkey Lua / Envoy)", Details: []string{"Return HTTP 429 with `Retry-After` headers before Go handlers touch Postgres."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Token Bucket (rateLimitRps)", WhenItWins: "Normal React/Apollo usage where opening a chart fires 4-6 parallel requests in a short burst.", WatchOut: "Brief boundary double-bursts can pass across refill edges."},
				{Option: "Sliding Window", WhenItWins: "Login endpoints, Stripe checkout, and active credential-stuffing waves (+15% block efficiency).", WatchOut: "Tracks more per-caller state and adds +2ms inspection latency."},
				{Option: "Stateless JWT vs. Central Session Store", WhenItWins: "Short-lived Clerk JWTs verify in microseconds at the edge with zero DB hops.", WatchOut: "Immediate mid-TTL revocation requires a lightweight Valkey denylist or short TTLs."},
			},
			CapacityMath: []string{
				"**Attack shedding**: Dropping 160/s probes at Auth Gateway saves **160 / 140 = 1.15 full Go API containers** worth of CPU and eliminates wasted RLS txns.",
				"**Gateway sizing**: 280 legitimate dynamic req/s + 160 attacks/s = 440 req/s—comfortably below 750 req/s tuned limit.",
			},
			RulesOfThumb: []string{
				"**Zero bypass paths**: enforce origin firewall rules so no traffic skips the Gateway.",
				"**Reject invalid bodies, tokens, and deep ASTs BEFORE starting a Postgres transaction**.",
				"**Enforce role boundaries in React UI, Go resolvers, AND Forced Postgres RLS**.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Single Auth Gateway is a SPOF during DDoS or crash", Details: []string{"Run 2 cross-wired Auth Gateways in HA missions (Lesson 9, Boss 2, Boss 4, Boss 5)."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Setting rateLimitRps too low (e.g., 200) throttles real clinicians during morning clinic opening", Guardrail: "Size rateLimitRps with 2x headroom over normal peak and separate per-IP/per-user keys from global caps."},
				{Failure: "front_desk user requests clinical GraphQL fields via crafted API call", Guardrail: "Go resolvers intersect Clerk `roles` claims and Postgres Forced RLS denies clinical tables regardless of client payload."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "How does Onora stop a malicious client from taking down /care/query with a single GraphQL request?",
					ShortAnswer: "gql/limits.go bounds HTTP body (256KB), tokens (16k), depth (12), expanded fields (2,000), cyclic fragments, and estimated cost (20,000) before execution.",
					KeyPoints:   []string{"Caching parsed/validated query documents in an LRU cache keeps overhead near zero.", "Cost multipliers reflect real schema fan-out (e.g., weekly meal lists and Relay connections)."},
				},
				{
					Question:    "How do you run distributed rate limiting across 10 Auth Gateway instances without race conditions?",
					ShortAnswer: "Execute token-bucket or sliding-window check-and-decrement atomically inside Valkey via a single Lua script (or local batched quotas at huge QPS).",
					KeyPoints:   []string{"Fail-open vs. fail-closed depends on route sensitivity (fail-closed on password reset/AI usage, fail-open with local cap on general reads)."},
				},
				{
					Question:    "How does apps/staff-web protect PHI when a shared clinic workstation switches from Dr. Elena Vasquez to Bobby Alvarez?",
					ShortAnswer: "Render-time viewer identity masking synchronously hides prior session state on token/role change while tearing down in-flight reads via useClinicalRead.",
					KeyPoints:   []string{"Never rely solely on async `useEffect` cleanup to hide clinical charts during sign-out."},
				},
			},
			InterviewSoundbite: "Close every edge bypass wire and layer WAF rate limiting, Clerk JWKS verification, `gql/limits.go` AST cost guards, and Forced PostgreSQL RLS so bad traffic drops at the door without touching PHI.",
		},

		"L8": {
			MissionID:        "L8",
			Code:             "08",
			Title:            "Multi-Clinic Partitioning & High-Write Telemetry",
			Subtitle:         "Citus Shard Proxy, Consistent Hashing, LSM-Trees & Partition Key Math",
			ArchitectureFlow: "5x Go APIs + Valkey Cache --> Shard Proxy / Citus --> 2x Partitioned Telemetry DBs (LSM-Tree)",
			TopologyDiagram: `5x Go API Services (260 reads/s + 260 writes/s)
   |--(Reads)--> Valkey Cache (Cache-Aside, >= 45% hit)
   |                 |--(Misses)-->+
   +--(Writes: 260/s)------------->+--> Shard Proxy / Citus (3ms, pools conns)
                                           | hash(member_id) -> consistent ring
                                           +--> Telemetry Shard A (Keys 0-50%, LSM, 4s)
                                           +--> Telemetry Shard B (Keys 50-100%, LSM, 4s)`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "PostgreSQL / Citus Distributed Telemetry Schema & Partition Key",
				Language: model.LangGo,
				Code: `-- Co-locate high-write telemetry by member_id so single-patient chart queries hit ONE shard.
CREATE TABLE wearable_telemetry (
    member_id   UUID        NOT NULL,
    recorded_at TIMESTAMPTZ NOT NULL,
    metric_kind TEXT        NOT NULL,
    value_num   DOUBLE PRECISION NOT NULL,
    PRIMARY KEY (member_id, recorded_at, metric_kind)
);

-- Citus distribution routes every read/write for James Whitfield straight to his owning shard:
SELECT create_distributed_table('wearable_telemetry', 'member_id');

-- Go queries ALWAYS supply member_id so Shard Proxy avoids expensive scatter-gather:
-- SELECT recorded_at, value_num FROM wearable_telemetry
-- WHERE member_id = $1 AND recorded_at >= NOW() - INTERVAL '30 days' ORDER BY recorded_at DESC;`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "One Shard Proxy cleanly hashing 260 writes/s + cache misses across two LSM-tree shard groups under 140ms p99.",
				ProdReality:   "Sharding is a permanent architectural commitment: cross-shard SQL JOINs and distributed ACID transactions become slow or unsupported. Production clinics keep bookings/credits unsharded on PostgreSQL 16 and shard only high-write telemetry/chat tables.",
				BiggestCaveat: "Picking a monotonic shard key (like `created_at`) or a skewed key (like `clinic_id` when Chattanooga holds 60% of members) sends all peak writes to ONE hot shard—defeating sharding entirely.",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Why adding Read Replicas never fixes a write bottleneck", Details: []string{"Every Read Replica must replay 100% of primary writes via WAL; only partitioning writes across independent primary shards scales write throughput."}},
				{Lead: "Choose a Shard Proxy (Citus/Vitess) when multiple Go services share shards", Details: []string{"Keeps `services/api` and `services/ai` talking to one logical SQL endpoint while the proxy pools connections and orchestrates online shard splits."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Enforce partition key (`member_id`) on every query in Go", Details: []string{"Reject scatter-gather queries without a partition key in staging tests."}},
				{Lead: "2. Dual-write and backfill behind the Shard Proxy", Details: []string{"Shadow-write new telemetry rows to shards, verify checksum parity against PG-16, then cut over reads and writes without downtime."}},
				{Lead: "3. Monitor per-shard skew and LSM compaction p99", Details: []string{"Alert if the hottest shard exceeds 1.5x median write QPS."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Consistent Hashing", WhenItWins: "Even write distribution across members; adding a shard migrates only ~1/N keys.", WatchOut: "Global sorted time-range scans fan out across every shard."},
				{Option: "Key-Range Partitioning", WhenItWins: "Ordered range queries and easy partition drops (-3ms reads).", WatchOut: "Newest timestamp or flagship clinic can create a hot shard (-10% write cap)."},
				{Option: "Proxy Router vs. Smart Go Client", WhenItWins: "Proxy hides resharding and pools sockets (+3ms); Smart Client saves 2ms and 15% cost.", WatchOut: "Smart Client couples every binary deploy to live shard map changes."},
			},
			CapacityMath: []string{
				"**Write scaling**: 260 writes/s across 2 Sharded DBs (650 req/s base each, LSM +25%) = ~16% load per shard group with massive growth headroom.",
				"**Annual telemetry storage**: 260 writes/s x 86,400 x 1.5 KB = **33.7 GB/day (~12.3 TB/yr raw, ~37 TB @ 3x repl)**.",
			},
			RulesOfThumb: []string{
				"**Shard last—only after indexes, Valkey, CDN, queues, and replicas are exhausted**.",
				"**Never shard by timestamp alone** (guarantees a hot newest shard).",
				"**Keep strict ACID billing/bookings on unsharded PG-16** alongside sharded telemetry.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Single Shard Proxy becomes a SPOF", Details: []string{"Deploy 2 stateless Shard Proxies for HA failover."}},
				{Lead: "Cross-clinic analytics cannot scan shards live", Details: []string{"Stream shard CDC events to an offline analytical warehouse."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "A missing `member_id` filter triggers scatter-gather across all 16 shards and spikes p99", Guardrail: "Enforce shard-key linters/middleware in Go and set strict `statement_timeout` on shard nodes."},
				{Failure: "Using `hash(key) % N` forces near-100% data reshuffle when adding a shard", Guardrail: "Use Consistent Hashing with 100-200 virtual nodes per physical shard."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why did adding a Read Replica leave Primary PG-16 melting in Lesson 8?",
					ShortAnswer: "Read Replicas only offload reads—all 260 writes/s still serialize on the single primary (130 req/s cap).",
					KeyPoints:   []string{"Only horizontal sharding multiplies write primaries.", "Pairing Valkey Cache (reads) with Shard Proxy -> LSM Shards (writes) fixes both axes cleanly."},
				},
				{
					Question:    "How do you support a clinic-wide Care Portal query ('all members with ApoB > 100') once telemetry is sharded by member_id?",
					ShortAnswer: "Avoid live scatter-gather across shards—maintain an asynchronous global secondary index or read-optimized projection via CDC.",
					KeyPoints:   []string{"Single-patient chart loads stay fast single-shard lookups.", "Cross-patient cohort filters read from a dedicated read projection or analytical replica."},
				},
				{
					Question:    "Why pair Consistent Hashing with LSM-Tree storage for multi-clinic telemetry?",
					ShortAnswer: "Consistent Hashing balances write load evenly while LSM-Tree turns random member inserts into sequential disk appends.",
					KeyPoints:   []string{"Watch for compaction I/O spikes and use Bloom filters so point reads stay fast."},
				},
			},
			InterviewSoundbite: "Shard only when writes hit the single-primary wall: place a stateless Citus Shard Proxy ahead of Consistent-Hashed LSM telemetry shards keyed by `member_id`, while keeping ACID bookings on PostgreSQL 16.",
		},

		"L9": {
			MissionID:        "L9",
			Code:             "09",
			Title:            "Surviving Outages — Zero SPOFs & Watchdog",
			Subtitle:         "Cross-Wired Active-Active Twins, notify.Watchdog Liveness & Failover Discipline",
			ArchitectureFlow: "Clients --> 2x DNS --> (2x CDN -> 2x Blob) + (2x GW -> 2x LB -> 4x Go API -> 2x Valkey + 2x Sync PG-16 + 2x Repl) + Watchdog",
			TopologyDiagram: `Watchdog & Telemetry (passive fleet auto-heal + notify.Watchdog heartbeat exit)

Clients --> DNS A/B (cross-wired)
   |--(Static)--> CDN A/B <==> Object Store A/B
   +--(Dynamic)-> Auth GW A/B <==> Reverse Proxy A/B
                     | (full mesh cross-wired)
                     +--> 4x Go API Services (3 survivors cover 100% peak)
                            | (full mesh cross-wired)
                            +--> Valkey Cache A/B
                            +--> Sync PG-16 Primary A/B <==> Read Replica A/B`,
			RealWorldSnippet: model.PlaybookCodeSnippet{
				Title:    "Onora notify.Watchdog Heartbeat Exit & Session Lock Poisoning",
				Language: model.LangGo,
				Code: `// notify/watchdog.go + ticker.go pattern: self-heal wedged workers without leaking locks.
func (w *Watchdog) Run(ctx context.Context, maxStale time.Duration, exitFn func(int)) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if time.Since(w.LastHeartbeat()) > maxStale {
				slog.Error("notify ticker heartbeat stale; exiting for container restart")
				exitFn(1) // Orchestrator restarts clean container in seconds
				return
			}
		}
	}
}
// On failed pg_advisory_unlock, run under context.WithoutCancel(5s) and poison/close the raw
// connection (driver.ErrBadConn / conn.Hijack().Close()) so Postgres drops the session lock immediately.`,
			},
			SimulatorVsProd: model.PlaybookSimulatorReality{
				BoardShows:    "Twin cross-wired tiers plus Watchdog keeping availability >= 98.5% straight through 9-second Chaos crashes and zone brownouts.",
				ProdReality:   "Real HA failover requires consensus-backed Postgres leader election (Patroni/Aurora) with fencing tokens to prevent Split-Brain, exponential-backoff retries with jitter + retry budgets in Go/React, and `notify.Watchdog` liveness restarts.",
				BiggestCaveat: "Duplicating nodes without cross-wiring creates two isolated silos where a single downstream crash still drops 50% of clinic traffic!",
			},
			StraightAnswer: []model.LessonGuideBullet{
				{Lead: "Redundancy prevents outages; Watchdog shrinks recovery time", Details: []string{"You need BOTH: cross-wired twins keep requests flowing during a fault, while Watchdog heals crashed nodes quickly before a second failure strikes."}},
				{Lead: "Never trust raw TCP liveness alone for background workers", Details: []string{"A deadlocked notification or Stripe reconciliation loop still answers TCP port 8080; stamp per-pass heartbeats and exit cleanly when stale."}},
			},
			OperationalSteps: []model.LessonGuideBullet{
				{Lead: "1. Audit every tier for SPOFs and cross-wire twin paths", Details: []string{"Verify DNS, CDN, Object Store, Auth Gateway, Reverse Proxy, Go APIs (N+1), Valkey, Sync PG-16, and Read Replicas all have alternate routes."}},
				{Lead: "2. Alert on multi-window SLO error-budget burn + watchdog stalls", Details: []string{"Page on user-facing 5xx/p99 burn and ticker heartbeats, not transient CPU spikes."}},
				{Lead: "3. Run regular Game Days and practice manual node repair", Details: []string{"Test node crash, zone brownout, and rollback runbooks quarterly."}},
			},
			TradeoffTable: []model.PlaybookTradeoffRow{
				{Option: "Active-Active Cross-Wired Twins", WhenItWins: "Zero-SPOF availability (>= 99.9%) during single-node crashes and rolling upgrades.", WatchOut: "~1.8x infrastructure spend vs. single-tier stack."},
				{Option: "Watchdog Auto-Restart Alone", WhenItWins: "Non-critical background workers where 30s recovery is acceptable.", WatchOut: "Still drops active requests if the failed tier has no twin."},
			},
			CapacityMath: []string{
				"**N+1 compute math**: 330 dynamic req/s across 4 Go APIs = 82.5 req/s each; if 1 crashes, 3 survivors handle **110 req/s each (79% load)** with zero drops.",
				"**Availability jump**: Removing every SPOF shifts single-box 99.5% uptime toward 99.95%+ resilient operation (~$202/hr well under $255/hr budget).",
			},
			RulesOfThumb: []string{
				"**Cross-wire every twin tier**: parallel silos still drop 50% of traffic on one failure.",
				"**Bound retries with jitter + 10% retry budgets** so brownouts never become retry storms.",
				"**Focus on slashing MTTR**: fast automated recovery beats mythical unbreakable hardware.",
			},
			ScaleBoundaries: []model.LessonGuideBullet{
				{Lead: "Single-region HA still faces full-region disasters", Details: []string{"Advance to multi-cell/multi-region isolation and bulkhead lanes in Act III Bosses."}},
			},
			FailureModes: []model.PlaybookFailureMode{
				{Failure: "Naive client retries (3x per hop across 3 hops) turn a 10% brownout into 27x meltdown", Guardrail: "Use exponential backoff with full jitter, per-client retry budgets (<= 10%), and circuit breakers."},
				{Failure: "Old PostgreSQL primary wakes up after network partition and accepts conflicting writes (Split-Brain)", Guardrail: "Elect leaders via Raft/Patroni consensus with fencing tokens / STONITH isolation."},
			},
			InterviewQA: []model.PlaybookInterviewQA{
				{
					Question:    "Why does Onora poison or hijack-close the SQL connection if pg_advisory_unlock fails?",
					ShortAnswer: "A session-level advisory lock stays held until the session closes; returning a dirty connection to the pool would lock out all future ticker runs indefinitely.",
					KeyPoints:   []string{"Unlock runs on `context.WithoutCancel(5s)` so shutdown cancellation doesn't abort cleanup.", "Returning `driver.ErrBadConn` or calling `conn.Hijack().Close()` guarantees Postgres releases the lock immediately."},
				},
				{
					Question:    "How do you design alerts for a 24/7 clinical platform without burning out on-call engineers?",
					ShortAnswer: "Page on multi-window user-facing SLO burn (5xx rate, p99 latency, Watchdog heartbeat stalls, guardrail outages) and demote per-node CPU to diagnostic dashboards.",
					KeyPoints:   []string{"Fast-burn (2% budget in 1h) pages immediately; slow-burn creates next-day tickets."},
				},
				{
					Question:    "What happens when you double every tier but forget to cross-wire Gateway A -> LB B?",
					ShortAnswer: "If LB A crashes while Gateway A stays up, half of all traffic hits a dead end—you paid for redundancy without getting failover.",
					KeyPoints:   []string{"Always verify full cross-tier mesh or shared virtual VIPs between adjacent layers."},
				},
			},
			InterviewSoundbite: "Pair cross-wired N+1 redundancy across every tier (0 SPOFs) with `notify.Watchdog` liveness restarts, fencing-safe Postgres failover, and jittered retry budgets to hold >= 98.5% availability through live Chaos.",
		},
	}
}
