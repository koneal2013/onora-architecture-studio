# Onora Architecture Studio

An interactive **Go 1.26 + React 19** system design game and architecture workbench grounded in **Onora** (*"Longer Life. Higher Purpose."*), a concierge longevity-clinic platform. Design, wire, tune, stress-test, and export live distributed clinic architectures across **14 progressive engineering missions** and an open **Clinic Scale Lab** — driven by an authoritative pure-stdlib Go simulation engine and a 60fps HTML5 2D canvas workspace.

---

## Studio Walkthrough

| Light Cream Default — Lesson L1 Workspace | Dark Forest Theme — Boss B5 & DDIA Health Radar |
| :---: | :---: |
| ![Light Cream Lesson L1 Studio](docs/screenshots/light-studio.png) | ![Dark Forest Boss B5 with DDIA Health Radar](docs/screenshots/dark-boss-radar.png) |
| *Warm Alabaster Cream studio with Dark Forest header, Coach Taylor Reed guidance, live telemetry bar, and orthogonal 50x20 grid.* | *Dark Forest architecture mode running the 19-node National Multi-Clinic Platform with live packet flow, DDIA radar, and 40s sparkline.* |

| Board-Reactive 5-Stack Code & IaC Export | DDIA Scorecard & Staff Interview Debrief |
| :---: | :---: |
| ![Go and React Code and IaC Blueprints](docs/screenshots/codegen-go-react.png) | ![DDIA Scorecard and Staff Interview Debrief](docs/screenshots/interview-debrief.png) |
| *Live syntax-highlighted Go 1.26, React 19, Docker + Caddy, Terraform HCL, and Kubernetes YAML generated directly from the active board.* | *Four-pillar DDIA grading, 3x peak capacity math, single-point-of-failure audit, staff interview practice prompts, and 5-stack cost matrix.* |

---

## System Architecture

```text
  React 19 + TypeScript 5.9 + Vite 8 (:5174)       Go 1.26 Engine (:8095, pure stdlib)
  +----------------------------------------+       +--------------------------------------+
  | - 60fps 2D Orthogonal <canvas> Board   | REST  | - 15-Scenario Onora Curriculum       |
  | - Onora Design System (Cream + Dark    |  +    | - Two-Pass Analytical Flow Solver    |
  |   Forest, Two-Golds Law, design-lint)  | 10Hz  | - 25Hz Fixed-Step Live Sim Sessions  |
  | - Node Inspector (+ 4 numeric knobs),  | SSE   | - 5 Chaos Modes & Manual Node Repair |
  |   Learning Rail, DDIA Radar, Chaos     |<----->| - SPOF & 4-Pillar DDIA Grading       |
  |   Deck, Scale Lab & Playbook Viewer    | /api  | - 5-Stack Board-Reactive Codegen     |
  | - Web Audio + CC0 Interface SFX        |       | - Atomic JSON Store & Immutable      |
  | - localStorage offline state mirror    |       |   Shareable Snapshots                |
  +----------------------------------------+       +--------------------------------------+
```

### Core Capabilities

- **Authoritative Go Simulation Engine (`backend/internal/sim`):** Runs a deterministic two-pass analytical flow solver inside a 25 Hz fixed-step session loop, streaming state diffs over 10 Hz Server-Sent Events (`http.ResponseController` per-write deadlines and 15 s heartbeats). Supports 19 infrastructure node types, 9 clinical traffic classes (`read`, `write`, `static`, `batch`, `chunk`, `ai_sse`, `burst`, `acid`, `abuse`), and 4 live numeric tuning knobs (`dbPoolSize`, `rateLimitRps`, `shardCount`, `chunkFactor`).
- **60fps Interactive Canvas (`frontend/src/canvas`):** Orthogonal Manhattan edge routing, animated directional traffic packets, live saturation badges, node crash/repair overlays, bulk topology auto-fit, undo/redo history, and keyboard shortcuts (`V` Select, `W` Wire, `D` Delete, `Space` Pause/Resume, `F` Fit).
- **Onora Design-System Fidelity (`frontend/src/theme`, `scripts/design-lint.mjs`):** Warm Alabaster Cream (`#F5F1E7`) default workspace paired with Dark Forest (`#13241C`) architectural mode and header, implementing the **Two-Golds Law** (`#A68136` on Cream surfaces, `#C9A24A` on Dark Forest, `#13241C` dark ink on gold accents — never white-on-gold). Typography pairs `Cormorant Garamond`, `Lora` (italic editorial voice reserved for Coach Taylor Reed), `Montserrat`, and `IBM Plex Mono`, with automated static checks via `pnpm lint` enforcing zero hardcoded colors, zero retired hex values, and zero emoji.
- **Audio Feedback (`frontend/public/sfx`):** Tactile Kenney.nl CC0 interface sound effects paired with a built-in Web Audio D-major pentatonic synthesizer fallback.

---

## Onora Case-Study Curriculum (15 Scenarios)

All scenarios model realistic longevity-clinic workloads, HIPAA/PHI boundaries, Postgres Forced RLS, and Go + React operational seams. Each scenario includes an interactive worked solution, a JSON + printable HTML study playbook, glossary annotations, prediction checks, and staff-level interview debrief prompts.

