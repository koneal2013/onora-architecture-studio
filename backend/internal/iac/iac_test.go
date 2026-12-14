package iac

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"unicode"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func fullTestTopology() ([]model.BlueprintNodeSpec, []model.BlueprintEdgeSpec) {
	nodes := []model.BlueprintNodeSpec{
		{ID: "inet", Kind: model.NodeInternet, GridX: 2, GridY: 8, Locked: true},
		{ID: "dns1", Kind: model.NodeDNS, GridX: 6, GridY: 8, Tier: 2},
		{ID: "cdn1", Kind: model.NodeCDN, GridX: 10, GridY: 4, Tier: 2},
		{ID: "gw1", Kind: model.NodeGateway, GridX: 10, GridY: 10, Tier: 2, Config: &model.NodeConfig{GatewayMode: "sliding-window", RateLimitRps: 750}},
		{ID: "lb1", Kind: model.NodeLoadBalancer, GridX: 14, GridY: 10, Tier: 2, Config: &model.NodeConfig{LBMode: "l7-application"}},
		{ID: "app1", Kind: model.NodeAppServer, GridX: 18, GridY: 8, Tier: 2, Config: &model.NodeConfig{ComputeMode: "containers", DBPoolSize: 30}},
		{ID: "app2", Kind: model.NodeAppServer, GridX: 18, GridY: 12, Tier: 2, Config: &model.NodeConfig{ComputeMode: "containers", DBPoolSize: 30}},
		{ID: "ws1", Kind: model.NodeWSGateway, GridX: 14, GridY: 15, Tier: 2},
		{ID: "chk1", Kind: model.NodeChunker, GridX: 14, GridY: 6, Tier: 1, Config: &model.NodeConfig{ChunkMode: "multipart-tus", ChunkFactor: 5}},
		{ID: "q1", Kind: model.NodeQueue, GridX: 18, GridY: 5, Tier: 2, Config: &model.NodeConfig{QueueMode: "event-log"}},
		{ID: "xc1", Kind: model.NodeTranscoder, GridX: 22, GridY: 5, Tier: 2},
		{ID: "fan1", Kind: model.NodeFanoutWorker, GridX: 22, GridY: 15, Tier: 2},
		{ID: "cache1", Kind: model.NodeCache, GridX: 24, GridY: 9, Tier: 2, Config: &model.NodeConfig{CacheStrategy: "write-through"}},
		{ID: "sql1", Kind: model.NodeSQLDB, GridX: 30, GridY: 9, Tier: 2, Config: &model.NodeConfig{StorageEngine: "b-tree", ReplicationMode: "sync", DBPoolSize: 150}},
		{ID: "rep1", Kind: model.NodeReadReplica, GridX: 30, GridY: 13, Tier: 1, Config: &model.NodeConfig{DBPoolSize: 120}},
		{ID: "sr1", Kind: model.NodeShardRouter, GridX: 26, GridY: 15, Tier: 1, Config: &model.NodeConfig{ShardRouterMode: "proxy-router"}},
		{ID: "sh1", Kind: model.NodeShardedDB, GridX: 32, GridY: 15, Tier: 2, Config: &model.NodeConfig{StorageEngine: "lsm-tree", ShardMode: "consistent-hash", ShardCount: 8, DBPoolSize: 140}},
		{ID: "blob1", Kind: model.NodeObjectStorage, GridX: 26, GridY: 4, Tier: 1},
		{ID: "mon1", Kind: model.NodeMonitor, GridX: 36, GridY: 4, Tier: 1},
	}
	edges := []model.BlueprintEdgeSpec{
		{From: "inet", To: "dns1"},
		{From: "dns1", To: "cdn1"},
		{From: "cdn1", To: "blob1"},
		{From: "dns1", To: "gw1"},
		{From: "gw1", To: "lb1"},
		{From: "gw1", To: "chk1"},
		{From: "chk1", To: "q1"},
		{From: "q1", To: "xc1"},
		{From: "xc1", To: "blob1"},
		{From: "lb1", To: "app1"},
		{From: "lb1", To: "app2"},
		{From: "app1", To: "cache1"},
		{From: "app2", To: "cache1"},
		{From: "cache1", To: "sql1"},
		{From: "sql1", To: "rep1"},
		{From: "dns1", To: "ws1"},
		{From: "ws1", To: "fan1"},
		{From: "app1", To: "sr1"},
		{From: "sr1", To: "sh1"},
	}
	return nodes, edges
}

func assertNoEmoji(t *testing.T, s string) {
	t.Helper()
	for _, r := range s {
		if r >= 0x1F300 && r <= 0x1FAFF || (r >= 0x2600 && r <= 0x27BF && unicode.IsSymbol(r)) {
			t.Fatalf("generated code contains forbidden emoji rune %U", r)
		}
	}
}

