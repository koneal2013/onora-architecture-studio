// Package iac generates board-reactive, production-idiomatic Go, React,
// Docker+Caddy, Terraform HCL, and Kubernetes YAML code directly from the
// user's current architecture topology, node knobs, and selected stack profile.
package iac

import (
	"fmt"
	"sort"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

// MissionContext provides optional mission metadata for generated code headers.
type MissionContext struct {
	ID    string
	Code  string
	Title string
}

const (
	whatIsStackPlain    = "A stack is one complete, deployable representation of your clinic architecture — application code, edge proxy, or cloud infrastructure — kept in sync so you can review diffs, test locally, or ship cleanly."
	whatIsProviderPlain = "A stack profile maps each logical architecture component to its concrete Go, React, container, or cloud service target without changing the underlying system design."
)

var kindOrder = []model.NodeKind{
	model.NodeDNS,
	model.NodeCDN,
	model.NodeGateway,
	model.NodeLoadBalancer,
	model.NodeAppServer,
	model.NodeWSGateway,
	model.NodeChunker,
	model.NodeQueue,
	model.NodeTranscoder,
	model.NodeFanoutWorker,
	model.NodeCache,
	model.NodeSQLDB,
	model.NodeReadReplica,
	model.NodeShardRouter,
	model.NodeShardedDB,
	model.NodeObjectStorage,
	model.NodeMonitor,
}

var kindRank = func() map[model.NodeKind]int {
	m := make(map[model.NodeKind]int, len(kindOrder))
	for i, k := range kindOrder {
		m[k] = i
	}
	return m
}()

type indexedNode struct {
	node            model.BlueprintNodeSpec
	cfg             model.NodeConfig
	tier            int
	slug            string
	k8sName         string
	camelName       string
	ordinal         int
	serviceName     string
	plainLabel      string
	upstreamSlugs   []string
	downstreamSlugs []string
	configNotes     []string
}

type topologySummary struct {
	items           []indexedNode
	byKind          map[model.NodeKind][]indexedNode
	connectionCount int
	hasSources      bool
	hasBurstSource  bool
}

func (s *topologySummary) has(kind model.NodeKind) bool {
	return len(s.byKind[kind]) > 0
}

func (s *topologySummary) count(kind model.NodeKind) int {
	return len(s.byKind[kind])
}

func (s *topologySummary) first(kind model.NodeKind) (indexedNode, bool) {
	list := s.byKind[kind]
	if len(list) == 0 {
		return indexedNode{}, false
	}
	return list[0], true
}

func (s *topologySummary) maxTier(kind model.NodeKind) int {
	best := 1
	for _, item := range s.byKind[kind] {
		if item.tier > best {
			best = item.tier
		}
	}
	return best
}

// StackOptions returns all 5 IaC/code generation stack tabs for the given stack profile.
func StackOptions(profile model.StackProfileId) []model.IacStackOption {
	if !model.IsValidStackProfile(profile) {
		profile = model.StackOnoraLightsail
	}
	return []model.IacStackOption{
		{
			ID:            model.IacGoService,
			Label:         "Go 1.26 Service",
			ShortLabel:    "Go Service",
			Tagline:       "Idiomatic net/http + pgxpool + RLS + singleflight + SSE backend",
			WhatIsStack:   whatIsStackPlain,
			StackNotes:    "Generates a board-reactive Go 1.26 cmd/api/main.go reflecting your placed rate limiter, pgxpool size, Forced RLS GUC helpers, cache-aside singleflight, worker pools, SSE ResponseController deadlines, and watchdog.",
			Filename:      "cmd/api/main.go",
			Language:      model.LangGo,
			DeployCommand: "go test -race ./... && go run ./cmd/api",
		},
		{
			ID:            model.IacReactClient,
			Label:         "React 19 + TS Client",
			ShortLabel:    "React Client",
			Tagline:       "Typed fetch/Query client, stale-guard hook, and incremental SSE parser",
			WhatIsStack:   whatIsStackPlain,
			StackNotes:    "Generates src/api/onoraClient.ts mirroring Onora's Care Portal and Member App: monotonic sequence guards (useClinicalRead), TanStack Query cache-aside staleTime, AbortController cancellation, idempotent requestId retries, and parseSSEStream.",
			Filename:      "src/api/onoraClient.ts",
			Language:      model.LangTypeScript,
			DeployCommand: "pnpm typecheck && pnpm test && pnpm build",
		},
		{
			ID:            model.IacDockerCaddy,
			Label:         "Docker Compose + Caddy",
			ShortLabel:    "Docker + Caddy",
			Tagline:       "Onora Lightsail-style multi-container compose.yaml and Caddyfile",
			WhatIsStack:   whatIsStackPlain,
			StackNotes:    "Generates a portable compose.yaml and Caddyfile with TLS, zstd/gzip compression, unbuffered SSE streaming, read-only Go containers, Postgres 16 + pgvector, Valkey, queues, and tier-sized resource limits.",
			Filename:      "compose.yaml + Caddyfile",
			Language:      model.LangYAML,
			DeployCommand: "docker compose up -d --build",
		},
		{
			ID:            model.IacTerraform,
			Label:         "Terraform (HCL)",
			ShortLabel:    "Terraform",
			Tagline:       "Declarative multi-cloud .tf blueprint tailored to " + stackProfileDisplayName(profile),
			WhatIsStack:   whatIsStackPlain,
			StackNotes:    "Terraform compares declarative HCL resources against state and produces an auditable execution plan before changing real infrastructure.",
			Filename:      "main.tf",
			Language:      model.LangHCL,
			DeployCommand: "terraform init && terraform plan && terraform apply",
		},
		{
			ID:            model.IacKubernetes,
			Label:         "Kubernetes (YAML)",
			ShortLabel:    "Kubernetes",
			Tagline:       "Production Deployments, StatefulSets, HPA, Ingress, PDB, and NetworkPolicy",
			WhatIsStack:   whatIsStackPlain,
			StackNotes:    "Emits cloud-portable Kubernetes manifests with HPA autoscaling, StatefulSets for Postgres/shards, PodDisruptionBudgets for N+1 redundant tiers, and HIPAA least-privilege NetworkPolicies.",
			Filename:      "k8s-manifest.yaml",
			Language:      model.LangYAML,
			DeployCommand: "kubectl apply -f k8s-manifest.yaml",
		},
	}
}

// ProviderSummary returns descriptive provider binding metadata for a stack and profile.
func ProviderSummary(stackID model.IacStackId, profile model.StackProfileId) model.IacProviderSummary {
	if !model.IsValidStackProfile(profile) {
		profile = model.StackOnoraLightsail
	}
	stackName := stackProfileDisplayName(profile)

	switch stackID {
	case model.IacGoService:
		return model.IacProviderSummary{
			StackProfile:    profile,
			StackName:       stackName,
			ProviderLabel:   "Go 1.26.6 Standard Library + pgx/v5 + singleflight",
			WhatIsProvider:  whatIsProviderPlain,
			ProviderPackage: "net/http, pgxpool/v5, golang.org/x/sync/singleflight",
		}
	case model.IacReactClient:
		return model.IacProviderSummary{
			StackProfile:    profile,
			StackName:       stackName,
			ProviderLabel:   "React 19 + TypeScript 5.9 + Fetch / ReadableStream",
			WhatIsProvider:  whatIsProviderPlain,
			ProviderPackage: "react@19, @tanstack/react-query, WinterCG fetch",
		}
	case model.IacDockerCaddy:
		return model.IacProviderSummary{
			StackProfile:    profile,
			StackName:       stackName,
			ProviderLabel:   "Docker Compose v2 + Caddy 2 Reverse Proxy",
			WhatIsProvider:  whatIsProviderPlain,
			ProviderPackage: "caddy:2.9-alpine, postgres:16/pgvector, valkey:8",
		}
	case model.IacKubernetes:
		labels := map[model.StackProfileId][2]string{
			model.StackOnoraLightsail: {"Lightweight K8s / K3s + Caddy Ingress", "kubernetes v1.32 + caddy-ingress-controller"},
			model.StackGoReactStd:     {"Standard Kubernetes + NGINX Ingress", "kubernetes v1.32 + ingress-nginx"},
			model.StackAWS:            {"Amazon EKS + AWS Load Balancer Controller", "eks.amazonaws.com + alb.ingress.kubernetes.io"},
			model.StackGCP:            {"Google GKE + Gateway API / GCE Ingress", "container.googleapis.com + gke-l7-global-external-managed"},
			model.StackK8sOSS:         {"CNCF Kubernetes + Envoy Gateway + CloudNativePG", "gateway.networking.k8s.io + cnpg.io + nats.io"},
		}
		pair := labels[profile]
		return model.IacProviderSummary{
			StackProfile:    profile,
			StackName:       stackName,
			ProviderLabel:   pair[0],
			WhatIsProvider:  whatIsProviderPlain,
			ProviderPackage: pair[1],
		}
	case model.IacTerraform:
		fallthrough
	default:
		labels := map[model.StackProfileId][2]string{
			model.StackOnoraLightsail: {"AWS Lightsail Terraform Provider (hashicorp/aws)", "hashicorp/aws ~> 5.80 (Lightsail + Route 53 · us-east-1)"},
			model.StackGoReactStd:     {"Docker Provider (kreuzwerker/docker · Vendor-Neutral)", "kreuzwerker/docker ~> 3.0 (OCI Containers)"},
			model.StackAWS:            {"AWS Production Provider (hashicorp/aws)", "hashicorp/aws ~> 5.80 (ECS Fargate, Aurora PG, ElastiCache · us-east-1)"},
			model.StackGCP:            {"Google Cloud Provider (hashicorp/google)", "hashicorp/google ~> 6.15 (Cloud Run, AlloyDB, Memorystore · us-central1)"},
			model.StackK8sOSS:         {"Kubernetes + Helm Providers (hashicorp/kubernetes)", "hashicorp/kubernetes ~> 2.35, hashicorp/helm ~> 2.17"},
		}
		pair := labels[profile]
		return model.IacProviderSummary{
			StackProfile:    profile,
			StackName:       stackName,
			ProviderLabel:   pair[0],
			WhatIsProvider:  whatIsProviderPlain,
			ProviderPackage: pair[1],
		}
	}
}

// Generate produces live, board-reactive code for the requested stack and architecture.
func Generate(
	req model.IacGenerateRequest,
	mission MissionContext,
	stackProfiles map[model.StackProfileId]model.StackProfile,
) model.IacGenerateResponse {
	profile := req.StackProfile
	if !model.IsValidStackProfile(profile) {
		profile = model.StackOnoraLightsail
	}
	stackID := req.Stack
	if !model.IsValidIacStack(stackID) {
		stackID = model.IacGoService
	}
	if mission.ID == "" {
		mission.ID = req.MissionID
	}
	if mission.Code == "" {
		if mission.ID != "" {
			mission.Code = strings.ToUpper(mission.ID)
		} else {
			mission.Code = "STUDIO"
		}
	}
	if mission.Title == "" {
		mission.Title = "Onora Architecture Blueprint"
	}

	allStacks := StackOptions(profile)
	selected := allStacks[0]
	for _, opt := range allStacks {
		if opt.ID == stackID {
			selected = opt
			break
		}
	}
	provider := ProviderSummary(selected.ID, profile)
	if sp, ok := stackProfiles[profile]; ok && sp.Name != "" {
		provider.StackName = sp.Name
	}

	topo := indexTopology(req.Nodes, req.Edges, profile, stackProfiles)

	var code string
	switch selected.ID {
	case model.IacGoService:
		code = generateGoService(mission, profile, selected, provider, topo)
	case model.IacReactClient:
		code = generateReactClient(mission, profile, selected, provider, topo)
	case model.IacDockerCaddy:
		code = generateDockerCaddy(mission, profile, selected, provider, topo)
	case model.IacKubernetes:
		code = generateKubernetes(mission, profile, selected, provider, topo)
	case model.IacTerraform:
		fallthrough
	default:
		code = generateTerraform(mission, profile, selected, provider, topo)
	}

	return model.IacGenerateResponse{
		Result: model.GeneratedIacResult{
			Stack:           selected,
			Provider:        provider,
			ResourceCount:   len(topo.items),
			ConnectionCount: topo.connectionCount,
			Code:            code,
		},
		AllStacks: allStacks,
	}
}

func isSourceKind(kind model.NodeKind) bool {
	return kind == model.NodeInternet || kind == model.NodeCelebritySource
}

func indexTopology(
	nodes []model.BlueprintNodeSpec,
	edges []model.BlueprintEdgeSpec,
	profile model.StackProfileId,
	stackProfiles map[model.StackProfileId]model.StackProfile,
) topologySummary {
	summary := topologySummary{
		byKind:          make(map[model.NodeKind][]indexedNode),
		connectionCount: len(edges),
	}

	infraNodes := make([]model.BlueprintNodeSpec, 0, len(nodes))
	slugByID := make(map[string]string, len(nodes))

	for _, n := range nodes {
		if isSourceKind(n.Kind) {
			summary.hasSources = true
			if n.Kind == model.NodeCelebritySource {
				summary.hasBurstSource = true
				slugByID[n.ID] = "morning_moments_burst"
			} else {
				slugByID[n.ID] = "members_and_portal"
			}
			continue
		}
		if !model.IsValidNodeKind(n.Kind) {
			continue
		}
		infraNodes = append(infraNodes, n)
	}

	sort.Slice(infraNodes, func(i, j int) bool {
		ri, rj := kindRank[infraNodes[i].Kind], kindRank[infraNodes[j].Kind]
		if ri != rj {
			return ri < rj
		}
		if infraNodes[i].GridX != infraNodes[j].GridX {
			return infraNodes[i].GridX < infraNodes[j].GridX
		}
		if infraNodes[i].GridY != infraNodes[j].GridY {
			return infraNodes[i].GridY < infraNodes[j].GridY
		}
		return infraNodes[i].ID < infraNodes[j].ID
	})

	totals := make(map[model.NodeKind]int, len(infraNodes))
	for _, n := range infraNodes {
		totals[n.Kind]++
	}

	counters := make(map[model.NodeKind]int, len(totals))
	items := make([]indexedNode, 0, len(infraNodes))
	for _, n := range infraNodes {
		counters[n.Kind]++
		ord := counters[n.Kind]
		slug := string(n.Kind)
		if totals[n.Kind] > 1 {
			slug = fmt.Sprintf("%s_%d", n.Kind, ord)
		}
		slugByID[n.ID] = slug

		tier := clampTier(n.Tier)
		cfg := model.NodeConfig{}
		if n.Config != nil {
			cfg = *n.Config
		}

		item := indexedNode{
			node:        n,
			cfg:         cfg,
			tier:        tier,
			slug:        slug,
			k8sName:     strings.ReplaceAll(slug, "_", "-"),
			camelName:   toCamelCase(slug),
			ordinal:     ord,
			serviceName: serviceNameFor(n.Kind, profile, stackProfiles),
			plainLabel:  plainLabelFor(n.Kind),
			configNotes: describeNodeConfigs(n.Kind, tier, cfg),
		}
		items = append(items, item)
	}

	for i := range items {
		seenUp := make(map[string]struct{})
		seenDown := make(map[string]struct{})
		for _, e := range edges {
			if e.To == items[i].node.ID {
				if up, ok := slugByID[e.From]; ok {
					if _, dup := seenUp[up]; !dup {
						seenUp[up] = struct{}{}
						items[i].upstreamSlugs = append(items[i].upstreamSlugs, up)
					}
				}
			}
			if e.From == items[i].node.ID {
				if down, ok := slugByID[e.To]; ok {
					if _, dup := seenDown[down]; !dup {
						seenDown[down] = struct{}{}
						items[i].downstreamSlugs = append(items[i].downstreamSlugs, down)
					}
				}
			}
		}
		sort.Strings(items[i].upstreamSlugs)
		sort.Strings(items[i].downstreamSlugs)
		summary.byKind[items[i].node.Kind] = append(summary.byKind[items[i].node.Kind], items[i])
	}

	summary.items = items
	return summary
}

func clampTier(tier int) int {
	if tier < 1 {
		return 1
	}
	if tier > 3 {
		return 3
	}
	return tier
}

func toCamelCase(slug string) string {
	parts := strings.Split(slug, "_")
	if len(parts) == 0 {
		return slug
	}
	var b strings.Builder
	b.WriteString(parts[0])
	for _, p := range parts[1:] {
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}

func formatWiring(item indexedNode) string {
	var parts []string
	if len(item.upstreamSlugs) > 0 {
		parts = append(parts, fmt.Sprintf("receives from [%s]", strings.Join(item.upstreamSlugs, ", ")))
	}
	if len(item.downstreamSlugs) > 0 {
		parts = append(parts, fmt.Sprintf("sends to [%s]", strings.Join(item.downstreamSlugs, ", ")))
	}
	if len(parts) == 0 {
		return "not wired yet"
	}
	return strings.Join(parts, " -> ")
}

func effectiveRateLimitRps(cfg model.NodeConfig) int {
	if cfg.RateLimitRps >= 200 && cfg.RateLimitRps <= 2000 {
		return cfg.RateLimitRps
	}
	if cfg.RateLimitRps > 2000 {
		return 2000
	}
	if cfg.RateLimitRps > 0 {
		return 200
	}
	return 900
}

func effectiveShardCount(cfg model.NodeConfig) int {
	if cfg.ShardCount >= 2 && cfg.ShardCount <= 16 {
		return cfg.ShardCount
	}
	if cfg.ShardCount > 16 {
		return 16
	}
	if cfg.ShardCount > 0 {
		return 2
	}
	return 4
}

func effectiveChunkFactor(cfg model.NodeConfig) int {
	if cfg.ChunkFactor >= 2 && cfg.ChunkFactor <= 6 {
		return cfg.ChunkFactor
	}
	if cfg.ChunkFactor > 6 {
		return 6
	}
	if cfg.ChunkFactor > 0 {
		return 2
	}
	return 4
}

func effectiveDBPoolSize(kind model.NodeKind, cfg model.NodeConfig) int {
	if kind == model.NodeAppServer {
		if cfg.DBPoolSize <= 0 {
			return 25
		}
		if cfg.DBPoolSize > 100 {
			return 100
		}
		return cfg.DBPoolSize
	}
	if cfg.DBPoolSize <= 0 {
		return 100
	}
	if cfg.DBPoolSize < 10 {
		return 10
	}
	if cfg.DBPoolSize > 500 {
		return 500
	}
	return cfg.DBPoolSize
}

func defaultStr(val, fallback string) string {
	if strings.TrimSpace(val) == "" {
		return fallback
	}
	return val
}

func describeNodeConfigs(kind model.NodeKind, tier int, cfg model.NodeConfig) []string {
	notes := []string{fmt.Sprintf("Tier Lv %d", tier)}
	switch kind {
	case model.NodeGateway:
		mode := defaultStr(cfg.GatewayMode, "token-bucket")
		notes = append(notes, fmt.Sprintf("Limiter: %s (%d req/s)", mode, effectiveRateLimitRps(cfg)))
	case model.NodeLoadBalancer:
		mode := defaultStr(cfg.LBMode, "l7-application")
		if mode == "l4-network" {
			notes = append(notes, "Layer: L4 Network (TCP)")
		} else {
			notes = append(notes, "Layer: L7 Application (HTTP/TLS)")
		}
	case model.NodeAppServer:
		mode := defaultStr(cfg.ComputeMode, "containers")
		notes = append(notes, fmt.Sprintf("Runtime: %s", mode))
		notes = append(notes, fmt.Sprintf("pgxpool MaxConns: %d", effectiveDBPoolSize(kind, cfg)))
	case model.NodeChunker:
		mode := defaultStr(cfg.ChunkMode, "multipart-tus")
		notes = append(notes, fmt.Sprintf("Split: %s (%dx chunks)", mode, effectiveChunkFactor(cfg)))
	case model.NodeQueue:
		mode := defaultStr(cfg.QueueMode, "task-queue")
		if mode == "event-log" {
			notes = append(notes, "Broker: Replayable Event Log")
		} else {
			notes = append(notes, "Broker: Durable Job Queue")
		}
	case model.NodeCache:
		notes = append(notes, fmt.Sprintf("Pattern: %s", defaultStr(cfg.CacheStrategy, "cache-aside")))
	case model.NodeSQLDB:
		engine := defaultStr(cfg.StorageEngine, "b-tree")
		rep := defaultStr(cfg.ReplicationMode, "async")
		notes = append(notes, fmt.Sprintf("Engine: %s", engine))
		notes = append(notes, fmt.Sprintf("Replication: %s", rep))
		notes = append(notes, fmt.Sprintf("Max Connections: %d", effectiveDBPoolSize(kind, cfg)))
	case model.NodeReadReplica:
		notes = append(notes, fmt.Sprintf("Max Connections: %d", effectiveDBPoolSize(kind, cfg)))
	case model.NodeShardRouter:
		mode := defaultStr(cfg.ShardRouterMode, "proxy-router")
		notes = append(notes, fmt.Sprintf("Routing: %s", mode))
	case model.NodeShardedDB:
		engine := defaultStr(cfg.StorageEngine, "lsm-tree")
		mode := defaultStr(cfg.ShardMode, "consistent-hash")
		notes = append(notes, fmt.Sprintf("Engine: %s", engine))
		notes = append(notes, fmt.Sprintf("Partitioning: %s (%d shards)", mode, effectiveShardCount(cfg)))
		notes = append(notes, fmt.Sprintf("Pool/Shard: %d", effectiveDBPoolSize(kind, cfg)))
	}
	return notes
}

func stackProfileDisplayName(profile model.StackProfileId) string {
	switch profile {
	case model.StackOnoraLightsail:
		return "Onora Real Stack (Lightsail)"
	case model.StackGoReactStd:
		return "Standard Go + React"
	case model.StackAWS:
		return "AWS Production"
	case model.StackGCP:
		return "GCP Production"
	case model.StackK8sOSS:
		return "Kubernetes OSS"
	default:
		return "Onora Real Stack (Lightsail)"
	}
}

func plainLabelFor(kind model.NodeKind) string {
	switch kind {
	case model.NodeInternet:
		return "Members & Care Portal"
	case model.NodeCelebritySource:
		return "6 AM Moments Burst"
	case model.NodeDNS:
		return "Clinic DNS"
	case model.NodeCDN:
		return "Edge CDN (SPA & PDFs)"
	case model.NodeGateway:
		return "Auth Gateway & PHI Shield"
	case model.NodeLoadBalancer:
		return "Reverse Proxy & LB"
	case model.NodeAppServer:
		return "Go API Service"
	case model.NodeWSGateway:
		return "Ask Onora SSE & Guardrails"
	case model.NodeChunker:
		return "Ingestion Splitter"
	case model.NodeTranscoder:
		return "Vitality & Lab Worker"
	case model.NodeFanoutWorker:
		return "HITL & Moments Worker"
	case model.NodeQueue:
		return "Durable Job Queue"
	case model.NodeCache:
		return "Valkey / Redis Cache"
	case model.NodeSQLDB:
		return "PostgreSQL 16 (RLS)"
	case model.NodeReadReplica:
		return "Postgres Read Replica"
	case model.NodeShardRouter:
		return "Shard Proxy / Citus"
	case model.NodeShardedDB:
		return "Partitioned Telemetry DB"
	case model.NodeObjectStorage:
		return "Object Store (PDFs & Labs)"
	case model.NodeMonitor:
		return "Watchdog & Telemetry"
	default:
		return string(kind)
	}
}

func serviceNameFor(
	kind model.NodeKind,
	profile model.StackProfileId,
	stackProfiles map[model.StackProfileId]model.StackProfile,
) string {
	if sp, ok := stackProfiles[profile]; ok {
		if svc, ok2 := sp.Services[kind]; ok2 && svc.ServiceName != "" {
			return svc.ServiceName
		}
	}
	fallback := map[model.StackProfileId]map[model.NodeKind]string{
		model.StackOnoraLightsail: {
			model.NodeDNS:           "Route 53 Clinic DNS",
			model.NodeCDN:           "Lightsail Distribution CDN",
			model.NodeGateway:       "Clerk JWKS + AST Shield",
			model.NodeLoadBalancer:  "Caddy 2 Reverse Proxy",
			model.NodeAppServer:     "Go services/api (Lightsail)",
			model.NodeWSGateway:     "Go services/ai (SSE + Guardrails)",
			model.NodeChunker:       "Go Multipart Lab Splitter",
			model.NodeTranscoder:    "Go vitality.Recompute Worker",
			model.NodeFanoutWorker:  "Go HITL Moments Worker",
			model.NodeQueue:         "Postgres/NATS Job Queue",
			model.NodeCache:         "Valkey 8 Cache",
			model.NodeSQLDB:         "Lightsail PostgreSQL 16 + pgvector",
			model.NodeReadReplica:   "Lightsail PG Read Replica",
			model.NodeShardRouter:   "Citus / PgBouncer Router",
			model.NodeShardedDB:     "Partitioned Telemetry PG",
			model.NodeObjectStorage: "Lightsail Object Bucket",
			model.NodeMonitor:       "notify.Watchdog + CloudWatch",
		},
		model.StackGoReactStd: {
			model.NodeDNS:           "CoreDNS",
			model.NodeCDN:           "Varnish / Cloud Edge",
			model.NodeGateway:       "Go Auth & Rate-Limit Middleware",
			model.NodeLoadBalancer:  "Caddy / Envoy Proxy",
			model.NodeAppServer:     "Go 1.26 net/http API",
			model.NodeWSGateway:     "Go 1.26 SSE Stream Gateway",
			model.NodeChunker:       "tusd / Go Chunk Ingest",
			model.NodeTranscoder:    "Go Bounded Worker Pool",
			model.NodeFanoutWorker:  "Go Fan-Out Worker",
			model.NodeQueue:         "NATS JetStream",
			model.NodeCache:         "Valkey 8",
			model.NodeSQLDB:         "PostgreSQL 16 (Forced RLS)",
			model.NodeReadReplica:   "PostgreSQL 16 Replica",
			model.NodeShardRouter:   "Citus Coordinator",
			model.NodeShardedDB:     "Citus Sharded Postgres",
			model.NodeObjectStorage: "MinIO S3-Compatible Store",
			model.NodeMonitor:       "Prometheus + Go Watchdog",
		},
		model.StackAWS: {
			model.NodeDNS:           "Amazon Route 53",
			model.NodeCDN:           "Amazon CloudFront",
			model.NodeGateway:       "API Gateway + AWS WAFv2",
			model.NodeLoadBalancer:  "AWS ALB / NLB",
			model.NodeAppServer:     "Amazon ECS Fargate (Go)",
			model.NodeWSGateway:     "ECS Fargate SSE Gateway",
			model.NodeChunker:       "AWS Lambda Multipart Ingest",
			model.NodeTranscoder:    "ECS Fargate Vitality Workers",
			model.NodeFanoutWorker:  "ECS Fargate HITL Workers",
			model.NodeQueue:         "Amazon SQS FIFO / MSK",
			model.NodeCache:         "ElastiCache for Valkey",
			model.NodeSQLDB:         "Amazon Aurora PostgreSQL 16",
			model.NodeReadReplica:   "Aurora Read Replica",
			model.NodeShardRouter:   "RDS Proxy / Citus Router",
			model.NodeShardedDB:     "Aurora Shards / DynamoDB",
			model.NodeObjectStorage: "Amazon S3 (KMS Encrypted)",
			model.NodeMonitor:       "CloudWatch + Watchdog",
		},
		model.StackGCP: {
			model.NodeDNS:           "Google Cloud DNS",
			model.NodeCDN:           "Google Cloud CDN",
			model.NodeGateway:       "Cloud Armor + API Gateway",
			model.NodeLoadBalancer:  "Cloud Load Balancing",
			model.NodeAppServer:     "Google Cloud Run (Go)",
			model.NodeWSGateway:     "Cloud Run SSE Service",
			model.NodeChunker:       "Cloud Run Ingest Splitter",
			model.NodeTranscoder:    "Cloud Run Worker Pool",
			model.NodeFanoutWorker:  "Cloud Run HITL Worker",
			model.NodeQueue:         "Google Cloud Pub/Sub",
			model.NodeCache:         "Memorystore for Valkey",
			model.NodeSQLDB:         "AlloyDB for PostgreSQL",
			model.NodeReadReplica:   "AlloyDB Read Pool",
			model.NodeShardRouter:   "Cloud Run Shard Router",
			model.NodeShardedDB:     "Cloud Spanner",
			model.NodeObjectStorage: "Google Cloud Storage",
			model.NodeMonitor:       "Cloud Observability",
		},
		model.StackK8sOSS: {
			model.NodeDNS:           "CoreDNS",
			model.NodeCDN:           "Envoy Edge Cache",
			model.NodeGateway:       "Envoy Gateway + RateLimit",
			model.NodeLoadBalancer:  "Envoy Gateway L7/L4",
			model.NodeAppServer:     "Go HPA Deployment",
			model.NodeWSGateway:     "Go SSE HPA Deployment",
			model.NodeChunker:       "Go Splitter Deployment",
			model.NodeTranscoder:    "Go Worker Deployment",
			model.NodeFanoutWorker:  "Go Fan-Out Deployment",
			model.NodeQueue:         "NATS JetStream StatefulSet",
			model.NodeCache:         "Valkey Sentinel Cluster",
			model.NodeSQLDB:         "CloudNativePG (PostgreSQL 16)",
			model.NodeReadReplica:   "CloudNativePG Read Replica",
			model.NodeShardRouter:   "Citus Coordinator Pod",
			model.NodeShardedDB:     "Citus Worker StatefulSet",
			model.NodeObjectStorage: "MinIO Operator Tenant",
			model.NodeMonitor:       "Prometheus + Watchdog",
		},
	}
	if byKind, ok := fallback[profile]; ok {
		if name, ok2 := byKind[kind]; ok2 {
			return name
		}
	}
	return plainLabelFor(kind)
}