### Act I — Clinic Foundations (`L1`–`L5`)
1. **`L1` · First Clinic API & Chart Store** — Wire a stateless Go API service and PostgreSQL 16 (RLS) primary for member chart reads and check-in writes.
2. **`L2` · Horizontal Go API & Reverse Proxy** — Scale Go API replicas horizontally behind a Layer 7 reverse proxy and load balancer.
3. **`L3` · Care Portal Cache-Aside & React Query** — Relieve serialized GraphQL RLS queries with Valkey/Redis cache-aside and client stale-time policies.
4. **`L4` · React SPA & Lab PDFs via Edge CDN** — Offload Care Portal static bundles and clinical lab PDFs to edge CDN and object storage.
5. **`L5` · Read Replicas for Vitality Charts** — Separate heavy clinician roster and biomarker reads onto PostgreSQL read replicas.

### Act II — Clinic Scale & Safety (`L6`–`L9`)
6. **`L6` · 7 AM Wearable & Lab Ingestion Pipeline** — Split bulk morning wearable/lab syncs and recompute Vitality scores asynchronously through durable queues and worker pools.
7. **`L7` · Dual-Surface Auth Gateway, Rate Limits & PHI Shield** — Block credential stuffing and GraphQL AST DoS with token-bucket rate limiting and edge auth enforcement.
8. **`L8` · Multi-Clinic Partitioning & High-Write Telemetry** — Partition high-write biomarker telemetry across sharded LSM storage and shard routers.
9. **`L9` · Surviving Outages — Zero SPOFs & Watchdog** — Eliminate single points of failure with N+1 redundancy and automated watchdog recovery under live faults.

### Act III — Onora Production Bosses (`B1`–`B5`)
10. **`B1` (`boss-wearables`) · Onora Wearable & Biomarker Lake** — Bulk lab imports, encrypted OAuth syncs, and async Vitality recomputation.
11. **`B2` (`boss-moments`) · 6 AM Daily Moments & HITL RAG Fan-Out** — Scale prompt-cached AI coaching bursts, evals, and the Care Portal human-in-the-loop review queue.
12. **`B3` (`boss-ask-onora`) · Ask Onora Live SSE & Tiered Guardrails** — Sentence-gated AI streaming, per-write SSE deadlines, and meal vision offload.
13. **`B4` (`boss-concierge`) · Concierge Booking, Credits & Stripe Checkout** — Dual advisory locks, synchronous ACID commits, and replay-proof Stripe webhooks.
14. **`B5` (`boss-national`) · Onora National Multi-Clinic Platform** — Isolate all clinical workloads across dedicated lanes and survive nonstop live chaos waves.

### Optional Lab — Open Capacity Workbench
15. **`sandbox` · Onora Clinic Scale Lab** — Interactive DAU-to-QPS calculator (`10k` / `100k` / `1M` daily sessions), `Mixed Clinic` vs. `Portal & API Only` workload mix toggle, baseline delta recording, and live `Crash a Node` / `2x Peak` drills with one-click node repair.

---

## Board-Reactive 5-Stack Code & IaC Generation

Every topology change, node tier, edge connection, and numeric tuning knob (`dbPoolSize`, `rateLimitRps`, `shardCount`, `chunkFactor`) updates generated blueprints live across **5 output stacks**:

| Output Stack | Generated Artifact | What It Reflects |
| :--- | :--- | :--- |
| **Go 1.26 Service** | `cmd/api/main.go` | `net/http` mux, `pgxpool` sizing, Forced RLS GUC helpers, `singleflight` cache-aside, rate limiter, bounded worker pools, SSE `ResponseController` deadlines, and watchdog (`gofmt`-clean). |
| **React 19 + TS Client** | `src/api/onoraClient.ts` | Typed `fetch` + TanStack Query `staleTime` hooks, monotonic sequence stale-guard (`useClinicalRead`), `AbortController` cancellation, idempotent `requestId` retries, and `parseSSEStream`. |
| **Docker Compose + Caddy** | `compose.yaml + Caddyfile` | Multi-container Lightsail-style deployment with TLS, zstd/gzip compression, unbuffered SSE streaming, PostgreSQL 16 + `pgvector`, Valkey 8, and resource caps. |
| **Terraform (HCL)** | `main.tf` | Declarative cloud resources mapped to the selected deployment profile. |
| **Kubernetes (YAML)** | `k8s-manifest.yaml` | Deployments, StatefulSets, HPA autoscalers, Ingress/Gateway routes, PodDisruptionBudgets, and HIPAA least-privilege NetworkPolicies. |

Generated output and unit-economics cost comparisons adapt across **5 deployment profiles**: `Onora Real Stack (Lightsail)`, `Standard Go + React`, `AWS Production`, `GCP Production`, and `Kubernetes OSS`.

---

## HTTP & SSE API Reference (20 Endpoints)

