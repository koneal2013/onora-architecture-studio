package curriculum

import "github.com/koneal2013/onora-architecture-studio/backend/internal/model"

// Predictions returns 14 non-gating 3-option concept checks (L1 through B5),
// with diagnostic feedback for every right and wrong choice.
func Predictions() map[string]model.MissionPrediction {
	return map[string]model.MissionPrediction{
		// Correct index: 1 (B)
		"L1": {
			MissionID:       "L1",
			Prompt:          "You deploy a second copy of Onora's Go API, each with its own local PostgreSQL database. Dr. Elena Vasquez saves a clinical note on copy A. What goes wrong next?",
			CorrectOptionID: "l1-b",
			Options: []model.PredictionOption{
				{
					ID:       "l1-a",
					Label:    "React apps can no longer connect over HTTPS.",
					Feedback: "Both servers speak HTTPS cleanly. Think instead about where clinical records live when the next Care Portal request hits copy B.",
				},
				{
					ID:       "l1-b",
					Label:    "James Whitfield's new note is invisible whenever a request hits copy B.",
					Feedback: "Exactly right. Keep Go API containers stateless and point them at one shared PostgreSQL 16 database with Forced RLS so every replica sees one consistent clinical chart.",
				},
				{
					ID:       "l1-c",
					Label:    "PostgreSQL automatically merges both local databases in real time.",
					Feedback: "Independent local databases do not auto-sync—they immediately diverge into split clinical records. Separate stateless Go compute from one shared PostgreSQL store.",
				},
			},
		},

		// Correct index: 2 (C)
		"L2": {
			MissionID:       "L2",
			Prompt:          "Morning clinic demand hits 220 req/s. Your lone Go API container turns red while Tier-3 PostgreSQL 16 stays calm and green. What fixes the drops?",
			CorrectOptionID: "l2-c",
			Options: []model.PredictionOption{
				{
					ID:       "l2-a",
					Label:    "Add more storage to PostgreSQL 16 so queries run faster.",
					Feedback: "Your Tier-3 PG-16 already has ample headroom—spending budget on a green database cannot relieve an overloaded 140 req/s Go API container.",
				},
				{
					ID:       "l2-b",
					Label:    "Wire Clinic DNS straight to three Go API containers with no Reverse Proxy.",
					Feedback: "Clients cache DNS IPs for the full TTL, so dead containers keep receiving traffic and bursts skew unevenly. Put Caddy / a Reverse Proxy in front for health-checked routing.",
				},
				{
					ID:       "l2-c",
					Label:    "Replace DNS -> Go API with DNS -> Reverse Proxy -> 3 Go API Services.",
					Feedback: "Spot on. Splitting 220 req/s across 3 stateless Go replicas drops each to ~73 req/s (~52% load) and routes around crashes. Delete the direct DNS -> Go API wire first.",
				},
			},
		},

		// Correct index: 0 (A)
		"L3": {
			MissionID:       "L3",
			Prompt:          "320 Care Portal reads/s and 40 writes/s saturate PG-16 while 4 Go APIs sit cool (and gql/server.go serializes each request's *sql.Tx). What changes when you add Valkey Cache?",
			CorrectOptionID: "l3-a",
			Options: []model.PredictionOption{
				{
					ID:       "l3-a",
					Label:    "Repeat Vitality and roster reads return from RAM in ~4ms; only misses and 40 writes/s touch PG-16.",
					Feedback: "Exactly. Serving repeat reads from tenant-scoped Valkey cuts Postgres load sharply and bypasses serialized RLS sub-resolver trips. Wire Go APIs -> Cache -> PG-16 and keep Go APIs -> PG-16 for writes.",
				},
				{
					ID:       "l3-b",
					Label:    "Adding a 5th Go API Service relieves PG-16 just as effectively.",
					Feedback: "Your 4 Go APIs already have 560 req/s capacity—adding a 5th sends the exact same 360 req/s into the saturated 130 req/s database. Place Valkey Cache ahead of PG-16 instead.",
				},
				{
					ID:       "l3-c",
					Label:    "Check-in writes stop going to PG-16 because Valkey stores them durably.",
					Feedback: "RAM is volatile—clinical check-ins and notes must still commit durably to PostgreSQL 16 (and invalidate stale cache keys). Keep Go API -> PG-16 wired for writes.",
				},
			},
		},

		// Correct index: 1 (B)
		"L4": {
			MissionID:       "L4",
			Prompt:          "260 req/s of Care Portal Vite bundles and lab PDFs plus 210 dynamic API req/s overwhelm 2 Go APIs (280 req/s cap). How do you stay under $115/hr without scaling Go APIs?",
			CorrectOptionID: "l4-b",
			Options: []model.PredictionOption{
				{
					ID:       "l4-a",
					Label:    "Store the React JS bundles and multi-MB lab PDFs inside Valkey RAM.",
					Feedback: "Static requests still hit your 2 Go APIs before reaching Valkey, and RAM is costly for large PDFs. Divert static assets at the edge before your API lane.",
				},
				{
					ID:       "l4-b",
					Label:    "Branch static traffic via Clinic DNS -> Edge CDN -> Object Store.",
					Feedback: "Correct. Offloading 260 static req/s to Edge CDN leaves 210 dynamic req/s for your 2 Go APIs (280 req/s cap), bringing CDN offload above 65% around $75/hr.",
				},
				{
					ID:       "l4-c",
					Label:    "Place a second Caddy Reverse Proxy in front of the same 2 Go APIs.",
					Feedback: "A second Reverse Proxy still funnels all 470 req/s into 280 req/s of Go compute. Split static bundles and PDFs onto Edge CDN + Object Store.",
				},
			},
		},

		// Correct index: 2 (C)
		"L5": {
			MissionID:       "L5",
			Prompt:          "You wire 2 async Postgres Read Replicas for cache misses. Dr. Elena Vasquez signs an encounter on Primary PG-16 and refreshes 30ms later—what can happen?",
			CorrectOptionID: "l5-c",
			Options: []model.PredictionOption{
				{
					ID:       "l5-a",
					Label:    "The encounter signature fails because Read Replicas hold write locks on Primary.",
					Feedback: "Async WAL followers never block Primary commits—writes only fail if misrouted straight to a read-only replica. Think about what a lagging copy returns 30ms later.",
				},
				{
					ID:       "l5-b",
					Label:    "Valkey Cache rolls back the encounter row inside PostgreSQL 16.",
					Feedback: "Caches never mutate primary SQL rows. The real trade-off here is WAL replay lag between Primary and Follower nodes.",
				},
				{
					ID:       "l5-c",
					Label:    "A lagging Read Replica briefly shows the encounter as Draft until WAL replay catches up.",
					Feedback: "Spot on. Async replicas scale longitudinal reads cleanly, but replication lag can briefly serve stale reads—solved in production with read-your-writes primary pinning or WAL LSN tracking.",
				},
			},
		},

		// Correct index: 0 (A)
		"L6": {
			MissionID:       "L6",
			Prompt:          "At 7:00 AM, 45 bulk Whoop/Oura and lab batches/s arrive beside 140 chart reads/s. Why do Care Portal charts freeze when batches run synchronously on Go APIs?",
			CorrectOptionID: "l6-a",
			Options: []model.PredictionOption{
				{
					ID:       "l6-a",
					Label:    "Heavy batch parsing and inline vitality.Recompute pin Go API capacity and DB connections.",
					Feedback: "Right. Synchronous ingestion starves quick chart reads. Build Reverse Proxy -> Ingestion Splitter -> Durable Job Queue -> Vitality & Lab Worker -> Object Store so batches run asynchronously.",
				},
				{
					ID:       "l6-b",
					Label:    "Valkey Cache refuses all read requests whenever a wearable webhook is open.",
					Feedback: "Valkey sits downstream—oversized wearable batches jam your Go API Services first. Offload heavy batches to an async Splitter -> Queue -> Vitality Worker lane.",
				},
				{
					ID:       "l6-c",
					Label:    "Adding a Read Replica lets Go APIs parse 500-row lab payloads faster.",
					Feedback: "Read Replicas only serve SQL reads; they do not chunk multipart uploads or run background Vitality scoring. Give batches a dedicated async pipeline.",
				},
			},
		},

		// Correct index: 2 (C)
		"L7": {
			MissionID:       "L7",
			Prompt:          "You add Clinic DNS -> Auth Gateway & PHI Shield -> Reverse Proxy, but leave the old Clinic DNS -> Reverse Proxy wire connected. What happens during the 160/s abuse wave?",
			CorrectOptionID: "l7-c",
			Options: []model.PredictionOption{
				{
					ID:       "l7-a",
					Label:    "The Auth Gateway automatically inspects packets on the sibling DNS -> LB wire too.",
					Feedback: "A WAF/Gateway can only filter traffic that flows through it. Any direct bypass lets credential stuffers and AST bombs strike your Reverse Proxy—delete the old wire.",
				},
				{
					ID:       "l7-b",
					Label:    "Real clinicians get rate-limited while bots bounce off the Reverse Proxy.",
					Feedback: "Traffic splits across both wired paths, letting probes leak straight past your shield. Delete DNS -> LB so 100% of dynamic requests pass through the Auth Gateway.",
				},
				{
					ID:       "l7-c",
					Label:    "Abuse probes bypass the Auth Gateway through the direct wire and overload Go APIs.",
					Feedback: "Exactly. Edge security fails if any bypass route remains open. Delete DNS -> LB, wire DNS -> Auth Gateway -> LB, and verify blocked abuse exceeds 85%.",
				},
			},
		},

		// Correct index: 1 (B)
		"L8": {
			MissionID:       "L8",
			Prompt:          "Multi-clinic biomarker writes jump to 260/s and Primary PG-16 melts while its Read Replica stays green. Why won't adding a second Read Replica fix it?",
			CorrectOptionID: "l8-b",
			Options: []model.PredictionOption{
				{
					ID:       "l8-a",
					Label:    "Read Replicas have lower capacity than a Primary PG-16 node.",
					Feedback: "Read Replicas actually carry 260 req/s of reads (double Primary's 130)—which is why yours sits cool. Think about which tier accepts the 260 writes/s.",
				},
				{
					ID:       "l8-b",
					Label:    "All 260 writes/s still hit one single Primary; Read Replicas only handle reads.",
					Feedback: "Spot on. Caches and replicas scale reads, never writes. Replace PG-16 + Replica with a Shard Proxy / Citus routing into 2 Partitioned Telemetry DBs so writes spread horizontally.",
				},
				{
					ID:       "l8-c",
					Label:    "Valkey Cache forwards write traffic straight into the Read Replica.",
					Feedback: "Write packets travel from Go APIs straight to the primary write store, never through a read cache. Introduce Shard Proxy -> Partitioned Telemetry DBs while keeping Cache wired for reads.",
				},
			},
		},

		// Correct index: 0 (A)
		"L9": {
			MissionID:       "L9",
			Prompt:          "You place Watchdog & Telemetry for auto-healing, but leave only one Reverse Proxy. Chaos crashes that lone proxy—what happens to clinic users?",
			CorrectOptionID: "l9-a",
			Options: []model.PredictionOption{
				{
					ID:       "l9-a",
					Label:    "Live traffic drops until Watchdog finishes healing that lone Reverse Proxy.",
					Feedback: "Correct. Watchdog slashes MTTR, yet staying online during a crash requires cross-wired twins on every solo tier. Deploy Watchdog AND eliminate all SPOFs.",
				},
				{
					ID:       "l9-b",
					Label:    "Watchdog proxies live Care Portal HTTP traffic through itself while repairing.",
					Feedback: "Watchdog monitors liveness and accelerates recovery—it does not carry user packets. Mirror and cross-wire every solo tier so traffic fails over cleanly.",
				},
				{
					ID:       "l9-c",
					Label:    "Your 4 Go API Services pull requests straight from Auth Gateway without a proxy.",
					Feedback: "Packets only traverse wired edges, so a dead solo proxy severs downstream compute. Cross-wire twin edge, proxy, cache, and SQL tiers alongside Watchdog.",
				},
			},
		},

		// Correct index: 1 (B)
		"boss-wearables": {
			MissionID:       "boss-wearables",
			Prompt:          "80/s bulk wearable/lab batches arrive alongside 420/s PDF/SPA downloads and 320/s chart API calls. Which lane split keeps Vitality dashboards fast under $260/hr?",
			CorrectOptionID: "b1-b",
			Options: []model.PredictionOption{
				{
					ID:       "b1-a",
					Label:    "Route lab PDFs, raw wearable batches, and chart queries through one larger Go API fleet.",
					Feedback: "Pushing 420/s static files and 80/s heavy batches through Go APIs jams threads and exceeds the $260/hr budget. Separate static, batch, and metadata lanes.",
				},
				{
					ID:       "b1-b",
					Label:    "Serve PDFs via Edge CDN, ingest batches via Splitter -> Queue -> 2x Vitality Workers, and use Go API + Cache + Shards for metadata.",
					Feedback: "Exactly right. Isolating static downloads, async Vitality recompute, and cached sharded metadata keeps p99 <= 220ms and availability >= 96% comfortably within $260/hr.",
				},
				{
					ID:       "b1-c",
					Label:    "Save raw 4MB lab PDFs inside your Partitioned Telemetry DB next to analyte rows.",
					Feedback: "Databases excel at compact indexed biomarker rows, not multi-MB binary PDFs. Store PDFs in encrypted Object Storage behind Edge CDN, and keep metadata in Sharded DB.",
				},
			},
		},

		// Correct index: 2 (C)
		"boss-moments": {
			MissionID:       "boss-moments",
			Prompt:          "At 6:00 AM, Onora delivers daily moments across 10,000 members while coaches open the Care Portal HITL queue. Why does synchronous generation on API servers fail?",
			CorrectOptionID: "b2-c",
			Options: []model.PredictionOption{
				{
					ID:       "b2-a",
					Label:    "Edge CDNs refuse to serve React Care Portal bundles at 6:00 AM.",
					Feedback: "Edge CDNs love serving static React bundles at peak hours. The bottleneck is running multi-second Opus generation + Voice/Clinical judges inline on synchronous request threads.",
				},
				{
					ID:       "b2-b",
					Label:    "Auth Gateways classify every 6 AM coaching moment as an abuse probe.",
					Feedback: "Gateways filter real abuse probes (80/s), not legitimate member traffic. Think about queuing slow LLM generation/evals and caching hot morning reads.",
				},
				{
					ID:       "b2-c",
					Label:    "LLM generation + eval latency and hot-key fan-out exhaust APIs and shards—queue HITL workers and shield reads with dual Valkey caches.",
					Feedback: "Spot on. Hybrid fan-out pushes slow Opus + Voice/Clinical eval work through Queue -> HITL Workers while dual Valkey caches (Cache-Aside + Read-Through) serve 6 AM bursts under 180ms.",
				},
			},
		},

		// Correct index: 0 (A)
		"boss-ask-onora": {
			MissionID:       "boss-ask-onora",
			Prompt:          "460/s live Ask Onora SSE streams and 20/s meal vision photo uploads arrive together. What breaks if phones push 10MB meal images down the SSE chat tier?",
			CorrectOptionID: "b3-a",
			Options: []model.PredictionOption{
				{
					ID:       "b3-a",
					Label:    "Heavy meal images clog low-latency SSE pipes—upload photos out-of-band via Splitter -> Object Store + CDN.",
					Feedback: "Right. Keep Ask Onora SSE lean for sentence-gated text streaming across 2+ SSE nodes (> 450/s single-node cap), and upload meal photos out-of-band to Object Storage + CDN.",
				},
				{
					ID:       "b3-b",
					Label:    "Ask Onora SSE stops streaming text whenever a Durable Job Queue is wired behind it.",
					Feedback: "A Durable Job Queue actually helps SSE nodes persist chat turns and guardrail audits asynchronously without blocking token flushes.",
				},
				{
					ID:       "b3-c",
					Label:    "Running one Ask Onora SSE node avoids cross-node coordination and stays faster.",
					Feedback: "One SSE node caps at 450 req/s—below 460/s live streams—and creates a single point of failure. Deploy 2+ SSE nodes with Write-Through Cache for usage leases.",
				},
			},
		},

		// Correct index: 1 (B)
		"boss-concierge": {
			MissionID:       "boss-concierge",
			Prompt:          "James Whitfield's checkout for a $250 Comprehensive Labs session times out right after Postgres commits his credit debit, and mobile retries. What prevents double-debiting?",
			CorrectOptionID: "b4-b",
			Options: []model.PredictionOption{
				{
					ID:       "b4-a",
					Label:    "Route bookings to an async Read Replica so checkout answers before timing out.",
					Feedback: "Read Replicas cannot commit writes, and faster queries never eliminate mobile network drops. Deduplicate retries with an idempotency key and protect commits with Sync PG-16.",
				},
				{
					ID:       "b4-b",
					Label:    "Require a unique idempotency key persisted in the same ACID Sync PG-16 transaction so retries replay result #1.",
					Feedback: "Correct. Idempotency keys paired with CommitResponseWriter, dual advisory locks, and Sync PG-16 (>= 99.5% durability) prevent both double-debits and lost bookings across crashes.",
				},
				{
					ID:       "b4-c",
					Label:    "Switch PG-16 to async replication so commits return before standby flush.",
					Feedback: "Async replication can lose the last committed bookings on primary crash and does not deduplicate retries. Use Sync PG-16 + Durable Outbox Queue + Watchdog.",
				},
			},
		},

		// Correct index: 0 (A)
		"boss-national": {
			MissionID:       "boss-national",
			Prompt:          "All 8 clinic workloads surge at 1,530 req/s under live Chaos. Why isolate Sync PostgreSQL 16 (Bookings & Stripe) from Partitioned Telemetry DB (Wearables & Chat)?",
			CorrectOptionID: "b5-a",
			Options: []model.PredictionOption{
				{
					ID:       "b5-a",
					Label:    "Bulkhead isolation ensures 6 AM wearable or AI spikes can never starve or corrupt strict ACID billing and concierge rooms.",
					Feedback: "Exactly. Polyglot persistence + bulkhead lanes let Edge CDN serve 520/s static, Sharded LSM + Cache absorb telemetry and moments, and Sync PG-16 guard 60/s ACID billing at >= 98% durability.",
				},
				{
					ID:       "b5-b",
					Label:    "Partitioned Telemetry DBs cannot store wearable or chat reads during Chaos events.",
					Feedback: "Sharded LSM DB + Valkey excel at high-write wearable telemetry and chat history. Billing is separated because bookings and Stripe ledgers require strict ACID sync durability.",
				},
				{
					ID:       "b5-c",
					Label:    "So all 520/s lab PDF downloads can validate subscriptions inside Billing PG-16.",
					Feedback: "Routing static PDF downloads through Billing SQL would melt checkout immediately. Keep static files on Edge CDN -> Object Store and isolate Sync PG-16 strictly for ACID writes.",
				},
			},
		},
	}
}
