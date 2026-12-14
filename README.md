# Onora Architecture Studio

An interactive **Golang + React** system design studio grounded in **Onora** (*"Longer Life. Higher Purpose."*), a concierge longevity-clinic platform. Design, wire, stress-test, and debug live distributed architectures across **14 progressive clinic missions** and an open **Clinic Scale Lab** — backed by an authoritative Go simulation engine and a 60fps HTML5 2D canvas workspace.

---

## Architecture

```text
  React 19 + Vite 8 Studio (:5174)                 Go 1.26 Engine (:8095, pure stdlib)
  ┌──────────────────────────────────┐             ┌────────────────────────────────────┐
  │ • 60fps 2D Orthogonal <canvas>   │  REST +     │ • 15-Mission Onora Curriculum      │
  │ • Onora Design System (Cream +   │  10Hz SSE   │ • Two-Pass Analytical Flow Solver  │
  │   Dark Forest, Two-Golds Law)    │◄───────────►│ • 25Hz Fixed-Step Live Sessions    │
  │ • Node Inspector (+ 4 numeric    │  /api/*     │ • Chaos Injection & Manual Repair  │
  │   knobs), Learning Rail, Radar,  │             │ • SPOF & 4-Pillar DDIA Grading     │
  │   Chaos Deck, Clinic Scale Lab   │             │ • 5-Stack Codegen (Go/React/Docker │
  │ • Web Audio SFX + Pentatonic     │             │   +Caddy/Terraform/Kubernetes)     │
  │ • localStorage offline mirror    │             │ • JSON Persistence & Snapshots     │
  └──────────────────────────────────┘             └────────────────────────────────────┘
```

### Curriculum Overview (15 Scenarios)
- **Act I · Clinic Foundations (`L1`–`L5`):** First Clinic API & Chart Store · Horizontal Go API & Reverse Proxy · Care Portal Cache-Aside & React Query · React SPA & Lab PDFs via Edge CDN · Read Replicas for Vitality Charts
- **Act II · Clinic Scale & Safety (`L6`–`L9`):** 7 AM Wearable & Lab Ingestion Pipeline · Dual-Surface Auth Gateway, Rate Limits & PHI Shield · Multi-Clinic Partitioning & High-Write Telemetry · Surviving Outages — Zero SPOFs & Watchdog
- **Act III · Onora Production Bosses (`B1`–`B5`):** Wearable & Biomarker Lake · 6 AM Daily Moments & HITL RAG Fan-Out · Ask Onora Live SSE & Tiered Guardrails · Concierge Booking, Credits & Stripe Checkout · National Multi-Clinic Platform
- **Clinic Scale Lab (`∞`):** Interactive DAU-to-QPS calculator (10k / 100k / 1M daily sessions), Mixed Clinic vs. Portal/API workload toggle, baseline delta recording, and server-crash / 2× peak drills.

---

## Quick Start

### Prerequisites
- **Go 1.26+**
- **Node.js 20+** and **pnpm 9+**

### Local Development
```bash
# Install frontend dependencies once
cd frontend && pnpm install && cd ..

# Run Go simulation server (:8095) + React dev studio (:5174)
make dev
```
Open **http://localhost:5174** in your browser.

### Tests & Verification
```bash
make test
make build
```

### Production Container (Single Binary + Static SPA)
```bash
docker compose up --build
```
Open **http://localhost:8095**.

---

## Credits & Attribution

- **Game Mechanics & Pedagogical Inspiration:** Inspired by and adapted from [`eugeniosp3/flowy_system_design_game`](https://github.com/eugeniosp3/flowy_system_design_game) — re-architected from the ground up with an authoritative Go backend, SSE streaming simulation engine, multi-stack Go+React codegen, and Onora clinical engineering curriculum.
- **Interface Audio:** CC0 sound effects from [Kenney.nl Interface Sounds](https://kenney.nl/assets/interface-sounds) (see `frontend/public/sfx/LICENSE-CC0.txt`), paired with a built-in Web Audio D-major pentatonic synthesizer fallback.
- **Demo Personas:** All member and clinician names shown in scenarios (James Whitfield, Taylor Reed, Dr. Elena Vasquez, Bobby Alvarez) are fictional Onora reference fixtures — zero real patient data or credentials are included in this repository.