The pure-stdlib Go server exposes 20 JSON/HTML/SSE endpoints under `/api/*` (bounded 1 MiB JSON payloads, CORS, `X-Content-Type-Options: nosniff`, `X-Frame-Options: SAMEORIGIN`, and optional static SPA serving):

| Group | Method & Path | Purpose |
| :--- | :--- | :--- |
| **Health & Curriculum** | `GET /api/health` | Server version, uptime, and active live session count |
| | `GET /api/curriculum` | Full payload: 15 missions, 19 nodes, 19 guides, 5 stack profiles, 64 glossary terms, 14 predictions, 15 drills, 9 traffic specs, 4 scale presets |
| | `GET /api/playbooks/{missionId}` | Study playbook as JSON or printable HTML (`?format=html`) |
| **Simulation & 10 Hz SSE** | `POST /api/sim/evaluate` | Stateless topology evaluation, objectives check, and DDIA debrief |
| | `POST /api/sim/sessions` | Start a 25 Hz fixed-step live simulation session |
| | `GET /api/sim/sessions/{id}/stream` | 10 Hz Server-Sent Events stream (`event: init` + `event: frame`) |
| | `PUT /api/sim/sessions/{id}/topology` | Push live node/edge/knob mutations to an active session |
| | `POST /api/sim/sessions/{id}/control` | Session controls (`pause`, `resume`, `reset`, `load_solution`, `switch_mission`, `set_stack`, `set_traffic_scale`, `set_traffic_override`) |
| | `POST /api/sim/sessions/{id}/chaos` | Inject faults (`node_crash`, `traffic_spike`, `db_slowdown`, `cache_flush`, `abuse_wave`) |
| | `POST /api/sim/sessions/{id}/repair` | Incrementally repair a downed node during a chaos drill |
| | `DELETE /api/sim/sessions/{id}` | Terminate and clean up a simulation session |
| **Codegen & Scale Lab** | `POST /api/iac/generate` | Generate live board-reactive code for any of the 5 stacks + 5 profiles |
| | `POST /api/scale/estimate` | Compute DAU-to-QPS, peak traffic mix, and storage projections |
| **Persistence & Snapshots** | `GET /api/designs` | List saved per-mission board designs |
| | `PUT /api/designs/{missionId}` | Save a mission board design |
| | `DELETE /api/designs/{missionId}` | Delete a saved mission design |
| | `GET /api/progress` | Read completed missions, grades, and quiz state |
| | `PUT /api/progress` | Persist mission progress and grades |
| | `POST /api/snapshots` | Create an immutable shareable topology snapshot |
| | `GET /api/snapshots/{id}` | Retrieve an immutable snapshot by ID |

---

## Quick Start

### Prerequisites
- **Go 1.26+**
- **Node.js 20+** (CI uses Node 22) and **pnpm 9+** (`9.12.0`)

### Local Development
```bash
# 1. Install frontend dependencies once
cd frontend && pnpm install && cd ..

# 2. Run Go simulation engine (:8095) + React Vite studio (:5174)
make dev
```
Open **http://localhost:5174**.

### Lint, Test & Single-Binary Build
```bash
# Run Go vet + Onora design-system lint + TypeScript typecheck
make lint

# Run Go race-detector suite + frontend typecheck + Vitest suite
make test

# Build frontend/dist and backend/bin/onora-studio
make build

# Run the standalone production binary serving both /api/* and frontend/dist
./backend/bin/onora-studio
```
Open **http://localhost:8095**.

### Docker Compose (Single Non-Root Container)
```bash
docker compose up --build
```
Open **http://localhost:8095**.

### Configuration Environment Variables
| Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` (or `ONORA_GAME_PORT`) | `8095` | HTTP and SSE listen port |
| `ONORA_GAME_DATA_DIR` | `.onora-game-data` | Directory for persisted designs, progress, and snapshots |
| `ONORA_GAME_STATIC_DIR` (or `ONORA_STATIC_DIR`) | auto-detected `frontend/dist` | Static SPA asset directory served at `/` |
| `ONORA_GAME_CORS_ORIGIN` | `http://localhost:5174`, `http://127.0.0.1:5174` | Additional comma-separated allowed CORS origins |

---

## Credits & Attribution

- **Game Mechanics & Pedagogical Inspiration:** Inspired by and adapted from [`eugeniosp3/flowy_system_design_game`](https://github.com/eugeniosp3/flowy_system_design_game) — re-architected from the ground up around an authoritative pure-stdlib Go 1.26 backend, 10 Hz SSE live simulation engine, 5-stack Go + React + IaC code generation, and the Onora clinical engineering curriculum.
- **Interface Audio:** CC0 1.0 Public Domain sound effects from [Kenney.nl Interface Sounds](https://kenney.nl/assets/interface-sounds) (see `frontend/public/sfx/LICENSE-CC0.txt`), paired with a built-in Web Audio D-major pentatonic synthesizer fallback.
- **Demo Personas:** All member and clinician names shown in scenarios (James Whitfield, Taylor Reed, Dr. Elena Vasquez, Bobby Alvarez) are fictional Onora reference fixtures — zero real patient data, personal credentials, or secrets are included in this repository.
