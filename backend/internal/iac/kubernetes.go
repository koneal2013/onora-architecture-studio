package iac

import (
	"fmt"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func ingressClassForProfile(profile model.StackProfileId) string {
	switch profile {
	case model.StackAWS:
		return "alb"
	case model.StackGCP:
		return "gce"
	case model.StackK8sOSS:
		return "envoy-gateway"
	case model.StackOnoraLightsail:
		return "caddy"
	default:
		return "nginx"
	}
}

func isStatefulKind(kind model.NodeKind) bool {
	switch kind {
	case model.NodeSQLDB, model.NodeReadReplica, model.NodeShardedDB, model.NodeCache, model.NodeQueue, model.NodeObjectStorage:
		return true
	default:
		return false
	}
}

func supportsHPA(kind model.NodeKind) bool {
	switch kind {
	case model.NodeAppServer, model.NodeWSGateway, model.NodeTranscoder, model.NodeFanoutWorker, model.NodeChunker:
		return true
	default:
		return false
	}
}

func servicePortForKind(kind model.NodeKind) int {
	switch kind {
	case model.NodeSQLDB, model.NodeReadReplica, model.NodeShardedDB, model.NodeShardRouter:
		return 5432
	case model.NodeCache:
		return 6379
	case model.NodeQueue:
		return 4222
	case model.NodeWSGateway:
		return 8090
	case model.NodeObjectStorage:
		return 9000
	case model.NodeMonitor:
		return 9090
	case model.NodeDNS:
		return 53
	default:
		return 8080
	}
}

func generateKubernetes(
	mission MissionContext,
	profile model.StackProfileId,
	stack model.IacStackOption,
	provider model.IacProviderSummary,
	topo topologySummary,
) string {
	var b strings.Builder
	ingressClass := ingressClassForProfile(profile)

	fmt.Fprintf(&b, "# ============================================================================\n")
	fmt.Fprintf(&b, "# STACK: %s (%s)\n", stack.Label, stack.Filename)
	fmt.Fprintf(&b, "# Lesson: %s · %s | Profile: %s\n", mission.Code, mission.Title, provider.StackName)
	fmt.Fprintf(&b, "# Cluster Binding: %s (%s)\n", provider.ProviderLabel, provider.ProviderPackage)
	fmt.Fprintf(&b, "# Components: %d · Connections: %d\n", len(topo.items), topo.connectionCount)
	fmt.Fprintf(&b, "# ============================================================================\n\n")

	// Namespace
	b.WriteString("apiVersion: v1\n")
	b.WriteString("kind: Namespace\n")
	b.WriteString("metadata:\n")
	b.WriteString("  name: onora-clinic\n")
	b.WriteString("  labels:\n")
	fmt.Fprintf(&b, "    onora.health/stack-profile: %q\n", profile)
	fmt.Fprintf(&b, "    onora.health/ingress-class: %q\n", ingressClass)
	b.WriteString("    pod-security.kubernetes.io/enforce: restricted\n")

	if len(topo.items) == 0 {
		b.WriteString("\n# Place components on the board to emit Kubernetes Deployments, StatefulSets, HPAs, PDBs, and NetworkPolicies.\n")
		fmt.Fprintf(&b, "# Deploy workflow: %s\n", stack.DeployCommand)
		return b.String()
	}

	// ConfigMap capturing board knobs
	b.WriteString("---\n")
	b.WriteString("apiVersion: v1\n")
	b.WriteString("kind: ConfigMap\n")
	b.WriteString("metadata:\n")
	b.WriteString("  name: onora-runtime-config\n")
	b.WriteString("  namespace: onora-clinic\n")
	b.WriteString("data:\n")
	fmt.Fprintf(&b, "  STACK_PROFILE: %q\n", profile)
	if app, ok := topo.first(model.NodeAppServer); ok {
		fmt.Fprintf(&b, "  DB_POOL_SIZE: %q\n", fmt.Sprintf("%d", effectiveDBPoolSize(model.NodeAppServer, app.cfg)))
	}
	if gw, ok := topo.first(model.NodeGateway); ok {
		fmt.Fprintf(&b, "  RATE_LIMIT_RPS: %q\n", fmt.Sprintf("%d", effectiveRateLimitRps(gw.cfg)))
		fmt.Fprintf(&b, "  GATEWAY_MODE: %q\n", defaultStr(gw.cfg.GatewayMode, "token-bucket"))
	}
	if sh, ok := topo.first(model.NodeShardedDB); ok {
		fmt.Fprintf(&b, "  SHARD_COUNT: %q\n", fmt.Sprintf("%d", effectiveShardCount(sh.cfg)))
		fmt.Fprintf(&b, "  SHARD_MODE: %q\n", defaultStr(sh.cfg.ShardMode, "consistent-hash"))
	}
	if ch, ok := topo.first(model.NodeChunker); ok {
		fmt.Fprintf(&b, "  CHUNK_FACTOR: %q\n", fmt.Sprintf("%d", effectiveChunkFactor(ch.cfg)))
	}
	if db, ok := topo.first(model.NodeSQLDB); ok {
		fmt.Fprintf(&b, "  STORAGE_ENGINE: %q\n", defaultStr(db.cfg.StorageEngine, "b-tree"))
		fmt.Fprintf(&b, "  REPLICATION_MODE: %q\n", defaultStr(db.cfg.ReplicationMode, "async"))
	}
	if c, ok := topo.first(model.NodeCache); ok {
		fmt.Fprintf(&b, "  CACHE_STRATEGY: %q\n", defaultStr(c.cfg.CacheStrategy, "cache-aside"))
	}

	// Emit workloads + Services + HPAs + PDBs
	emittedPDBKinds := make(map[model.NodeKind]bool)
	hasDataTier := false

	for _, item := range topo.items {
		stateful := isStatefulKind(item.node.Kind)
		if stateful {
			hasDataTier = true
		}
		port := servicePortForKind(item.node.Kind)
		replicas := item.tier
		if item.node.Kind == model.NodeShardedDB {
			replicas = effectiveShardCount(item.cfg)
		}

		b.WriteString("---\n")
		fmt.Fprintf(&b, "# %s (%s) · %s\n", item.plainLabel, item.serviceName, strings.Join(item.configNotes, " | "))
		fmt.Fprintf(&b, "# Wiring: %s\n", formatWiring(item))
		b.WriteString("apiVersion: apps/v1\n")
		if stateful {
			b.WriteString("kind: StatefulSet\n")
		} else {
			b.WriteString("kind: Deployment\n")
		}
		b.WriteString("metadata:\n")
		fmt.Fprintf(&b, "  name: %s\n", item.k8sName)
		b.WriteString("  namespace: onora-clinic\n")
		b.WriteString("  labels:\n")
		fmt.Fprintf(&b, "    app.kubernetes.io/name: %s\n", item.k8sName)
		fmt.Fprintf(&b, "    onora.health/tier: %q\n", string(item.node.Kind))
		b.WriteString("spec:\n")
		if stateful {
			fmt.Fprintf(&b, "  serviceName: %s\n", item.k8sName)
		}
		fmt.Fprintf(&b, "  replicas: %d\n", replicas)
		b.WriteString("  selector:\n")
		fmt.Fprintf(&b, "    matchLabels: { app: %s }\n", item.k8sName)
		b.WriteString("  template:\n")
		b.WriteString("    metadata:\n")
		b.WriteString("      labels:\n")
		fmt.Fprintf(&b, "        app: %s\n", item.k8sName)
		fmt.Fprintf(&b, "        onora.health/tier: %q\n", string(item.node.Kind))
		b.WriteString("    spec:\n")
		b.WriteString("      securityContext:\n")
		b.WriteString("        runAsNonRoot: true\n")
		b.WriteString("        seccompProfile: { type: RuntimeDefault }\n")
		b.WriteString("      containers:\n")
		fmt.Fprintf(&b, "        - name: %s\n", item.k8sName)
		fmt.Fprintf(&b, "          image: %s\n", dockerImageForNode(item))
		b.WriteString("          ports:\n")
		fmt.Fprintf(&b, "            - containerPort: %d\n", port)
		b.WriteString("          envFrom:\n")
		b.WriteString("            - configMapRef: { name: onora-runtime-config }\n")
		if !stateful {
			b.WriteString("          securityContext:\n")
			b.WriteString("            readOnlyRootFilesystem: true\n")
			b.WriteString("            allowPrivilegeEscalation: false\n")
			b.WriteString("          readinessProbe:\n")
			fmt.Fprintf(&b, "            httpGet: { path: /healthz, port: %d }\n", port)
			b.WriteString("            initialDelaySeconds: 5\n")
			b.WriteString("            periodSeconds: 10\n")
		}
		b.WriteString("          resources:\n")
		fmt.Fprintf(&b, "            requests: { cpu: %q, memory: %q }\n", fmt.Sprintf("%dm", item.tier*250), fmt.Sprintf("%dMi", item.tier*512))
		fmt.Fprintf(&b, "            limits: { cpu: %q, memory: %q }\n", fmt.Sprintf("%dm", item.tier*500), fmt.Sprintf("%dMi", item.tier*1024))
		if stateful {
			b.WriteString("  volumeClaimTemplates:\n")
			b.WriteString("    - metadata: { name: data }\n")
			b.WriteString("      spec:\n")
			b.WriteString("        accessModes: [ReadWriteOnce]\n")
			fmt.Fprintf(&b, "        resources: { requests: { storage: %q } }\n", fmt.Sprintf("%dGi", item.tier*50))
		}

		// Service
		b.WriteString("---\n")
		b.WriteString("apiVersion: v1\n")
		b.WriteString("kind: Service\n")
		b.WriteString("metadata:\n")
		fmt.Fprintf(&b, "  name: %s\n", item.k8sName)
		b.WriteString("  namespace: onora-clinic\n")
		b.WriteString("spec:\n")
		if stateful {
			b.WriteString("  clusterIP: None\n")
		}
		fmt.Fprintf(&b, "  selector: { app: %s }\n", item.k8sName)
		b.WriteString("  ports:\n")
		fmt.Fprintf(&b, "    - port: %d\n", port)
		fmt.Fprintf(&b, "      targetPort: %d\n", port)

		// HPA for scalable compute tiers
		if supportsHPA(item.node.Kind) {
			b.WriteString("---\n")
			b.WriteString("apiVersion: autoscaling/v2\n")
			b.WriteString("kind: HorizontalPodAutoscaler\n")
			b.WriteString("metadata:\n")
			fmt.Fprintf(&b, "  name: %s-hpa\n", item.k8sName)
			b.WriteString("  namespace: onora-clinic\n")
			b.WriteString("spec:\n")
			b.WriteString("  scaleTargetRef:\n")
			b.WriteString("    apiVersion: apps/v1\n")
			b.WriteString("    kind: Deployment\n")
			fmt.Fprintf(&b, "    name: %s\n", item.k8sName)
			fmt.Fprintf(&b, "  minReplicas: %d\n", maxInt(1, replicas))
			fmt.Fprintf(&b, "  maxReplicas: %d\n", maxInt(4, replicas*3))
			b.WriteString("  metrics:\n")
			b.WriteString("    - type: Resource\n")
			b.WriteString("      resource:\n")
			b.WriteString("        name: cpu\n")
			b.WriteString("        target: { type: Utilization, averageUtilization: 70 }\n")
		}

		// PodDisruptionBudget when N+1 redundant (either multiple nodes of this kind OR replicas >= 2)
		if (topo.count(item.node.Kind) >= 2 || replicas >= 2) && !emittedPDBKinds[item.node.Kind] {
			emittedPDBKinds[item.node.Kind] = true
			b.WriteString("---\n")
			b.WriteString("apiVersion: policy/v1\n")
			b.WriteString("kind: PodDisruptionBudget\n")
			b.WriteString("metadata:\n")
			fmt.Fprintf(&b, "  name: %s-pdb\n", strings.ReplaceAll(string(item.node.Kind), "_", "-"))
			b.WriteString("  namespace: onora-clinic\n")
			b.WriteString("spec:\n")
			b.WriteString("  minAvailable: 1\n")
			b.WriteString("  selector:\n")
			fmt.Fprintf(&b, "    matchLabels: { onora.health/tier: %q }\n", string(item.node.Kind))
		}
	}

	// Ingress / Gateway routing
	if topo.has(model.NodeAppServer) || topo.has(model.NodeWSGateway) || topo.has(model.NodeLoadBalancer) || topo.has(model.NodeGateway) {
		apiTarget := "app-server"
		if app, ok := topo.first(model.NodeAppServer); ok {
			apiTarget = app.k8sName
		}
		b.WriteString("---\n")
		b.WriteString("apiVersion: networking.k8s.io/v1\n")
		b.WriteString("kind: Ingress\n")
		b.WriteString("metadata:\n")
		b.WriteString("  name: onora-clinic-ingress\n")
		b.WriteString("  namespace: onora-clinic\n")
		b.WriteString("  annotations:\n")
		if gw, ok := topo.first(model.NodeGateway); ok {
			fmt.Fprintf(&b, "    nginx.ingress.kubernetes.io/limit-rps: %q\n", fmt.Sprintf("%d", effectiveRateLimitRps(gw.cfg)))
		}
		if topo.has(model.NodeWSGateway) {
			b.WriteString("    nginx.ingress.kubernetes.io/proxy-buffering: \"off\"\n")
			b.WriteString("    nginx.ingress.kubernetes.io/proxy-read-timeout: \"3600\"\n")
		}
		b.WriteString("spec:\n")
		fmt.Fprintf(&b, "  ingressClassName: %s\n", ingressClass)
		b.WriteString("  rules:\n")
		b.WriteString("    - host: clinic.onora.example\n")
		b.WriteString("      http:\n")
		b.WriteString("        paths:\n")
		b.WriteString("          - path: /api\n")
		b.WriteString("            pathType: Prefix\n")
		b.WriteString("            backend:\n")
		fmt.Fprintf(&b, "              service: { name: %s, port: { number: 8080 } }\n", apiTarget)
		if ws, ok := topo.first(model.NodeWSGateway); ok {
			b.WriteString("          - path: /ai\n")
			b.WriteString("            pathType: Prefix\n")
			b.WriteString("            backend:\n")
			fmt.Fprintf(&b, "              service: { name: %s, port: { number: 8090 } }\n", ws.k8sName)
		}
	}

	// HIPAA least-privilege NetworkPolicy isolating data tiers
	if hasDataTier {
		b.WriteString("---\n")
		b.WriteString("apiVersion: networking.k8s.io/v1\n")
		b.WriteString("kind: NetworkPolicy\n")
		b.WriteString("metadata:\n")
		b.WriteString("  name: onora-data-tier-isolation\n")
		b.WriteString("  namespace: onora-clinic\n")
		b.WriteString("spec:\n")
		b.WriteString("  podSelector:\n")
		b.WriteString("    matchExpressions:\n")
		b.WriteString("      - key: onora.health/tier\n")
		b.WriteString("        operator: In\n")
		b.WriteString("        values: [sql_db, read_replica, sharded_db, cache]\n")
		b.WriteString("  policyTypes: [Ingress]\n")
		b.WriteString("  ingress:\n")
		b.WriteString("    - from:\n")
		b.WriteString("        - podSelector:\n")
		b.WriteString("            matchExpressions:\n")
		b.WriteString("              - key: onora.health/tier\n")
		b.WriteString("                operator: In\n")
		b.WriteString("                values: [app_server, ws_gateway, transcoder, fanout_worker, shard_router, cache]\n")
	}

	fmt.Fprintf(&b, "\n# Deploy workflow: %s\n", stack.DeployCommand)
	return b.String()
}