func TestGenerateAllStacksAndProfilesMatrix(t *testing.T) {
	nodes, edges := fullTestTopology()
	mission := MissionContext{ID: "boss-national", Code: "B5", Title: "Onora National Multi-Clinic Platform"}

	for _, stackID := range model.AllIacStackIDs() {
		for _, profile := range model.AllStackProfileIDs() {
			resp := Generate(model.IacGenerateRequest{
				Stack:        stackID,
				StackProfile: profile,
				MissionID:    mission.ID,
				Nodes:        nodes,
				Edges:        edges,
			}, mission, nil)

			if len(resp.AllStacks) != 5 {
				t.Fatalf("expected 5 stacks, got %d", len(resp.AllStacks))
			}
			if resp.Result.Stack.ID != stackID {
				t.Fatalf("stack mismatch: want %s got %s", stackID, resp.Result.Stack.ID)
			}
			if resp.Result.Provider.StackProfile != profile {
				t.Fatalf("profile mismatch: want %s got %s", profile, resp.Result.Provider.StackProfile)
			}
			if resp.Result.ResourceCount != 18 { // 19 total nodes minus 1 source
				t.Fatalf("expected 18 infra resources, got %d", resp.Result.ResourceCount)
			}
			if resp.Result.ConnectionCount != len(edges) {
				t.Fatalf("expected %d connections, got %d", len(edges), resp.Result.ConnectionCount)
			}
			if strings.TrimSpace(resp.Result.Stack.DeployCommand) == "" {
				t.Fatalf("empty deploy command for %s/%s", stackID, profile)
			}
			if len(resp.Result.Code) < 200 {
				t.Fatalf("unexpectedly short code for %s/%s: %d bytes", stackID, profile, len(resp.Result.Code))
			}
			assertNoEmoji(t, resp.Result.Code)
		}
	}
}

func TestGoServiceReflectsKnobsAndDeadlockWarning(t *testing.T) {
	nodes, edges := fullTestTopology()
	mission := MissionContext{ID: "boss-ask-onora", Code: "B3", Title: "Ask Onora Live SSE & Tiered Guardrails"}

	resp := Generate(model.IacGenerateRequest{
		Stack:        model.IacGoService,
		StackProfile: model.StackOnoraLightsail,
		MissionID:    mission.ID,
		Nodes:        nodes,
		Edges:        edges,
	}, mission, nil)

	code := resp.Result.Code
	wants := []string{
		"pgxPoolMaxConns     = 30",
		"rateLimitRPS        = 750",
		"telemetryShardCount = 8",
		"ingestChunkFactor   = 5",
		"singleflight.Group",
		"withMemberRLS",
		"app.current_member",
		"http.NewResponseController",
		"passesTieredGuardrails",
		"SET LOCAL statement_timeout",
		"runWatchdog",
		`synchronous_commit`,
	}
	for _, want := range wants {
		if !strings.Contains(code, want) {
			t.Errorf("go-service code missing %q", want)
		}
	}

	// Verify dbPoolSize=1 triggers Onora's session-lock deadlock warning.
	deadlockNodes := []model.BlueprintNodeSpec{
		{ID: "inet", Kind: model.NodeInternet, Locked: true},
		{ID: "app1", Kind: model.NodeAppServer, Tier: 1, Config: &model.NodeConfig{DBPoolSize: 1}},
		{ID: "sql1", Kind: model.NodeSQLDB, Tier: 1},
	}
	deadlockResp := Generate(model.IacGenerateRequest{
		Stack:        model.IacGoService,
		StackProfile: model.StackOnoraLightsail,
		Nodes:        deadlockNodes,
		Edges:        []model.BlueprintEdgeSpec{{From: "inet", To: "app1"}, {From: "app1", To: "sql1"}},
	}, MissionContext{ID: "L1", Code: "01", Title: "First Clinic API"}, nil)
	if !strings.Contains(deadlockResp.Result.Code, "dbPoolSize is set to 1") {
		t.Errorf("expected dbPoolSize=1 deadlock warning in go-service output")
	}
	if strings.Contains(deadlockResp.Result.Code, "singleflight") {
		t.Errorf("unexpected singleflight when no cache node is placed")
	}
}

