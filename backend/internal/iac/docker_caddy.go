package iac

import (
	"fmt"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func tierDockerLimits(tier int) (cpu string, mem string) {
	switch tier {
	case 3:
		return "2.0", "2G"
	case 2:
		return "1.0", "1G"
	default:
		return "0.5", "512M"
	}
}

func dockerImageForNode(item indexedNode) string {
	switch item.node.Kind {
	case model.NodeDNS:
		return "coredns/coredns:1.12"
	case model.NodeCDN:
		return "varnish:7.6-alpine"
	case model.NodeGateway:
		return "caddy:2.9-alpine"
	case model.NodeLoadBalancer:
		return "caddy:2.9-alpine"
	case model.NodeAppServer:
		return "ghcr.io/onora-app/api:latest"
	case model.NodeWSGateway:
		return "ghcr.io/onora-app/ai:latest"
	case model.NodeChunker:
		return "ghcr.io/onora-app/ingest-splitter:latest"
	case model.NodeTranscoder:
		return "ghcr.io/onora-app/vitality-worker:latest"
	case model.NodeFanoutWorker:
		return "ghcr.io/onora-app/hitl-worker:latest"
	case model.NodeQueue:
		if defaultStr(item.cfg.QueueMode, "task-queue") == "event-log" {
			return "apache/kafka:3.9"
		}
		return "nats:2.10-alpine"
	case model.NodeCache:
		return "valkey/valkey:8-alpine"
	case model.NodeSQLDB, model.NodeReadReplica:
		return "pgvector/pgvector:pg16"
	case model.NodeShardRouter:
		return "citusdata/citus:12.1-alpine"
	case model.NodeShardedDB:
		return "citusdata/citus:12.1-alpine"
	case model.NodeObjectStorage:
		return "minio/minio:latest"
	case model.NodeMonitor:
		return "prom/prometheus:v3.2"
	default:
		return "golang:1.26-alpine"
	}
}

func generateDockerCaddy(
	mission MissionContext,
	profile model.StackProfileId,
	stack model.IacStackOption,
	provider model.IacProviderSummary,
	topo topologySummary,
) string {
	var b strings.Builder

	fmt.Fprintf(&b, "# ============================================================================\n")
	fmt.Fprintf(&b, "# STACK: %s (%s)\n", stack.Label, stack.Filename)
	fmt.Fprintf(&b, "# Lesson: %s · %s | Profile: %s\n", mission.Code, mission.Title, provider.StackName)
	fmt.Fprintf(&b, "# Modeled on Onora's real Lightsail compose.yaml + Caddyfile.template\n")
	fmt.Fprintf(&b, "# Components: %d · Connections: %d\n", len(topo.items), topo.connectionCount)
	fmt.Fprintf(&b, "# ============================================================================\n\n")

	b.WriteString("# --- FILE: compose.yaml ---\n")
	b.WriteString("name: onora-clinic-stack\n\n")
	b.WriteString("services:\n")

	if len(topo.items) == 0 {
		b.WriteString("  # Place components on the board to emit live Docker Compose services.\n\n")
	} else {
		// Always emit Caddy edge if load_balancer or gateway isn't explicitly emitted as caddy
		hasEdgeProxy := topo.has(model.NodeLoadBalancer) || topo.has(model.NodeGateway)
		if !hasEdgeProxy {
			b.WriteString("  caddy_edge:\n")
			b.WriteString("    image: caddy:2.9-alpine\n")
			b.WriteString("    restart: unless-stopped\n")
			b.WriteString("    ports:\n")
			b.WriteString("      - \"80:80\"\n")
			b.WriteString("      - \"443:443\"\n")
			b.WriteString("    volumes:\n")
			b.WriteString("      - ./Caddyfile:/etc/caddy/Caddyfile:ro\n")
			b.WriteString("    networks: [onora_net]\n\n")
		}

		for _, item := range topo.items {
			cpu, mem := tierDockerLimits(item.tier)
			fmt.Fprintf(&b, "  # %s (%s) · %s\n", item.plainLabel, item.serviceName, strings.Join(item.configNotes, " | "))
			fmt.Fprintf(&b, "  # Wiring: %s\n", formatWiring(item))
			fmt.Fprintf(&b, "  %s:\n", item.slug)
			fmt.Fprintf(&b, "    image: %s\n", dockerImageForNode(item))
			b.WriteString("    restart: unless-stopped\n")

			// Hardening for stateless Go compute services (matching Onora Lightsail)
			switch item.node.Kind {
			case model.NodeAppServer, model.NodeWSGateway, model.NodeChunker, model.NodeTranscoder, model.NodeFanoutWorker:
				b.WriteString("    read_only: true\n")
				b.WriteString("    tmpfs: [/tmp]\n")
			case model.NodeLoadBalancer, model.NodeGateway:
				b.WriteString("    ports:\n")
				if item.ordinal == 1 {
					b.WriteString("      - \"80:80\"\n")
					b.WriteString("      - \"443:443\"\n")
				}
				b.WriteString("    volumes:\n")
				b.WriteString("      - ./Caddyfile:/etc/caddy/Caddyfile:ro\n")
			}

			// Environment variables reflecting exact configured knobs
			envLines := dockerEnvForNode(item, profile)
			if len(envLines) > 0 {
				b.WriteString("    environment:\n")
				for _, line := range envLines {
					fmt.Fprintf(&b, "      %s\n", line)
				}
			}

			if len(item.downstreamSlugs) > 0 {
				b.WriteString("    depends_on:\n")
				for _, dep := range item.downstreamSlugs {
					fmt.Fprintf(&b, "      - %s\n", dep)
				}
			}

			b.WriteString("    deploy:\n")
			b.WriteString("      resources:\n")
			b.WriteString("        limits:\n")
			fmt.Fprintf(&b, "          cpus: %q\n", cpu)
			fmt.Fprintf(&b, "          memory: %s\n", mem)
			b.WriteString("    networks: [onora_net]\n\n")
		}
	}

	b.WriteString("networks:\n")
	b.WriteString("  onora_net:\n")
	b.WriteString("    driver: bridge\n\n")

	// Companion Caddyfile
	b.WriteString("# --- FILE: Caddyfile ---\n")
	b.WriteString("# {\n")
	b.WriteString("#   email ops@onora.example\n")
	b.WriteString("# }\n")
	b.WriteString("# clinic.onora.example {\n")
	b.WriteString("#   encode zstd gzip\n")
	b.WriteString("#   header {\n")
	b.WriteString("#     Strict-Transport-Security \"max-age=31536000; includeSubDomains\"\n")
	b.WriteString("#     X-Content-Type-Options \"nosniff\"\n")
	b.WriteString("#     Referrer-Policy \"strict-origin-when-cross-origin\"\n")
	b.WriteString("#   }\n")

	if gw, ok := topo.first(model.NodeGateway); ok {
		fmt.Fprintf(&b, "#   # Auth Gateway & PHI Shield (%s · %d req/s cap)\n",
			defaultStr(gw.cfg.GatewayMode, "token-bucket"), effectiveRateLimitRps(gw.cfg))
		fmt.Fprintf(&b, "#   request_body { max_size 256KB }\n")
	}

	appUpstreams := make([]string, 0)
	for _, app := range topo.byKind[model.NodeAppServer] {
		appUpstreams = append(appUpstreams, app.slug+":8080")
	}
	if len(appUpstreams) == 0 {
		appUpstreams = append(appUpstreams, "app_server:8080")
	}
	fmt.Fprintf(&b, "#   handle_path /api/* {\n")
	fmt.Fprintf(&b, "#     reverse_proxy %s {\n", strings.Join(appUpstreams, " "))
	b.WriteString("#       lb_policy least_conn\n")
	b.WriteString("#       health_uri /healthz\n")
	b.WriteString("#     }\n")
	b.WriteString("#   }\n")

	if topo.has(model.NodeWSGateway) {
		sseUpstreams := make([]string, 0)
		for _, ws := range topo.byKind[model.NodeWSGateway] {
			sseUpstreams = append(sseUpstreams, ws.slug+":8090")
		}
		b.WriteString("#   handle_path /ai/* {\n")
		fmt.Fprintf(&b, "#     reverse_proxy %s {\n", strings.Join(sseUpstreams, " "))
		b.WriteString("#       flush_interval -1 # Unbuffered Ask Onora SSE token streaming\n")
		b.WriteString("#     }\n")
		b.WriteString("#   }\n")
	}

	if topo.has(model.NodeCDN) {
		b.WriteString("#   handle /assets/* {\n")
		b.WriteString("#     header Cache-Control \"public, max-age=31536000, immutable\"\n")
		b.WriteString("#     file_server\n")
		b.WriteString("#   }\n")
	}

	b.WriteString("#   handle {\n")
	b.WriteString("#     root * /srv/staff-web/dist\n")
	b.WriteString("#     try_files {path} /index.html\n")
	b.WriteString("#     file_server\n")
	b.WriteString("#   }\n")
	b.WriteString("# }\n\n")
	fmt.Fprintf(&b, "# Deploy workflow: %s\n", stack.DeployCommand)
	return b.String()
}

func dockerEnvForNode(item indexedNode, profile model.StackProfileId) []string {
	var env []string
	switch item.node.Kind {
	case model.NodeGateway:
		env = append(env,
			fmt.Sprintf("GATEWAY_MODE: %q", defaultStr(item.cfg.GatewayMode, "token-bucket")),
			fmt.Sprintf("RATE_LIMIT_RPS: %q", fmt.Sprintf("%d", effectiveRateLimitRps(item.cfg))),
		)
	case model.NodeLoadBalancer:
		env = append(env, fmt.Sprintf("LB_MODE: %q", defaultStr(item.cfg.LBMode, "l7-application")))
	case model.NodeAppServer:
		env = append(env,
			fmt.Sprintf("ONORA_PROFILE: %q", profile),
			fmt.Sprintf("COMPUTE_MODE: %q", defaultStr(item.cfg.ComputeMode, "containers")),
			fmt.Sprintf("DB_POOL_SIZE: %q", fmt.Sprintf("%d", effectiveDBPoolSize(item.node.Kind, item.cfg))),
			`PG_ROLE: "onora_app"`,
		)
	case model.NodeWSGateway:
		env = append(env,
			`SSE_WRITE_DEADLINE: "10s"`,
			`GUARDRAIL_TIERS: "rules,haiku,opus"`,
		)
	case model.NodeChunker:
		env = append(env,
			fmt.Sprintf("CHUNK_MODE: %q", defaultStr(item.cfg.ChunkMode, "multipart-tus")),
			fmt.Sprintf("CHUNK_FACTOR: %q", fmt.Sprintf("%d", effectiveChunkFactor(item.cfg))),
		)
	case model.NodeQueue:
		env = append(env, fmt.Sprintf("QUEUE_MODE: %q", defaultStr(item.cfg.QueueMode, "task-queue")))
	case model.NodeCache:
		env = append(env, fmt.Sprintf("CACHE_STRATEGY: %q", defaultStr(item.cfg.CacheStrategy, "cache-aside")))
	case model.NodeSQLDB:
		env = append(env,
			`POSTGRES_DB: "onora_clinic"`,
			`POSTGRES_USER: "onora_app"`,
			fmt.Sprintf("POSTGRES_MAX_CONNECTIONS: %q", fmt.Sprintf("%d", effectiveDBPoolSize(item.node.Kind, item.cfg))),
			fmt.Sprintf("STORAGE_ENGINE: %q", defaultStr(item.cfg.StorageEngine, "b-tree")),
			fmt.Sprintf("REPLICATION_MODE: %q", defaultStr(item.cfg.ReplicationMode, "async")),
		)
	case model.NodeReadReplica:
		env = append(env,
			`POSTGRES_ROLE: "replica"`,
			fmt.Sprintf("POSTGRES_MAX_CONNECTIONS: %q", fmt.Sprintf("%d", effectiveDBPoolSize(item.node.Kind, item.cfg))),
		)
	case model.NodeShardRouter:
		env = append(env, fmt.Sprintf("SHARD_ROUTER_MODE: %q", defaultStr(item.cfg.ShardRouterMode, "proxy-router")))
	case model.NodeShardedDB:
		env = append(env,
			fmt.Sprintf("SHARD_COUNT: %q", fmt.Sprintf("%d", effectiveShardCount(item.cfg))),
			fmt.Sprintf("SHARD_MODE: %q", defaultStr(item.cfg.ShardMode, "consistent-hash")),
			fmt.Sprintf("STORAGE_ENGINE: %q", defaultStr(item.cfg.StorageEngine, "lsm-tree")),
			fmt.Sprintf("DB_POOL_SIZE: %q", fmt.Sprintf("%d", effectiveDBPoolSize(item.node.Kind, item.cfg))),
		)
	}
	return env
}
