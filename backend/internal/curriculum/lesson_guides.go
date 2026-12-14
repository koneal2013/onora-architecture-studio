package curriculum

import "github.com/koneal2013/onora-architecture-studio/backend/internal/model"

// LessonGuides returns complete Learning Rail pedagogical guides for all 15 Onora missions.
func LessonGuides() map[string]model.LessonGuideContent {
	return map[string]model.LessonGuideContent{
		"L1": {
			MissionID:     "L1",
			GuideHeadline: "How does a member chart load end-to-end?",
			GuideIntro:    "When James Whitfield opens his morning Vitality score on mobile—or Dr. Elena Vasquez saves an encounter in the Care Portal—two distinct tiers cooperate: a stateless **Go API Service** and **PostgreSQL 16 (RLS)**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Keep Go compute stateless so replicas stay interchangeable",
					Details: []string{
						"services/api verifies Clerk JWTs and executes GraphQL/REST logic without saving clinical state in container RAM.",
						"That lets you restart, patch, or scale out Go containers later without ever splitting patient charts.",
					},
				},
				{
					Lead: "Let PostgreSQL 16 guard durable ACID records and Forced RLS",
					Details: []string{
						"Opening a chart is a **read** (55/s); saving a check-in or note is a **write** (20/s).",
						"Every query runs as onora_app (NOBYPASSRLS) inside a transaction-local RLS context so unscoped queries fail closed.",
					},
				},
				{
					Lead: "Clinic DNS resolves IPs out-of-band (optional in Lesson 1)",
					Details: []string{
						"Real clients ask DNS once per TTL for api.onora.clinic, receive an IP, and open direct TLS sockets to your API.",
						"You may place Clinic DNS ahead of Go API or wire Members & Care Portal directly to Go API—both pass Lesson 1.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Go API Service", PlainMeaning: "Stateless Go 1.26 service running gqlgen GraphQL, Ent ORM, and REST endpoints."},
				{Term: "PostgreSQL 16 (RLS)", PlainMeaning: "Primary ACID store enforcing Forced Row-Level Security and WAL crash safety."},
				{Term: "Tail Latency (p99)", PlainMeaning: "Response time covering 99 of 100 clinical requests; averages hide slow stalls."},
				{Term: "dbPoolSize", PlainMeaning: "Maximum concurrent SQL sockets held by a Go replica (avoid 1 to prevent deadlocks)."},
			},
			ChallengeSummary: "Handle **75 req/s** (55 chart reads + 20 check-in writes) with **>= 98% uptime**, **<= 160ms p99**, and **<= $60/hr** by wiring **Members & Care Portal -> Go API Service -> PostgreSQL 16**.",
			LabProcedure: []string{
				"Drag one **Go API Service** and one **PostgreSQL 16 (RLS)** from the dock onto open tiles to the right of the locked source.",
				"Select **Wire (W)** and connect **Members & Care Portal -> Go API Service -> PostgreSQL 16** left-to-right.",
				"Press **Play** and watch Traffic reach **75/75**, Uptime hold **>= 98%**, and p99 stay **<= 160ms** within **$60/hr**.",
				"Click **Go API Service** and **PostgreSQL 16** to inspect live load, latency, and the **dbPoolSize** slider.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Go API Service · dbPoolSize (1-100, default 25)",
					Consideration: "Try sliding **dbPoolSize** down to **1** to trigger Onora's real session-lock deadlock penalty (+60ms, 0.35x cap), then restore **25** (tuned sweet spot).",
				},
				{
					Setting:       "PostgreSQL 16 · B-Tree vs. LSM-Tree",
					Consideration: "Compare default **B-Tree** (fast sorted chart lookups) against **LSM-Tree** (+35% write cap, +15% read latency) on this 73%-read clinic workload.",
				},
				{
					Setting:       "Go API Service · Containers vs. Serverless",
					Consideration: "Weigh steady **Always-On Go Containers** against **Serverless** (-10% cost, +5ms cold-start tail latency).",
				},
			},
			SolutionHeadline: "Clean separation makes every future scaling step possible",
			SolutionIntro:    "With **Go API Service** stateless and **PostgreSQL 16** owning durability, 75 req/s flows smoothly under $30/hr.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Why separate compute and database from day one",
					Details: []string{
						"One container restart never loses committed check-ins stored in Postgres WAL.",
						"A Go memory spike cannot evict PostgreSQL's shared buffer cache.",
					},
				},
				{
					Lead: "Honest day-1 trade-offs",
					Details: []string{
						"Both nodes are still Single Points of Failure—good enough for launch, ready to evolve as demand grows.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Stateless Server", PlainMeaning: "Handles any member request without relying on local RAM state from prior visits."},
				{Term: "Forced RLS", PlainMeaning: "Database-enforced tenant policies that fail closed with zero rows when unscoped."},
				{Term: "WAL Durability", PlainMeaning: "Sequential write-ahead log ensuring committed notes survive sudden power loss."},
			},
			WhatsNextTeaser: "Lesson 2 triples clinic load to 220 req/s, saturating your single Go API container so you can scale out behind Caddy / a Load Balancer.",
		},

		"L2": {
			MissionID:     "L2",
			GuideHeadline: "Why scale out Go APIs behind a Reverse Proxy?",
			GuideIntro:    "Morning traffic jumped to **220 req/s** (170 reads, 50 writes). One Go API container caps at **140 req/s**, turning red while your upgraded Tier-3 PostgreSQL 16 sits cool and green.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Fix the red tier, not the green database",
					Details: []string{
						"Tier-3 PostgreSQL 16 already handles 338 req/s—leave storage alone and target the saturated compute tier.",
					},
				},
				{
					Lead: "Place Caddy / Reverse Proxy ahead of stateless Go replicas",
					Details: []string{
						"The Reverse Proxy terminates TLS, runs /health probes, and spreads traffic across 2-3 sibling Go containers.",
						"Because Onora validates Clerk JWTs via cached JWKS keys, any Go replica can serve any clinician or member.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Reverse Proxy & LB", PlainMeaning: "Distributes HTTP/TCP traffic across healthy Go containers and routes around crashes."},
				{Term: "Scale-Out", PlainMeaning: "Adding sibling servers for both higher capacity and resilience beyond one box."},
				{Term: "Clerk JWKS", PlainMeaning: "Signed JWT verification keys cached by every Go replica for stateless auth."},
			},
			ChallengeSummary: "Eliminate compute drops at **220 req/s** by inserting a **Reverse Proxy & LB** fanning out to **>= 2 Go API Services** within **$135/hr** and **<= 165ms p99**.",
			LabProcedure: []string{
				"Watch **Go API Service A** saturate while **PostgreSQL 16 (Tier 3)** stays green.",
				"Use **Delete (X)** to remove the direct **Clinic DNS -> Go API Service A** wire.",
				"Place a **Reverse Proxy & LB** at **(11, 8)** and add **2 more Go API Services** above and below Service A.",
				"Wire **Clinic DNS -> Reverse Proxy -> all 3 Go APIs -> PostgreSQL 16** and verify each Go node settles near ~52% load.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Reverse Proxy · L7 Application vs. L4 Network",
					Consideration: "Compare **L7 HTTP** (Caddy path routing /api/* vs. /ai/*) against **L4 TCP** (+55% cap, -3ms latency, -10% cost, no URL routing).",
				},
				{
					Setting:       "Go API · dbPoolSize Across 3 Replicas",
					Consideration: "Keep per-replica **dbPoolSize** near 25 (3 x 25 = 75 total sockets) so replicas never overwhelm Postgres max_connections.",
				},
			},
			SolutionHeadline: "Three calm Go replicas split 220 req/s cleanly",
			SolutionIntro:    "With Caddy spreading 220 req/s across 3 stateless Go containers (~73 req/s each), availability crosses 99% and headroom survives spikes.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Why scale-out beats vertical-only upgrades",
					Details: []string{
						"One bigger server still drops 100% of Care Portal sessions during a deploy or kernel reboot.",
						"Three stateless replicas let rolling deploys drain cleanly with zero 502 errors.",
					},
				},
				{
					Lead: "Remaining bottleneck to watch",
					Details: []string{
						"The lone Reverse Proxy is now a SPOF (fixed in Lesson 9), and scaling compute pushes heavier read load onto SQL (Lesson 3).",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "L7 Proxy", PlainMeaning: "Inspects URL paths and headers to split /api/*, /ai/*, and static SPA routes."},
				{Term: "Graceful Drain", PlainMeaning: "Failing /ready before SIGTERM shutdown so in-flight requests finish with zero 502s."},
			},
			WhatsNextTeaser: "In Lesson 3, 4 Go APIs blast 320 reads/s into a Tier-1 Postgres—time to add Valkey Cache-Aside.",
		},

		"L3": {
			MissionID:     "L3",
			GuideHeadline: "Relieving Serialized GraphQL RLS Reads with Valkey",
			GuideIntro:    "Clinicians clicking across **apps/staff-web** reload charts repeatedly, sending **320 reads/s** + **40 writes/s** into PostgreSQL 16 (130 req/s cap). Because **gql/server.go** serializes resolvers under a per-tx mutex, repeat reads crush disk IOPS.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Serve repeat Vitality & roster reads from 4ms Valkey RAM",
					Details: []string{
						"With Cache-Aside, Go checks Valkey first; hits return in ~4ms without touching Postgres or acquiring an RLS tx.",
						"Only cache misses and the 40 durable writes/s reach PostgreSQL 16.",
					},
				},
				{
					Lead: "Keep writes durable on SQL and scope cache keys by role",
					Details: []string{
						"Always keep **Go API -> PostgreSQL 16** wired for writes, and invalidate keys right after tx.Commit().",
						"Include memberId and clinician roleTier in cache keys so front_desk never reads clinical fields.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Cache-Aside", PlainMeaning: "Check Valkey first, load SQL on miss under singleflight, and delete key after writes."},
				{Term: "Per-Tx Mutex", PlainMeaning: "gql/server.go lock preventing concurrent queries on one RLS *sql.Tx."},
				{Term: "singleflight", PlainMeaning: "Go pattern coalescing concurrent cache misses into one SQL query."},
			},
			ChallengeSummary: "Drop p99 to **<= 125ms** and achieve **>= 55% cache hit rate** across **360 req/s** within **$120/hr** by inserting **Valkey Cache** ahead of PostgreSQL 16.",
			LabProcedure: []string{
				"Observe all 4 **Go API Services** running cool while **PostgreSQL 16** melts at 100%+ load.",
				"Place a **Valkey / Redis Cache** at **(19, 8)** in the gap between Go APIs and PG-16.",
				"Wire all 4 **Go API Services -> Valkey Cache**, and wire **Valkey Cache -> PostgreSQL 16** (keep **Go API -> PG-16** edges for writes!).",
				"Upgrade **Valkey Cache** to **Tier 2** for ~81% hit rate and watch p99 drop below 100ms.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Valkey Cache · Cache-Aside vs. Write-Through vs. Read-Through",
					Consideration: "Compare **Cache-Aside** (lowest hop delay), **Write-Through** (+1% hits, +3ms delay, fresher post-write), and **Read-Through** (+1.5% hits with coalescing).",
				},
				{
					Setting:       "PostgreSQL 16 · dbPoolSize (10-500)",
					Consideration: "Verify **dbPoolSize** sits in the healthy **80-160** band so cold cache misses never stall waiting for DB slots.",
				},
			},
			SolutionHeadline: "Valkey absorbs ~80% of Care Portal read traffic in 4ms",
			SolutionIntro:    "With Tier-2 Valkey Cache shielding PostgreSQL 16, database load drops below 80% and p99 finishes well under 125ms.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Pair server Valkey with React client caching",
					Details: []string{
						"Adding TanStack Query / SWR stale-while-revalidate and useClinicalRead sequence guards eliminates redundant network fetches in apps/staff-web too.",
					},
				},
				{
					Lead: "Defend against stampedes",
					Details: []string{
						"Wrap miss loaders in Go singleflight and add +/-15% TTL jitter so hot roster entries never expire simultaneously.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Cache Stampede", PlainMeaning: "Concurrent misses flooding Postgres when a hot key expires at once."},
				{Term: "useClinicalRead", PlainMeaning: "React sequence-ref guard discarding out-of-order patient chart responses."},
			},
			WhatsNextTeaser: "Lesson 4 brings 260 req/s of React SPA bundles and lab PDFs—time to offload static files at the Edge CDN.",
		},

		"L4": {
			MissionID:     "L4",
			GuideHeadline: "Keeping Static Bundles & Lab PDFs Off Go APIs",
			GuideIntro:    "Your clinic now delivers **260 req/s** of React 19 Vite assets and signed lab PDFs alongside **210 req/s** of dynamic GraphQL traffic—flooding 2 Go APIs (280 req/s cap).",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Split static traffic early at Clinic DNS",
					Details: []string{
						"Wire **Clinic DNS -> Edge CDN -> Object Store** so static bytes serve in ~12ms from edge PoPs.",
						"That frees your 2 Go APIs to run calmly on the 210 dynamic req/s with zero extra compute spend.",
					},
				},
				{
					Lead: "Respect HIPAA cache headers for clinical PDFs",
					Details: []string{
						"Vite-hashed JS/CSS bundles get 1-year public immutable caching; private clinical PDFs require short-lived signed URLs after Forced RLS verification.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Edge CDN", PlainMeaning: "Global edge caches absorbing 86-92% of static bundle and file downloads."},
				{Term: "Object Store", PlainMeaning: "Encrypted blob vault backing CDN cache misses for PDFs and static assets."},
				{Term: "Immutable Asset", PlainMeaning: "Content-hashed JS/CSS filename safe to cache for a full year without purges."},
			},
			ChallengeSummary: "Offload **>= 65% of static traffic** via **Edge CDN -> Object Store** to hold **>= 98% uptime** and **<= 125ms p99** within **$115/hr**.",
			LabProcedure: []string{
				"Observe square static packets crowding your **Reverse Proxy** and **2 Go API Services**.",
				"Place an **Edge CDN** at **(11, 4)** and an **Object Store** at **(21, 4)** along the open top lane.",
				"Wire **Clinic DNS -> Edge CDN -> Object Store**.",
				"Confirm CDN offload climbs past **85%**, Go API load drops green, and total cost stays near **$75/hr**.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Edge CDN · Tier 1 (86% hit) vs. Tier 2 (89% hit)",
					Consideration: "Watch how Tier 1 already clears the 65% offload bar comfortably while keeping hourly cost lean.",
				},
			},
			SolutionHeadline: "Edge CDN clears 260 static req/s for just $13/hr",
			SolutionIntro:    "Adding Edge CDN ($6) + Object Store ($7) costs less than adding a single extra Go API + Cache upgrade and slashes global load latency.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Zero-purge React deploys",
					Details: []string{
						"Because Vite fingerprints every bundle chunk, deploying a new Care Portal updates only index.html with zero CDN cache-invalidation race.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Origin Shield", PlainMeaning: "Regional mid-tier CDN cache collapsing global misses into one S3 fetch."},
				{Term: "Commit-Before-Bytes", PlainMeaning: "Onora rule committing report_exports audit row before streaming CSV/PDF bytes."},
			},
			WhatsNextTeaser: "Lesson 5 pushes dynamic chart reads to 420 req/s—even behind Valkey, uncached reads overwhelm Primary PG-16.",
		},

		"L5": {
			MissionID:     "L5",
			GuideHeadline: "Scaling Longitudinal Vitality Reads with Read Replicas",
			GuideIntro:    "With **420 chart reads/s** and **65 writes/s**, uncached longitudinal lab/biomarker scans (~105/s) plus 65 writes/s exceed your single PostgreSQL 16 primary (130 req/s).",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Send writes to Primary PG-16; offload read misses to Read Replicas",
					Details: []string{
						"Each Postgres Read Replica streams WAL from Primary and answers **260 reads/s** at **18ms**.",
						"Never route writes or Stripe credits to a Read Replica—replicas are strictly read-only.",
					},
				},
				{
					Lead: "Design explicitly for asynchronous replication lag",
					Details: []string{
						"Right after Dr. Elena Vasquez signs a note or James Whitfield checks in, pin their session to Primary briefly (Read-Your-Writes).",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Read Replica", PlainMeaning: "WAL-replicated PostgreSQL follower serving heavy read queries."},
				{Term: "Replication Lag", PlainMeaning: "Brief delay (tens of ms) before primary commits appear on async followers."},
				{Term: "Read-Your-Writes", PlainMeaning: "Routing a user's immediate post-mutation reads to Primary so saves never look missing."},
			},
			ChallengeSummary: "Wire **>= 2 Postgres Read Replicas** from Valkey Cache and Primary PG-16 to sustain **565 req/s** at **>= 98% uptime**, **<= 135ms p99**, and **<= $170/hr**.",
			LabProcedure: []string{
				"Check **PostgreSQL 16 Primary** turning red while your 4 Go APIs and Valkey Cache run smoothly.",
				"Place two **Postgres Read Replicas** on the right at **(31, 6)** and **(31, 13)**.",
				"Wire **Valkey Cache -> both Read Replicas** (for uncached reads) AND **PostgreSQL 16 Primary -> both Read Replicas** (for WAL streaming).",
				"Verify Primary load drops cleanly to handle the 65 writes/s while p99 falls under **135ms**.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "PostgreSQL 16 · Async vs. Sync Replication",
					Consideration: "Toggle **Async** vs. **Sync** on Primary PG-16 to compare +12ms write commit latency against durability score.",
				},
				{
					Setting:       "Read Replica · dbPoolSize (10-500)",
					Consideration: "Keep replica **dbPoolSize** between **80-160** so heavy Care Portal chart scans stay fast.",
				},
			},
			SolutionHeadline: "Primary guards writes; twin followers carry longitudinal reads",
			SolutionIntro:    "Two Read Replicas lift read capacity by +520 req/s for $26/hr while keeping Primary PG-16 focused on clean ACID writes.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Consistency invariants to mention in interviews",
					Details: []string{
						"Pair async Read Replicas with Read-Your-Writes primary pinning and sticky Monotonic Reads so Vitality scores never flicker backward.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Monotonic Reads", PlainMeaning: "Preventing refreshes from jumping backward across replicas with different lag."},
				{Term: "WAL Streaming", PlainMeaning: "Continuous replay of primary write-ahead log records onto followers."},
			},
			WhatsNextTeaser: "Act II begins in Lesson 6: 7:00 AM wearable webhooks and bulk lab uploads slam your clinic synchronously.",
		},

		"L6": {
			MissionID:     "L6",
			GuideHeadline: "Decoupling 7 AM Wearable & Lab Batches",
			GuideIntro:    "At 7:00 AM, **45 bulk wearable/lab sync batches/s** hit your clinic beside 140 chart reads/s and 90 static requests/s. Running **vitality.Recompute** inline on Go APIs clogs handlers and connections.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Split heavy batches into bounded chunks and queue them",
					Details: []string{
						"Divert bulk batch payloads from Reverse Proxy into **Ingestion Splitter -> Durable Job Queue -> Vitality & Lab Worker -> Object Store**.",
						"Return HTTP 202 Accepted fast while bounded Go workers normalize analytes and recompute 4-pillar Vitality asynchronously.",
					},
				},
				{
					Lead: "Keep worker retries idempotent",
					Details: []string{
						"At-least-once queues may redeliver a batch after a worker crash—upsert biomarkers using deterministic unique keys.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Ingestion Splitter", PlainMeaning: "Chunks heavy wearable/lab payloads into resumable parallel slices."},
				{Term: "Durable Job Queue", PlainMeaning: "Buffers 7 AM spikes so background Go workers drain at steady DB pace."},
				{Term: "Vitality & Lab Worker", PlainMeaning: "Async Go worker pool running labrange normalization and 4-pillar Vitality math."},
			},
			ChallengeSummary: "Wire **Splitter -> Queue -> Vitality Worker** to chunk **>= 80%** of batch traffic, holding **>= 97.5% uptime**, **<= 190ms p99**, and **<= $175/hr**.",
			LabProcedure: []string{
				"Watch heavy batch packets stall your 2 **Go API Services** even though read QPS is modest.",
				"Along the lower lane (y = 14), place **Ingestion Splitter (14, 14)**, **Durable Job Queue (19, 14)**, **Vitality & Lab Worker (24, 14)**, and **Object Store (29, 14)**.",
				"Wire **Reverse Proxy -> Ingestion Splitter -> Durable Job Queue -> Vitality & Lab Worker -> Object Store** (plus **Worker -> Edge CDN**).",
				"Verify **>= 80%** chunked batches and calm green Go APIs.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Ingestion Splitter · chunkFactor (2-6) & Splitting Mode",
					Consideration: "Experiment with **chunkFactor** (default 4) and switch **Resumable Multipart** vs. **Window-Aligned** (+25% worker throughput, -15% delay).",
				},
				{
					Setting:       "Durable Job Queue · Work Queue vs. Event Log",
					Consideration: "Compare **Work Queue** (base latency, DLQ isolation) against **Event Log** (+30% cap, +40% burst buffer, +2ms hop).",
				},
			},
			SolutionHeadline: "Async chunking keeps Care Portal charts calm through 7 AM waves",
			SolutionIntro:    "With heavy batches isolated onto an async pipeline, live chart reads stay fast and 7 AM spikes drain smoothly without dropping webhooks.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Production Go pattern",
					Details: []string{
						"Debounce multiple wearable updates for the same member_id within 30s into one idempotent vitality.Recompute job.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Load Leveling", PlainMeaning: "Smoothing sudden burst arrival rates into steady worker execution."},
				{Term: "Dead-Letter Queue", PlainMeaning: "Quarantine queue for malformed batches so poison payloads never stall workers."},
			},
			WhatsNextTeaser: "Lesson 7 hits your exposed front door with 160 req/s of credential stuffing and GraphQL AST query bombs.",
		},

		"L7": {
			MissionID:     "L7",
			GuideHeadline: "Blocking Credential Stuffing & GraphQL AST DoS",
			GuideIntro:    "**160 req/s** of red abuse probes (credential stuffing, deeply nested GraphQL AST bombs, and PHI enumeration) are flooding your exposed Reverse Proxy alongside 380 legitimate requests/s.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Close every bypass wire around your Auth Gateway",
					Details: []string{
						"An edge shield cannot filter packets that travel down a parallel **Clinic DNS -> Reverse Proxy** bypass edge.",
						"Delete the old bypass first, then wire **Clinic DNS -> Auth Gateway & PHI Shield -> Reverse Proxy**.",
					},
				},
				{
					Lead: "Layer WAF + Clerk JWKS + gql/limits.go + Forced RLS",
					Details: []string{
						"Drop volumetric floods at the gateway, reject deep/costly GraphQL ASTs before execution, and fail closed in Postgres RLS.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Auth Gateway & PHI Shield", PlainMeaning: "Edge WAF, Clerk JWKS verification, GraphQL AST cost guard, and 429 rate limiter."},
				{Term: "GraphQL AST Cost Guard", PlainMeaning: "gql/limits.go pre-execution walker blocking query bombs (depth 12, cost 20k)."},
				{Term: "rateLimitRps", PlainMeaning: "Numeric knob capping max admitted req/s before returning HTTP 429."},
			},
			ChallengeSummary: "Place **Auth Gateway & PHI Shield** with zero bypass to block **>= 85% of attacks**, holding **>= 98% uptime**, **<= 145ms p99**, and **<= $155/hr**.",
			LabProcedure: []string{
				"Press **X** and delete the exposed **Clinic DNS -> Reverse Proxy** wire.",
				"Place an **Auth Gateway & PHI Shield** at **(11, 9)**.",
				"Wire **Clinic DNS -> Auth Gateway -> Reverse Proxy**.",
				"Open **Node Inspector** on the Auth Gateway to tune **rateLimitRps** (e.g., 750 req/s) and confirm blocked abuse clears **85%**.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Auth Gateway · rateLimitRps (200-2000)",
					Consideration: "Lower **rateLimitRps** too far (e.g., 200) and real clinicians get HTTP 429; tune near **750** to admit legitimate bursts while clamping bots.",
				},
				{
					Setting:       "Auth Gateway · Token Bucket vs. Sliding Window",
					Consideration: "Test **Sliding Window** (+15% attack efficiency, +2ms delay) vs. **Token Bucket** (burst-friendly, zero extra delay).",
				},
			},
			SolutionHeadline: "Zero-bypass perimeter defense protects Go CPU and clinical PHI",
			SolutionIntro:    "For $8/hr, dropping 160 abuse probes/s at the front door keeps all 3 Go APIs cool and responsive for legitimate clinic care.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Never trust edge filtering alone for HIPAA",
					Details: []string{
						"Combine edge WAF with role-scoped React queries (careApi.ts), Go resolver role checks, and Forced Postgres RLS.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "HTTP 429", PlainMeaning: "Too Many Requests response enforcing rate limits cheaply before compute."},
				{Term: "Defense-in-Depth", PlainMeaning: "Independent security checks across Edge, Go API, and Forced Postgres RLS."},
			},
			WhatsNextTeaser: "Lesson 8 doubles telemetry writes to 260/s—discover why caches and Read Replicas cannot save a write-saturated primary.",
		},

		"L8": {
			MissionID:     "L8",
			GuideHeadline: "Breaking Past the Single-Primary Write Wall",
			GuideIntro:    "Multi-clinic biomarker and wearable check-in writes surged to **260 writes/s** alongside 260 reads/s. Your **Read Replica** sits green and idle because **every write still hits one PostgreSQL 16 primary** (130 req/s cap).",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Caches and Read Replicas scale reads—only sharding scales writes",
					Details: []string{
						"Replace the saturated single PG-16 + Read Replica with a stateless **Shard Proxy / Citus** fanning out to **2 Partitioned Telemetry DBs**.",
					},
				},
				{
					Lead: "Pick a shard key and storage engine built for appends",
					Details: []string{
						"Consistent Hashing spreads clinic/member writes evenly across shards; **LSM-Tree** storage boosts sustained write throughput.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Shard Proxy / Citus", PlainMeaning: "Stateless SQL router hashing partition keys to the owning shard and pooling sockets."},
				{Term: "Partitioned Telemetry DB", PlainMeaning: "Horizontally sharded write store splitting data across 2-16 logical shards."},
				{Term: "shardCount", PlainMeaning: "Numeric knob (2-16) scaling write partitions inside a sharded cluster."},
			},
			ChallengeSummary: "Route **Go API & Valkey -> Shard Proxy -> 2 Partitioned Telemetry DBs** to absorb **260 writes/s** with **>= 45% cache hit**, **>= 98% uptime**, **<= 140ms p99**, and **<= $195/hr**.",
			LabProcedure: []string{
				"Notice **Overloaded PG-16 Primary** burning red while **Idle Read Replica** stays green.",
				"Delete the single **PG-16 Primary** and **Read Replica** (press X).",
				"Place 1 **Shard Proxy / Citus** at **(29, 9)** and 2 **Partitioned Telemetry DBs** at **(34, 6)** and **(34, 12)**.",
				"Wire all 5 **Go APIs + Valkey Cache -> Shard Proxy -> both Shards** and watch availability pass 98%.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Partitioned Telemetry DB · shardCount (2-16) & Hash vs. Key-Range",
					Consideration: "Adjust **shardCount** to watch write capacity vs. +4%/shard cost; compare **Consistent Hashing** against **Key-Range** (-3ms reads, -10% write skew risk).",
				},
				{
					Setting:       "Shard Proxy · Proxy Router vs. Smart Go Driver",
					Consideration: "Compare **Proxy Router** (centralized pooling, +3ms hop) vs. **Smart Go Driver** (-2ms delay, -15% cost, coupled shard map).",
				},
			},
			SolutionHeadline: "Horizontal partitioning scales telemetry writes linearly",
			SolutionIntro:    "With Citus Shard Proxy hashing member keys across 2 LSM-tree shard groups, 260 writes/s land smoothly under 140ms p99.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Only shard what actually hits the write wall",
					Details: []string{
						"Keep strict ACID bookings and Stripe credits on unsharded PostgreSQL 16 where cross-row transactions stay simple; shard append-heavy telemetry separately.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Consistent Hashing", PlainMeaning: "Ring partitioning that moves only ~1/N keys when adding shards."},
				{Term: "LSM-Tree", PlainMeaning: "Append-optimized storage turning random writes into sequential disk flushes."},
			},
			WhatsNextTeaser: "Lesson 9 turns on live automated Chaos every 9 seconds—eliminate every Single Point of Failure and deploy Watchdog.",
		},

		"L9": {
			MissionID:     "L9",
			GuideHeadline: "Zero Single Points of Failure + Automated Watchdog",
			GuideIntro:    "Automated Chaos now crashes a server or browns out a zone every **9 seconds** while 500 req/s hits your clinic. Every solo node along your active path is a **Single Point of Failure (SPOF)**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Watchdog cuts MTTR; cross-wired twins prevent downtime",
					Details: []string{
						"Place **Watchdog & Telemetry** anywhere on the grid (no wires needed) to auto-heal crashed nodes rapidly.",
						"Mirror and cross-wire every solo tier (DNS, CDN, Object Store, Auth Gateway, Reverse Proxy, Valkey, Sync PG-16, Read Replica) and add a 4th Go API.",
					},
				},
				{
					Lead: "Manual node repair works live too",
					Details: []string{
						"Click any downed/repairing node on the canvas (or press **Repair Now** in Inspector) to accelerate recovery manually during a drill.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "SPOF", PlainMeaning: "Any lone component whose failure cuts off live traffic."},
				{Term: "Watchdog & Telemetry", PlainMeaning: "Passive self-healing monitor slashing recovery time (notify.Watchdog)."},
				{Term: "Cross-Wired Mesh", PlainMeaning: "Connecting both upstream twins to both downstream twins so any single crash detours seamlessly."},
			},
			ChallengeSummary: "Deploy **Watchdog**, eliminate **all SPOFs (0 SPOFs)**, survive **>= 1 live Chaos event**, and keep **>= 98.5% uptime** within **$255/hr**.",
			LabProcedure: []string{
				"Place **Watchdog & Telemetry** at **(5, 3)** immediately so crashed nodes begin auto-healing.",
				"Add a **4th Go API Service** at **(22, 15)** so 3 healthy survivors cover all 330 dynamic req/s.",
				"Place twin **DNS, CDN, Object Store, Auth Gateway, Reverse Proxy, Valkey Cache, Sync PG-16, and Read Replica** nodes.",
				"Cross-wire every adjacent pair (A->A, A->B, B->A, B->B), verify **0 SPOFs** on the Health Radar, and weather a Chaos event.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "PostgreSQL 16 · Sync Replication on Both Twins",
					Consideration: "Keep **Sync** enabled on both PG-16 twins so failover preserves high durability while cross-wired traffic shifts cleanly.",
				},
			},
			SolutionHeadline: "Active-active twins + Watchdog weather crashes effortlessly",
			SolutionIntro:    "With 0 SPOFs and Watchdog repairing faults in seconds, clinic availability holds >= 98.5% straight through automated Chaos crashes.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Real Onora reliability hooks",
					Details: []string{
						"Pair notify.Watchdog heartbeat exits with SET LOCAL statement_timeout and connection poisoning on failed advisory-lock unlocks.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "MTTR", PlainMeaning: "Mean Time to Recovery—shrinking recovery to seconds beats chasing unbreakable hardware."},
				{Term: "Fencing Token", PlainMeaning: "Monotonic epoch preventing a recovering old primary from overwriting new leader data."},
			},
			WhatsNextTeaser: "Act III begins with Boss 1: architect Onora's regional Wearable & Biomarker Lake from a blank canvas.",
		},

		"boss-wearables": {
			MissionID:     "boss-wearables",
			GuideHeadline: "Boss 1: Architecting Onora's Wearable & Biomarker Lake",
			GuideIntro:    "Blank canvas Staff design: **420/s** portal & lab PDF downloads, **80/s** bulk Whoop/Oura/Garmin and lab uploads, **260/s** metadata reads, **60/s** writes, and **60/s** abuse probes—all within **$260/hr**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Build three cleanly separated lanes from the front door",
					Details: []string{
						"Static lane: **Clients -> Edge CDN -> Object Store** (420/s SPA & PDFs).",
						"Async ingestion lane: **Auth Gateway -> Ingestion Splitter -> Object Store & Queue -> 2x Vitality Workers -> Object Store** (80/s batches).",
						"Metadata lane: **Auth Gateway -> Reverse Proxy -> 3x Tier-2 Go APIs -> Valkey Cache + 8-shard B-Tree Telemetry DB + Watchdog**.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "AES-256-GCM Tokens", PlainMeaning: "Encrypted Whoop/Oura/Garmin OAuth refresh tokens stored safely at rest."},
				{Term: "4-Pillar Vitality", PlainMeaning: "Body (45%), Mind (30%), Soul (15%), Adherence (10%) with weight renormalization."},
			},
			ChallengeSummary: "Architect all 3 lanes from scratch: **>= 96% uptime**, **>= 85% chunked batches**, **>= 65% CDN offload**, **<= 220ms p99**, and **<= $260/hr**.",
			LabProcedure: []string{
				"Wire **Members & Wearable Devices** directly to **Edge CDN** (top) and **Auth Gateway** (middle, 700 rps).",
				"Build the ingestion lane: **Auth Gateway -> Ingestion Splitter -> Durable Job Queue -> 2x Vitality Workers -> Object Store** (also wire **CDN -> Object Store** and **Splitter -> Object Store**).",
				"Build the metadata plane: **Auth Gateway -> Reverse Proxy -> 3x Tier-2 Go APIs -> Valkey Cache -> 8-shard Telemetry DB** (plus direct **Go API -> Sharded DB** for writes).",
				"Drop a **Watchdog & Telemetry** node and verify all 5 objectives turn green under **$260/hr**.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Ingestion Splitter · chunkFactor & Window-Aligned Mode",
					Consideration: "Switching to **Window-Aligned** boosts Vitality Worker throughput by +25% and cuts worker latency 15%.",
				},
				{
					Setting:       "Partitioned Telemetry DB · shardCount = 8, B-Tree",
					Consideration: "With 260 reads/s vs. 60 writes/s on biomarker metadata, **B-Tree** keeps range queries snappy without LSM read overhead.",
				},
			},
			SolutionHeadline: "Clean lane separation keeps charts fast during peak syncs",
			SolutionIntro:    "Separating static PDFs, async Vitality scoring, and cached sharded metadata passes comfortably around ~$196/hr.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Key interview takeaway",
					Details: []string{
						"Store heavy PDFs in encrypted Object Storage behind signed CDN links, and store normalized compact analyte rows in indexed database partitions.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Data Plane vs. Metadata Plane", PlainMeaning: "Keeping multi-MB files on CDN/Blob while serving KB records from Cache/DB."},
			},
			WhatsNextTeaser: "Boss 2 introduces a second locked traffic source: Onora's 6:00 AM Daily Moments & HITL RAG Fan-Out surge.",
		},

		"boss-moments": {
			MissionID:     "boss-moments",
			GuideHeadline: "Boss 2: 6 AM Daily Moments & HITL RAG Fan-Out",
			GuideIntro:    "At 6:00 AM Eastern, **1,000 req/s** arrives across **two locked sources** (Members & Care Portal + 6 AM Moments Burst), including 180/s burst skew and 80/s abuse probes—budget **$280/hr**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Wire BOTH locked sources through twin Auth Gateways",
					Details: []string{
						"Never leave either source unguarded or single-homed: fan both sources into **2 Auth Gateways** -> **Reverse Proxy -> 3x Tier-2 Go APIs**.",
					},
				},
				{
					Lead: "Pair Hybrid Fan-Out with dual Valkey Caches",
					Details: []string{
						"Push slow Opus generation + Voice/Clinical judge evals through **Durable Job Queue -> 2x HITL Workers**.",
						"Use two Tier-2 Valkey Caches (**Cache-Aside** for Care Portal queues + **Read-Through** for hot morning moments) backed by a 12-shard LSM Telemetry DB.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "HITL Pipeline", PlainMeaning: "Opus draft -> Voice + Clinical LLM judges -> retry once -> pending_review for Coach Taylor."},
				{Term: "pgvector HNSW", PlainMeaning: "Approximate nearest-neighbor index accelerating non-PHI voice exemplar lookup past 50k rows."},
				{Term: "Prompt Caching", PlainMeaning: "Stable >4,096-token core voice prefix cached at Anthropic to cut latency and cost."},
			},
			ChallengeSummary: "Sustain **1,000 req/s** across both locked sources with **>= 96% uptime**, **<= 180ms p99**, **>= 55% cache hits**, **HITL + Queue + Shards + Watchdog**, within **$280/hr**.",
			LabProcedure: []string{
				"Wire **Members & Care Portal -> Edge CDN** (260/s static), and wire **BOTH sources -> twin Auth Gateways -> Reverse Proxy**.",
				"Place **3 Tier-2 Go APIs** feeding **2 Tier-2 Valkey Caches** (Cache-Aside + Read-Through) and a **Durable Job Queue**.",
				"Wire **Durable Job Queue -> 2 HITL Workers -> Hot-Key Cache & 12-shard LSM Telemetry DB** (plus **both Caches -> Sharded DB**).",
				"Add **Watchdog & Telemetry** and confirm p99 stays **<= 180ms** under **$280/hr**.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Hot-Key Cache · Read-Through Mode (Tier 2)",
					Consideration: "Read-Through boosts hit ratio (+1.5%) and models coalesced hot-key loading during synchronized 6 AM moment opens.",
				},
				{
					Setting:       "Partitioned Telemetry DB · 12 Shards + LSM-Tree",
					Consideration: "LSM-Tree + 12 shards smoothly absorbs both 140/s direct writes and background HITL worker persistence.",
				},
			},
			SolutionHeadline: "Hybrid HITL fan-out keeps 6 AM coaching calm and fast",
			SolutionIntro:    "Dual Tier-2 Valkey Caches absorb morning hot-key spikes while async HITL workers run Opus + Voice/Clinical evals off the critical path.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Zero PHI in vector RAG corpus",
					Details: []string{
						"Keep coach_corpus_chunks strictly non-PHI voice exemplars; inject consent-gated clinical context only in the volatile user turn.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Keyset Fan-Out", PlainMeaning: "Scanning eligible members by cursor rather than full-table OFFSET scans."},
			},
			WhatsNextTeaser: "Boss 3 tackles live real-time streaming: 460/s Ask Onora SSE streams with sentence-gated Rules -> Haiku -> Opus guardrails.",
		},

		"boss-ask-onora": {
			MissionID:     "boss-ask-onora",
			GuideHeadline: "Boss 3: Ask Onora Live SSE & Tiered Guardrails",
			GuideIntro:    "**460 live Ask Onora SSE streams/s** exceed a single SSE node's 450/s cap—arriving alongside 280/s chat state API calls, 120/s static files, 20/s meal vision uploads, and 70/s abuse probes within **$260/hr**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Dedicate 2+ Ask Onora SSE nodes with per-write deadlines",
					Details: []string{
						"Wire **Clinic DNS -> 2x Ask Onora SSE & Guardrails** so 460/s streams split safely with failover headroom.",
						"Back them with a **Durable Job Queue -> Tier-2 16-shard LSM DB** for chat history and a **Write-Through Cache** for usage.Begin leases.",
					},
				},
				{
					Lead: "Keep meal vision photos off SSE streams",
					Details: []string{
						"Route 20/s meal photo uploads out-of-band via **Auth Gateway -> Ingestion Splitter -> Object Store**, served via **Edge CDN**.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "boundedResponseWrites", PlainMeaning: "http.ResponseController 10s per-write deadline evicting dead SSE clients safely."},
				{Term: "Tiered Guardrails", PlainMeaning: "Fail-closed Rules -> Haiku -> Opus gating every sentence before SSE flush."},
				{Term: "parseSSEChunk", PlainMeaning: "apps/mobile incremental byte parser handling arbitrary chunk splits and CRLF."},
			},
			ChallengeSummary: "Hold **<= 150ms p99** and **>= 96% uptime** across **950 req/s** with **>= 2 AI-SSE + Queue + Shards + Watchdog** and **>= 80% chunked meal uploads** within **$260/hr**.",
			LabProcedure: []string{
				"Place **Clinic DNS** at **(7, 9)** branching to **Edge CDN** (top), **2x Ask Onora SSE** (middle), and **Auth Gateway** (bottom).",
				"Wire both **AI-SSE** nodes to **Durable Job Queue -> Tier-2 Partitioned Telemetry DB (16 shards, LSM)** and to a **Write-Through Valkey Cache**.",
				"Wire **Auth Gateway -> Ingestion Splitter -> Object Store** (and **Edge CDN -> Object Store**) for meal vision uploads.",
				"Wire **Auth Gateway -> Reverse Proxy -> 2x Tier-2 Go APIs -> Cache & Sharded DB**, plus **Watchdog & Telemetry**.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Valkey Cache · Write-Through Mode",
					Consideration: "Keeps active Ask Onora concurrency leases (usage.Begin) and recent 30-turn context immediately warm.",
				},
				{
					Setting:       "Partitioned Telemetry DB · Tier 2, 16 Shards, LSM-Tree",
					Consideration: "Append-heavy chat transcript turns and guardrail audit entries fit LSM-Tree sequentially at low tail latency.",
				},
			},
			SolutionHeadline: "Dedicated SSE lanes + out-of-band meal uploads hold p99 <= 150ms",
			SolutionIntro:    "Twin AI-SSE nodes handle 460/s streams smoothly while meal photos upload cleanly to Object Store without ever stalling live chat.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Detached audit safety",
					Details: []string{
						"Write guardrail_incidents under context.WithoutCancel(5s) so client disconnects can never erase clinical safety logs.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "usage.Begin Lease", PlainMeaning: "Durable Postgres rate/concurrency lease (fail-closed, non-refundable on drop)."},
			},
			WhatsNextTeaser: "Boss 4 tests strict ACID durability under Chaos: Concierge Booking, Service Credits & Stripe Checkout.",
		},

		"boss-concierge": {
			MissionID:     "boss-concierge",
			GuideHeadline: "Boss 4: Concierge Booking, Credits & Stripe Checkout",
			GuideIntro:    "Zero-loss clinical commerce under live Chaos (crashes + DDoS every **9s**): **160/s** ACID bookings & Stripe checkouts, **180/s** reads, **90/s** writes, and **120/s** abuse probes within **$250/hr**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Zero-loss ACID requires Synchronous PostgreSQL 16 twins",
					Details: []string{
						"Async replication risks losing recent credit debits on crash—run **2x Tier-2 Sync PostgreSQL 16 (B-Tree)** primaries for **>= 99.5% durability**.",
						"Offload the 180/s schedule/dashboard reads onto a **Read Replica**.",
					},
				},
				{
					Lead: "Cross-wire twin Sliding-Window Gateways and an Outbox Queue",
					Details: []string{
						"Sliding-Window Gateways clamp 120/s abuse probes to **<= 5/s leaked**; a **Durable Job Queue** models the Transactional Outbox for Stripe webhooks and push alerts.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Dual Advisory Locks", PlainMeaning: "member: locked strictly before provider:/resource: for deadlock-free booking safety."},
				{Term: "CommitResponseWriter", PlainMeaning: "Buffers GraphQL response bytes until tx.Commit() succeeds cleanly."},
				{Term: "Transactional Outbox", PlainMeaning: "Writing booking + outbox event in one SQL tx so crashes never drop Stripe hooks."},
			},
			ChallengeSummary: "Achieve **>= 99.5% durability**, **>= 96% uptime** under live Chaos, **<= 5/s leaked attacks**, full HA + Outbox stack, all within **$250/hr**.",
			LabProcedure: []string{
				"Place twin **Sliding-Window Auth Gateways** (rateLimitRps 600) cross-wired to twin **Reverse Proxies** and **3x Tier-2 Go APIs**.",
				"Place **2x Tier-2 Sync PostgreSQL 16 (B-Tree)** databases and cross-wire all 3 Go APIs to both primaries.",
				"Add a **Postgres Read Replica** (wired from Go APIs and both SQL primaries) plus a **Durable Outbox Queue** (wired from Go APIs and SQL) and **Watchdog**.",
				"Sustain all 5 objectives for 5 seconds straight through automated crashes and DDoS waves.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "PostgreSQL 16 · Sync Replication + B-Tree",
					Consideration: "Switching even one primary back to Async drops durability below 99.5%—verify Sync is active on both PG-16 nodes.",
				},
				{
					Setting:       "Auth Gateway · Sliding Window (600 rps)",
					Consideration: "Sliding Window boosts attack defense +15% and adds checkout durability protection.",
				},
			},
			SolutionHeadline: "Synchronous ACID twins + Outbox protect every clinic credit",
			SolutionIntro:    "Cross-wired Gateways, Proxies, Tier-2 Go APIs, and Sync PG-16 primaries deliver >= 99.5% durability straight through live Chaos.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Real Onora Stripe & booking safety",
					Details: []string{
						"Combine HMAC-first processed_stripe_events deduplication, data.AfterCommit Stripe calls, and status-predicated state machines.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Warn-Never-Block", PlainMeaning: "Staff concierge overrides warn without hard-blocking, while member self-booking hard-blocks."},
			},
			WhatsNextTeaser: "Boss 5 is the national capstone: all 8 clinical workloads at 1,530 req/s surviving nonstop Chaos.",
		},

		"boss-national": {
			MissionID:     "boss-national",
			GuideHeadline: "Boss 5: Onora National Multi-Clinic Flagship",
			GuideIntro:    "Every clinical pattern converges at **1,530 req/s** across **all 8 traffic classes** with live Chaos firing every **10 seconds** (crashes, 2.2x morning bursts, DDoS waves) within **$420/hr**.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Bulkhead-isolate all four operational planes",
					Details: []string{
						"Static plane: **Tier-2 DNS -> Edge CDN -> Object Store** (520/s SPA & PDFs).",
						"Live AI plane: **DNS -> Ask Onora SSE -> Queue & Sharded DB** (120/s SSE).",
						"Async batch & HITL plane: **2x Auth Gateways -> Splitter -> Queue -> Tier-2 Vitality Worker -> Object Store**, plus **2x LB -> Tier-2 HITL Worker -> Cache & Sharded DB**.",
						"Core API & ACID plane: **2x LB -> 3x Tier-3 Go APIs -> Tier-2 Valkey + Tier-2 16-shard LSM Telemetry DB + Tier-2 Sync PG-16 Billing DB + Watchdog**.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Bulkhead Isolation", PlainMeaning: "Keeping billing, AI, wearables, and static planes separate so faults stay contained."},
				{Term: "Polyglot Persistence", PlainMeaning: "Matching Object Store, Valkey, Sharded LSM, and Sync PG-16 to each workload."},
				{Term: "Cell Architecture", PlainMeaning: "Grouping regional clinics into self-contained blast-radius cells."},
			},
			ChallengeSummary: "Connect all **11 core lanes**, survive **>= 1 live Chaos event** with Watchdog, hold **>= 95% uptime**, **<= 220ms p99**, **>= 98% durability**, within **$420/hr**.",
			LabProcedure: []string{
				"Wire **both locked sources** into **Tier-2 Clinic DNS**, branching to **Edge CDN** (top), **twin Auth Gateways** (middle), and **Ask Onora SSE** (lower).",
				"Wire **twin Auth Gateways** to **Ingestion Splitter -> Queue -> Tier-2 Vitality Worker -> Object Store** and to **twin Reverse Proxies**.",
				"Cross-wire **twin Reverse Proxies** into **3x Tier-3 Go APIs** + **Tier-2 HITL Worker**.",
				"Wire **Go APIs** into **Tier-2 Valkey Cache**, **Tier-2 16-shard LSM Telemetry DB**, **Tier-2 Sync PG-16 Billing DB**, and **Queue**; place **Watchdog** and sustain for 5s through Chaos.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Go API Fleet · Tier 3 + dbPoolSize Tuning",
					Consideration: "Upgrading all 3 Go APIs to Tier 3 provides 1,092 req/s total compute—absorbing a node crash plus a 2.2x morning burst cleanly.",
				},
				{
					Setting:       "Billing PG-16 (Sync B-Tree) vs. Telemetry DB (16s LSM)",
					Consideration: "Polyglot storage keeps Billing strictly ACID (>= 98% durability) while LSM shards absorb high-write wearables and chat.",
				},
			},
			SolutionHeadline: "National bulkhead isolation survives every Chaos wave",
			SolutionIntro:    "All 11 lanes cooperate smoothly at ~$338/hr—proving Onora can scale from one Chattanooga clinic to a national network.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Staff-level operational discipline",
					Details: []string{
						"Pair progressive 1-cell rollouts with clinical North-Star SLIs and fail-closed guardrail monitoring.",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "North-Star SLI", PlainMeaning: "User-visible clinical chart/booking success + guardrail integrity gating rollouts."},
			},
			WhatsNextTeaser: "Graduate to the Onora Clinic Scale Lab (∞) to size 10k, 100k, and 1M-request clinic demand interactively.",
		},

		"sandbox": {
			MissionID:     "sandbox",
			GuideHeadline: "Onora Clinic Scale Lab: Sizing 10k to 1M Clinic Demand",
			GuideIntro:    "Open **Tools -> Stress Tests** to model real Onora clinic demand from DAU, requests/day, peak multiplier, and read ratio—comparing **Mixed Clinic** vs. **Portal & API Only** workloads.",
			GuidePoints: []model.LessonGuideBullet{
				{
					Lead: "Follow the 4-step graduation workflow",
					Details: []string{
						"1. Apply **1M National** (Mixed Clinic: 1,158 peak req/s) and click **Record Baseline**.",
						"2. Fix the top red bottleneck one change at a time (Object Store + Splitter for Mixed Clinic; parallel GW/LB/Cache/DB for Portal & API Only) and compare deltas.",
						"3. Trigger **Lose a Server** and verify resilience (add Watchdog and twin tiers if uptime dips).",
						"4. Push to **2x Peak** (2,315 peak req/s) and graduate with **Grade A or S**, **>= 97% uptime**, and **Reliability & Scalability >= 80**.",
					},
				},
			},
			GuideParagraphs: []string{},
			GuideTerms: []model.LessonTermCallout{
				{Term: "Mixed Clinic Profile", PlainMeaning: "60% of reads are static SPA/PDFs, 40% GraphQL reads; 90% chart writes, 10% wearable batches."},
				{Term: "Portal & API Only", PlainMeaning: "100% dynamic GraphQL/REST reads and writes—stresses Gateway, LB, Go APIs, Cache, and SQL directly."},
				{Term: "PACELC", PlainMeaning: "Evaluates Latency vs. Consistency during healthy operation as well as Partition trade-offs."},
			},
			ChallengeSummary: "Experiment freely or complete the 4-step Scale Lab graduation: earn **Grade A or S**, **>= 97% uptime**, and **Reliability >= 80 & Scalability >= 80**.",
			LabProcedure: []string{
				"Open **Tools -> Stress Tests** to reveal the embedded **Onora Clinic Scale Lab** calculator.",
				"Select **1M National** preset, click **Apply to Board**, and click **Record Baseline**.",
				"Read the live **Bottleneck Diagnosis**, upgrade or wire one tier at a time, and inspect the **Baseline Delta** table.",
				"Run **Lose a Server**, then test **Apply 2x Peak** or switch between all 5 **Stack Profiles** to compare cost and p99.",
			},
			ConfigConsiderations: []model.LessonConfigNote{
				{
					Setting:       "Stack Profile Switcher (5 Stacks)",
					Consideration: "Compare **Onora Real Stack (Lightsail)** against **Standard Go+React**, **AWS**, **GCP**, and **Kubernetes OSS** in live cost and Debrief.",
				},
				{
					Setting:       "All 4 Exposed Numeric Knobs",
					Consideration: "Experiment with **dbPoolSize**, **rateLimitRps**, **shardCount**, and **chunkFactor** under 1M and 2x Peak traffic.",
				},
			},
			SolutionHeadline: "Measured restraint beats premature complexity",
			SolutionIntro:    "The reference multi-lane architecture handles all 8 traffic classes cleanly—and your custom Scale Lab design shows exactly when each tier earns its cost.",
			SolutionPoints: []model.LessonGuideBullet{
				{
					Lead: "Export your design as real code",
					Details: []string{
						"Open **Code & IaC** to generate runnable **Go Service**, **React Client**, **Docker & Caddy**, **Terraform HCL**, and **Kubernetes YAML** directly from your canvas!",
					},
				},
			},
			SolutionParagraphs: []string{},
			CalledOutTerms: []model.LessonTermCallout{
				{Term: "Back-of-the-Envelope Math", PlainMeaning: "DAU x req/day / 86,400 x peak multiplier = peak req/s target."},
			},
			WhatsNextTeaser: "Open Code & IaC or Share / Snapshots to export your Onora architecture and review your Staff Debrief Report.",
		},
	}
}