func TestReactClientReflectsBoardNodes(t *testing.T) {
	nodes, edges := fullTestTopology()
	resp := Generate(model.IacGenerateRequest{
		Stack:        model.IacReactClient,
		StackProfile: model.StackOnoraLightsail,
		MissionID:    "boss-ask-onora",
		Nodes:        nodes,
		Edges:        edges,
	}, MissionContext{ID: "boss-ask-onora", Code: "B3", Title: "Ask Onora"}, nil)

	code := resp.Result.Code
	for _, want := range []string{
		"QueryClient",
		"staleTime: 60000",
		"useClinicalRead",
		"AbortController",
		"parseSSEStream",
		"mutateIdempotent",
		"uploadLabBatchChunked",
		"assetUrl",
		"gatewayBudgetRps: 750",
		"uploadChunkConcurrency: 5",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("react-client code missing %q", want)
		}
	}
}

func TestDockerCaddyAndKubernetesEmitNPlus1AndUnbufferedSSE(t *testing.T) {
	nodes, edges := fullTestTopology()
	mission := MissionContext{ID: "L9", Code: "09", Title: "Zero SPOFs"}

	dc := Generate(model.IacGenerateRequest{
		Stack:        model.IacDockerCaddy,
		StackProfile: model.StackOnoraLightsail,
		Nodes:        nodes,
		Edges:        edges,
	}, mission, nil)
	for _, want := range []string{
		"compose.yaml",
		"Caddyfile",
		"flush_interval -1",
		"RATE_LIMIT_RPS: \"750\"",
		"SHARD_COUNT: \"8\"",
		"CHUNK_FACTOR: \"5\"",
		"DB_POOL_SIZE: \"30\"",
		"read_only: true",
	} {
		if !strings.Contains(dc.Result.Code, want) {
			t.Errorf("docker-caddy output missing %q", want)
		}
	}

	k8s := Generate(model.IacGenerateRequest{
		Stack:        model.IacKubernetes,
		StackProfile: model.StackK8sOSS,
		Nodes:        nodes,
		Edges:        edges,
	}, mission, nil)
	for _, want := range []string{
		"kind: Namespace",
		"kind: ConfigMap",
		"kind: StatefulSet",
		"kind: HorizontalPodAutoscaler",
		"kind: PodDisruptionBudget",
		"kind: NetworkPolicy",
		"kind: Ingress",
		"ingressClassName: envoy-gateway",
		"proxy-buffering: \"off\"",
	} {
		if !strings.Contains(k8s.Result.Code, want) {
			t.Errorf("kubernetes output missing %q", want)
		}
	}
}

func TestEmptyBoardProducesValidPlaceholders(t *testing.T) {
	for _, stackID := range model.AllIacStackIDs() {
		resp := Generate(model.IacGenerateRequest{
			Stack:        stackID,
			StackProfile: model.StackOnoraLightsail,
			Nodes:        []model.BlueprintNodeSpec{{ID: "inet", Kind: model.NodeInternet, Locked: true}},
		}, MissionContext{ID: "L1", Code: "01", Title: "Empty"}, nil)
		if resp.Result.ResourceCount != 0 {
			t.Fatalf("stack %s: expected 0 resources, got %d", stackID, resp.Result.ResourceCount)
		}
		if strings.TrimSpace(resp.Result.Code) == "" {
			t.Fatalf("stack %s: empty code on empty board", stackID)
		}
	}
}

func TestGoServiceCodeIsSyntacticallyValidGo(t *testing.T) {
	fullNodes, fullEdges := fullTestTopology()
	cases := []struct {
		name  string
		nodes []model.BlueprintNodeSpec
		edges []model.BlueprintEdgeSpec
	}{
		{
			name:  "empty_board",
			nodes: []model.BlueprintNodeSpec{{ID: "inet", Kind: model.NodeInternet, Locked: true}},
		},
		{
			name: "minimal_api_sql",
			nodes: []model.BlueprintNodeSpec{
				{ID: "inet", Kind: model.NodeInternet, Locked: true},
				{ID: "app1", Kind: model.NodeAppServer, Tier: 1},
				{ID: "sql1", Kind: model.NodeSQLDB, Tier: 1},
			},
			edges: []model.BlueprintEdgeSpec{{From: "inet", To: "app1"}, {From: "app1", To: "sql1"}},
		},
		{
			name:  "full_national_topology",
			nodes: fullNodes,
			edges: fullEdges,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			resp := Generate(model.IacGenerateRequest{
				Stack:        model.IacGoService,
				StackProfile: model.StackOnoraLightsail,
				MissionID:    "boss-national",
				Nodes:        tc.nodes,
				Edges:        tc.edges,
			}, MissionContext{ID: "boss-national", Code: "B5", Title: "National"}, nil)

			fset := token.NewFileSet()
			if _, err := parser.ParseFile(fset, "cmd/api/main.go", resp.Result.Code, parser.AllErrors); err != nil {
				t.Fatalf("generated Go code failed go/parser: %v\n%s", err, resp.Result.Code)
			}
		})
	}
}
