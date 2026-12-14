package sim

import (
	"math"
	"testing"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func testRegistry() Registry {
	stacks := map[model.StackProfileId]model.StackProfile{
		model.StackOnoraLightsail: {
			ID:   model.StackOnoraLightsail,
			Name: "Onora Real Stack (Lightsail)",
			Services: map[model.NodeKind]model.StackServiceMapping{
				model.NodeAppServer:    {ServiceName: "Go API (Lightsail)", CostMultiplier: 0.85, LatencyBonusMs: 0},
				model.NodeSQLDB:        {ServiceName: "PostgreSQL 16 + pgvector", CostMultiplier: 0.90, LatencyBonusMs: 0},
				model.NodeLoadBalancer: {ServiceName: "Caddy Reverse Proxy", CostMultiplier: 0.70, LatencyBonusMs: -1},
				model.NodeCache:        {ServiceName: "Valkey Cache", CostMultiplier: 0.85, LatencyBonusMs: 0},
				model.NodeShardedDB:    {ServiceName: "Partitioned PG16", CostMultiplier: 0.95, LatencyBonusMs: 0},
			},
		},
		model.StackGoReactStd: {
			ID:       model.StackGoReactStd,
			Name:     "Standard Go + React",
			Services: map[model.NodeKind]model.StackServiceMapping{},
		},
		model.StackAWS: {
			ID:   model.StackAWS,
			Name: "AWS Production",
			Services: map[model.NodeKind]model.StackServiceMapping{
				model.NodeAppServer:    {ServiceName: "ECS Fargate (Go)", CostMultiplier: 1.15, LatencyBonusMs: -1},
				model.NodeSQLDB:        {ServiceName: "Aurora PostgreSQL", CostMultiplier: 1.25, LatencyBonusMs: -2},
				model.NodeLoadBalancer: {ServiceName: "AWS ALB / NLB", CostMultiplier: 1.10, LatencyBonusMs: -1},
				model.NodeCache:        {ServiceName: "ElastiCache Valkey", CostMultiplier: 1.15, LatencyBonusMs: -1},
				model.NodeShardedDB:    {ServiceName: "Aurora Shards", CostMultiplier: 1.30, LatencyBonusMs: -2},
			},
		},
		model.StackGCP: {
			ID:   model.StackGCP,
			Name: "GCP Production",
			Services: map[model.NodeKind]model.StackServiceMapping{
				model.NodeAppServer: {ServiceName: "Cloud Run (Go)", CostMultiplier: 1.05, LatencyBonusMs: -1},
				model.NodeSQLDB:     {ServiceName: "AlloyDB", CostMultiplier: 1.20, LatencyBonusMs: -2},
			},
		},
		model.StackK8sOSS: {
			ID:   model.StackK8sOSS,
			Name: "Kubernetes OSS",
			Services: map[model.NodeKind]model.StackServiceMapping{
				model.NodeAppServer: {ServiceName: "Go HPA Deployment", CostMultiplier: 0.95, LatencyBonusMs: 1},
				model.NodeSQLDB:     {ServiceName: "CloudNativePG", CostMultiplier: 0.90, LatencyBonusMs: 1},
			},
		},
	}

	mL1 := model.MissionDefinition{
		ID:             "L1",
		Code:           "01",
		Act:            model.ActFoundations,
		Order:          1,
		Tier:           model.TierBeginner,
		Title:          "First Clinic API & Chart Store",
		Subtitle:       "Connect Members & Coaches to Go API and PostgreSQL 16",
		GridCols:       50,
		GridRows:       20,
		BudgetPerHour:  60,
		SustainSeconds: 2.5,
		UnlockedKinds:  []model.NodeKind{model.NodeDNS, model.NodeAppServer, model.NodeSQLDB, model.NodeCache, model.NodeLoadBalancer, model.NodeReadReplica, model.NodeGateway, model.NodeCDN, model.NodeObjectStorage, model.NodeChunker, model.NodeQueue, model.NodeTranscoder, model.NodeWSGateway, model.NodeFanoutWorker, model.NodeShardRouter, model.NodeShardedDB, model.NodeMonitor},
		Traffic:        model.TrafficMix{Read: 55, Write: 20},
		StarterNodes: []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true, Label: "Members & Care Portal"},
		},
		ReferenceBlueprint: model.ReferenceBlueprint{
			Nodes: []model.BlueprintNodeSpec{
				{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true, Label: "Members & Care Portal"},
				{ID: "app", Kind: model.NodeAppServer, GridX: 5, GridY: 5, Tier: 1, Label: "Go API"},
				{ID: "db", Kind: model.NodeSQLDB, GridX: 9, GridY: 5, Tier: 1, Label: "PG-16", Config: &model.NodeConfig{StorageEngine: "b-tree"}},
			},
			Edges: []model.BlueprintEdgeSpec{
				{From: "net", To: "app"},
				{From: "app", To: "db"},
			},
		},
		Objectives: []model.MissionObjective{
			{
				ID:         "path",
				Label:      "Connect API & DB",
				TargetText: "INET -> APP -> SQL",
				Rule:       model.ObjectiveRule{Kind: model.RulePathSequence, PathKinds: []model.NodeKind{model.NodeInternet, model.NodeAppServer, model.NodeSQLDB}},
			},
			{
				ID:         "avail",
				Label:      "Availability",
				TargetText: ">= 98.0%",
				Rule:       model.ObjectiveRule{Kind: model.RuleAvailabilityMin, Threshold: 98},
			},
			{
				ID:         "p99",
				Label:      "Latency",
				TargetText: "<= 160ms",
				Rule:       model.ObjectiveRule{Kind: model.RuleP99Max, Threshold: 160},
			},
			{
				ID:         "cost",
				Label:      "Budget",
				TargetText: "<= $60/hr",
				Rule:       model.ObjectiveRule{Kind: model.RuleCostMax, Threshold: 60},
			},
		},
	}

	mSandbox := model.MissionDefinition{
		ID:             "sandbox",
		Code:           "INF",
		Act:            model.ActSandbox,
		Order:          15,
		Tier:           model.TierStaff,
		Title:          "Onora Clinic Scale Lab",
		Subtitle:       "Model Clinic Demand",
		GridCols:       50,
		GridRows:       20,
		BudgetPerHour:  9999,
		SustainSeconds: 4.0,
		UnlockedKinds:  model.AllNodeKinds(),
		Traffic:        model.TrafficMix{Read: 220, Write: 80, Static: 240, FreightTruck: 40, Realtime: 100, Celebrity: 60, Payment: 40, Attack: 50},
		StarterNodes: []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		},
		ReferenceBlueprint: model.ReferenceBlueprint{
			Nodes: []model.BlueprintNodeSpec{
				{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
				{ID: "app", Kind: model.NodeAppServer, GridX: 5, GridY: 5, Tier: 2},
				{ID: "db", Kind: model.NodeSQLDB, GridX: 9, GridY: 5, Tier: 2},
			},
			Edges: []model.BlueprintEdgeSpec{
				{From: "net", To: "app"},
				{From: "app", To: "db"},
			},
		},
	}

	return Registry{
		Catalog: fallbackCatalog,
		Stacks:  stacks,
		Missions: map[string]model.MissionDefinition{
			"L1":      mL1,
			"sandbox": mSandbox,
		},
	}
}

func approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestTierScalingAndOperatingModes(t *testing.T) {
	eng := NewEngine(testRegistry())

	// Tier scaling table for app_server on neutral go-react-std stack
	tierTests := []struct {
		tier    int
		wantCap float64
		wantLat float64
		wantCst float64
	}{
		{1, 140.0, 28.0, 12.0},
		{2, 140.0 * 1.75, 28.0 * 0.9, 12.0 * 1.6},
		{3, 140.0 * 2.6, 28.0 * 0.8, 12.0 * 2.3},
	}
	for _, tc := range tierTests {
		n := model.CityNode{ID: "a", Kind: model.NodeAppServer, Tier: tc.tier, Status: model.StatusHealthy, Health: 100}
		if got := eng.NodeEffectiveCapacity(n); !approxEqual(got, tc.wantCap, 0.01) {
			t.Errorf("tier %d cap = %.2f, want %.2f", tc.tier, got, tc.wantCap)
		}
		if got := eng.NodeEffectiveLatency(n, model.StackGoReactStd); !approxEqual(got, tc.wantLat, 0.01) {
			t.Errorf("tier %d lat = %.2f, want %.2f", tc.tier, got, tc.wantLat)
		}
		if got := eng.NodeHourlyCost(n, model.StackGoReactStd); !approxEqual(got, tc.wantCst, 0.01) {
			t.Errorf("tier %d cost = %.2f, want %.2f", tc.tier, got, tc.wantCst)
		}
	}

	// Operating modes & numeric knobs
	modeTests := []struct {
		name    string
		node    model.CityNode
		wantCap float64
		wantLat float64
	}{
		{
			name:    "lb l4-network",
			node:    model.CityNode{Kind: model.NodeLoadBalancer, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{LBMode: "l4-network"}},
			wantCap: 1000 * 1.55,
			wantLat: 6 - 3,
		},
		{
			name:    "queue event-log",
			node:    model.CityNode{Kind: model.NodeQueue, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{QueueMode: "event-log"}},
			wantCap: 800 * 1.30,
			wantLat: 8 + 2,
		},
		{
			name:    "app serverless",
			node:    model.CityNode{Kind: model.NodeAppServer, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{ComputeMode: "serverless"}},
			wantCap: 140 * 1.12,
			wantLat: 28,
		},
		{
			name:    "chunker gop-video",
			node:    model.CityNode{Kind: model.NodeChunker, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{ChunkMode: "gop-video"}},
			wantCap: 180 * 1.20,
			wantLat: 20,
		},
		{
			name:    "shard_router smart-client",
			node:    model.CityNode{Kind: model.NodeShardRouter, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{ShardRouterMode: "smart-client"}},
			wantCap: 1200 * 1.10,
			wantLat: 1, // max(1, 3-2)
		},
		{
			name:    "gateway sliding-window + rateLimitRps=500",
			node:    model.CityNode{Kind: model.NodeGateway, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{GatewayMode: "sliding-window", RateLimitRps: 500}},
			wantCap: 500,
			wantLat: 10 + 2,
		},
		{
			name:    "sharded_db 12 shards",
			node:    model.CityNode{Kind: model.NodeShardedDB, Tier: 1, Status: model.StatusHealthy, Config: model.NodeConfig{ShardCount: 12}},
			wantCap: 650 * (1 + 8*0.075),
			wantLat: 14,
		},
	}
	for _, tc := range modeTests {
		t.Run(tc.name, func(t *testing.T) {
			if got := eng.NodeEffectiveCapacity(tc.node); !approxEqual(got, tc.wantCap, 0.05) {
				t.Errorf("cap = %.2f, want %.2f", got, tc.wantCap)
			}
			if got := eng.NodeEffectiveLatency(tc.node, model.StackGoReactStd); !approxEqual(got, tc.wantLat, 0.05) {
				t.Errorf("lat = %.2f, want %.2f", got, tc.wantLat)
			}
		})
	}
}

func TestDBPoolSizePhysics(t *testing.T) {
	eng := NewEngine(testRegistry())

	tests := []struct {
		name        string
		kind        model.NodeKind
		poolSize    int
		wantCapMult float64
		wantLatAdd  float64
	}{
		{"unset neutral app", model.NodeAppServer, 0, 1.0, 0},
		{"app deadlock hazard pool=1", model.NodeAppServer, 1, 0.35, 60},
		{"app starved pool=5", model.NodeAppServer, 5, 0.72 + (5.0/15.0)*0.28, 20},
		{"app sweet spot pool=25", model.NodeAppServer, 25, 1.05, 0},
		{"app normal pool=45", model.NodeAppServer, 45, 1.0, 0},
		{"app over-pooled pool=90", model.NodeAppServer, 90, 1.0 - 40*0.003, 40 * 0.45},
		{"sql starved pool=20", model.NodeSQLDB, 20, 0.75, 18},
		{"sql sweet spot pool=100", model.NodeSQLDB, 100, 1.04, 0},
		{"sql healthy pool=50", model.NodeSQLDB, 50, 1.0, 0},
		{"sql over-pooled pool=300", model.NodeSQLDB, 300, 0.95, 100 * 0.08},
		{"replica sweet spot pool=120", model.NodeReadReplica, 120, 1.04, 0},
		{"shard starved pool=15", model.NodeShardedDB, 15, 0.75, 18},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseNode := model.CityNode{Kind: tc.kind, Tier: 1, Status: model.StatusHealthy}
			baseCap := eng.NodeEffectiveCapacity(baseNode)
			baseLat := eng.NodeEffectiveLatency(baseNode, model.StackGoReactStd)

			pooledNode := baseNode
			pooledNode.Config.DBPoolSize = tc.poolSize
			gotCap := eng.NodeEffectiveCapacity(pooledNode)
			gotLat := eng.NodeEffectiveLatency(pooledNode, model.StackGoReactStd)

			if !approxEqual(gotCap, baseCap*tc.wantCapMult, 0.05) {
				t.Errorf("cap = %.2f, want %.2f", gotCap, baseCap*tc.wantCapMult)
			}
			if !approxEqual(gotLat, baseLat+tc.wantLatAdd, 0.05) {
				t.Errorf("lat = %.2f, want %.2f", gotLat, baseLat+tc.wantLatAdd)
			}
		})
	}
}

func TestFlowSolverPatterns(t *testing.T) {
	eng := NewEngine(testRegistry())

	t.Run("parallel leaf cache-aside split and Little's Law discount", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "cache-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Read: 200, Write: 20},
		}
		nodes := []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 1},
			{ID: "cache", Kind: model.NodeCache, GridX: 7, GridY: 3, Tier: 2},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 7, GridY: 7, Tier: 1},
		}
		edges := []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "cache"},
			{From: "app", To: "sql"},
		}
		st := eng.BuildMissionState(m, model.StackGoReactStd, nodes, edges, false)
		if st.Telemetry.CacheHitRatePct < 75 || st.Telemetry.CacheHitRatePct > 86 {
			t.Errorf("expected parallel cache-aside hit rate ~81%%, got %.1f%%", st.Telemetry.CacheHitRatePct)
		}
		if st.Telemetry.AvailabilityPct < 99 {
			t.Errorf("expected high availability with Little's Law cache discount, got %.2f%%", st.Telemetry.AvailabilityPct)
		}
		// Verify edge PacketBreakdown populated on app->cache with read
		foundCacheEdge := false
		for _, edge := range st.Edges {
			if edge.From == "app" && edge.To == "cache" {
				foundCacheEdge = true
				if edge.DominantPacketKind != model.PacketRead || edge.PacketBreakdown[model.PacketRead] <= 100 {
					t.Errorf("expected dominant read flow on app->cache, got %+v", edge)
				}
			}
		}
		if !foundCacheEdge {
			t.Fatal("missing app->cache edge")
		}
	})

	t.Run("parallel leaf CDN hit/miss split", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "cdn-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Read: 40, Static: 250},
		}
		nodes := []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "cdn", Kind: model.NodeCDN, GridX: 4, GridY: 2, Tier: 1},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 7, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 8, GridY: 7, Tier: 1},
		}
		edges := []model.BlueprintEdgeSpec{
			{From: "net", To: "cdn"},
			{From: "net", To: "app"},
			{From: "app", To: "sql"},
		}
		st := eng.BuildMissionState(m, model.StackGoReactStd, nodes, edges, false)
		if st.Telemetry.CdnOffloadPct < 80 {
			t.Errorf("expected parallel CDN offload >= 80%%, got %.1f%%", st.Telemetry.CdnOffloadPct)
		}
		if st.Telemetry.AvailabilityPct < 99 {
			t.Errorf("expected >=99%% availability, got %.2f%%", st.Telemetry.AvailabilityPct)
		}
	})

	t.Run("primary sql_db -> read_replica 70% read offload & WAL edge", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "repl-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Read: 100, Write: 20},
		}
		nodes := []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 7, GridY: 5, Tier: 1},
			{ID: "repl", Kind: model.NodeReadReplica, GridX: 10, GridY: 5, Tier: 1},
		}
		edges := []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "sql"},
			{From: "sql", To: "repl"},
		}
		st := eng.BuildMissionState(m, model.StackGoReactStd, nodes, edges, false)
		var sqlToRepl model.CityEdge
		for _, edge := range st.Edges {
			if edge.From == "sql" && edge.To == "repl" {
				sqlToRepl = edge
			}
		}
		// 70% of 100 reads = 70 + WAL 0.6*20 = 12 -> ~82 QPS
		if sqlToRepl.EdgeQps < 75 || sqlToRepl.EdgeQps > 90 {
			t.Errorf("expected sql->repl EdgeQps ~82 (70%% read offload + WAL), got %.1f", sqlToRepl.EdgeQps)
		}
		if st.Telemetry.ReplicationLagMs < 25 {
			t.Errorf("expected async replication lag >= 25ms, got %.1fms", st.Telemetry.ReplicationLagMs)
		}
	})

	t.Run("freight_truck 4x jam vs chunker + queue + transcoder + blob", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "freight-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Read: 60, FreightTruck: 50},
		}
		// Unchunked: hits app_server directly -> 4x weight = 200 demand on 140 cap -> jams!
		jamState := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 8, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "sql"},
		}, false)

		// Chunked: chunker splits 80/20 to queue->transcoder->blob and raw blob
		cleanState := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 7, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 8, GridY: 7, Tier: 1},
			{ID: "chnk", Kind: model.NodeChunker, GridX: 4, GridY: 3, Tier: 1, Config: &model.NodeConfig{ChunkFactor: 4}},
			{ID: "q", Kind: model.NodeQueue, GridX: 7, GridY: 2, Tier: 1},
			{ID: "xcod", Kind: model.NodeTranscoder, GridX: 10, GridY: 2, Tier: 1},
			{ID: "blob", Kind: model.NodeObjectStorage, GridX: 13, GridY: 3, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "sql"},
			{From: "net", To: "chnk"},
			{From: "chnk", To: "q"},
			{From: "chnk", To: "blob"},
			{From: "q", To: "xcod"},
			{From: "xcod", To: "blob"},
		}, false)

		if jamState.Telemetry.ChunkedFreightPct != 0 {
			t.Errorf("expected 0%% chunked freight in unchunked graph, got %.1f%%", jamState.Telemetry.ChunkedFreightPct)
		}
		if cleanState.Telemetry.ChunkedFreightPct < 99 {
			t.Errorf("expected ~100%% chunked freight with chunker, got %.1f%%", cleanState.Telemetry.ChunkedFreightPct)
		}
		if cleanState.Telemetry.P99LatencyMs >= jamState.Telemetry.P99LatencyMs {
			t.Errorf("expected chunked p99 (%.1fms) < jammed p99 (%.1fms)", cleanState.Telemetry.P99LatencyMs, jamState.Telemetry.P99LatencyMs)
		}
		// Check both chnk->q and chnk->blob edges received chunk flow (80/20 split)
		var qQps, blobQps float64
		for _, edge := range cleanState.Edges {
			if edge.From == "chnk" && edge.To == "q" {
				qQps = edge.EdgeQps
			}
			if edge.From == "chnk" && edge.To == "blob" {
				blobQps = edge.EdgeQps
			}
		}
		if qQps <= blobQps || blobQps <= 0 {
			t.Errorf("expected ~80/20 split on chnk->q (%.1f) vs chnk->blob (%.1f)", qQps, blobQps)
		}
	})

	t.Run("S3-trigger pipeline object_storage -> queue -> transcoder", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "s3-trigger", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{FreightTruck: 40},
		}
		st := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "chnk", Kind: model.NodeChunker, GridX: 4, GridY: 5, Tier: 1},
			{ID: "blob", Kind: model.NodeObjectStorage, GridX: 7, GridY: 5, Tier: 1},
			{ID: "q", Kind: model.NodeQueue, GridX: 10, GridY: 5, Tier: 1},
			{ID: "xcod", Kind: model.NodeTranscoder, GridX: 13, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "chnk"},
			{From: "chnk", To: "blob"},
			{From: "blob", To: "q"},
			{From: "q", To: "xcod"},
		}, false)
		var xcodOffered float64
		for _, n := range st.Nodes {
			if n.ID == "xcod" {
				xcodOffered = n.OfferedQps
			}
		}
		if xcodOffered < 35 {
			t.Errorf("expected S3-triggered chunks to reach transcoder, got offeredQps=%.1f", xcodOffered)
		}
	})

	t.Run("realtime ws_gateway vs HTTP polling penalty", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "rt-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Realtime: 120},
		}
		pollState := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 2},
			{ID: "shrd", Kind: model.NodeShardedDB, GridX: 8, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "shrd"},
		}, false)

		wsState := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "ws", Kind: model.NodeWSGateway, GridX: 4, GridY: 5, Tier: 1},
			{ID: "shrd", Kind: model.NodeShardedDB, GridX: 8, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "ws"},
			{From: "ws", To: "shrd"},
		}, false)

		if wsState.Telemetry.P99LatencyMs >= pollState.Telemetry.P99LatencyMs-80 {
			t.Errorf("expected ws_gateway p99 (%.1fms) much lower than HTTP polling (%.1fms)", wsState.Telemetry.P99LatencyMs, pollState.Telemetry.P99LatencyMs)
		}
		if wsState.Telemetry.AvailabilityPct < 99 {
			t.Errorf("expected ws_gateway availability >=99%%, got %.2f%%", wsState.Telemetry.AvailabilityPct)
		}
	})

	t.Run("celebrity hot-key 3x skew vs fanout_worker mitigation", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "celeb-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Celebrity: 80},
		}
		unmitigated := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "vip", Kind: model.NodeCelebritySource, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 8, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "vip", To: "app"},
			{From: "app", To: "sql"},
		}, false)

		mitigated := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "vip", Kind: model.NodeCelebritySource, GridX: 1, GridY: 5, Locked: true},
			{ID: "fan", Kind: model.NodeFanoutWorker, GridX: 4, GridY: 5, Tier: 1},
			{ID: "cache", Kind: model.NodeCache, GridX: 8, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 12, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "vip", To: "fan"},
			{From: "fan", To: "cache"},
			{From: "cache", To: "sql"},
		}, false)

		if unmitigated.Telemetry.AvailabilityPct >= mitigated.Telemetry.AvailabilityPct {
			t.Errorf("expected mitigated availability (%.2f%%) > unmitigated (%.2f%%)", mitigated.Telemetry.AvailabilityPct, unmitigated.Telemetry.AvailabilityPct)
		}
		if mitigated.Telemetry.P99LatencyMs >= unmitigated.Telemetry.P99LatencyMs {
			t.Errorf("expected mitigated p99 (%.1fms) < unmitigated (%.1fms)", mitigated.Telemetry.P99LatencyMs, unmitigated.Telemetry.P99LatencyMs)
		}
	})

	t.Run("payment dropped at read_replica and object_storage vs durable sql_db", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "pay-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Payment: 60},
		}
		// Only replica wired -> payments drop & durability plunges
		badReplica := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 1},
			{ID: "repl", Kind: model.NodeReadReplica, GridX: 8, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "repl"},
		}, false)

		// Only object_storage wired -> payments drop
		badBlob := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 4, GridY: 5, Tier: 1},
			{ID: "blob", Kind: model.NodeObjectStorage, GridX: 8, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "blob"},
		}, false)

		// Gateway + sync sql_db -> durable >= 99.5%
		goodSync := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "gw", Kind: model.NodeGateway, GridX: 3, GridY: 5, Tier: 1},
			{ID: "app", Kind: model.NodeAppServer, GridX: 6, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 9, GridY: 5, Tier: 1, Config: &model.NodeConfig{ReplicationMode: "sync"}},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "gw"},
			{From: "gw", To: "app"},
			{From: "app", To: "sql"},
		}, false)

		if badReplica.Telemetry.AvailabilityPct > 1 {
			t.Errorf("expected replica to drop all payments, got avail=%.2f%%", badReplica.Telemetry.AvailabilityPct)
		}
		if badBlob.Telemetry.AvailabilityPct > 1 {
			t.Errorf("expected object_storage to drop all payments, got avail=%.2f%%", badBlob.Telemetry.AvailabilityPct)
		}
		if goodSync.Telemetry.DurabilityPct < 99.5 {
			t.Errorf("expected gateway+sync sql durability >= 99.5%%, got %.2f%%", goodSync.Telemetry.DurabilityPct)
		}
	})

	t.Run("attack blocked at gateway vs unprotected bypass leak", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "waf-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Read: 60, Attack: 160},
		}
		protected := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "gw", Kind: model.NodeGateway, GridX: 4, GridY: 5, Tier: 1},
			{ID: "app", Kind: model.NodeAppServer, GridX: 7, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 10, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "gw"},
			{From: "gw", To: "app"},
			{From: "app", To: "sql"},
		}, false)

		bypassed := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "gw", Kind: model.NodeGateway, GridX: 4, GridY: 3, Tier: 1},
			{ID: "app", Kind: model.NodeAppServer, GridX: 7, GridY: 5, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 10, GridY: 5, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "gw"},
			{From: "gw", To: "app"},
			{From: "net", To: "app"}, // unprotected bypass!
			{From: "app", To: "sql"},
		}, false)

		if protected.Telemetry.BlockedAttackQps < 159 || protected.Telemetry.LeakedAttackQps > 0.1 {
			t.Errorf("expected full attack block at gateway, got blocked=%.1f leaked=%.2f", protected.Telemetry.BlockedAttackQps, protected.Telemetry.LeakedAttackQps)
		}
		if bypassed.Telemetry.LeakedAttackQps <= 0 {
			t.Errorf("expected unprotected bypass to leak attacks, got leaked=%.2f", bypassed.Telemetry.LeakedAttackQps)
		}
	})

	t.Run("queue burst absorption task-queue 35% vs event-log 45%", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "queue-burst", GridCols: 50, GridRows: 20,
			// Queue base cap is 800 (task-queue) vs 1040 (event-log); weight for write is 0.95.
			// Send 1100 write QPS (weighted demand = 1045 > 800) to trigger task-queue absorption.
			Traffic: model.TrafficMix{Write: 1100},
		}
		makeQueueState := func(mode string) model.SimulationState {
			return eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
				{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
				{ID: "q", Kind: model.NodeQueue, GridX: 4, GridY: 5, Tier: 1, Config: &model.NodeConfig{QueueMode: mode}},
				{ID: "shrd", Kind: model.NodeShardedDB, GridX: 8, GridY: 5, Tier: 3, Config: &model.NodeConfig{ShardCount: 16}},
			}, []model.BlueprintEdgeSpec{
				{From: "net", To: "q"},
				{From: "q", To: "shrd"},
			}, false)
		}
		taskSt := makeQueueState("task-queue")
		// Step once with dt=0.04 so queue absorbs burst
		eng.Step(&taskSt, m, 0.04)
		var taskAccept, taskDepth float64
		for _, n := range taskSt.Nodes {
			if n.ID == "q" {
				taskAccept = n.AcceptRatio
				taskDepth = n.QueueDepth
			}
		}
		// Without absorption acceptRatio would be 800/1045 = 0.766; with 35% absorption (up to 800*1.35=1080) it absorbs all 1045 -> acceptRatio=1.0!
		if taskAccept < 0.99 || taskDepth <= 0 {
			t.Errorf("expected task-queue to absorb 35%% burst (acceptRatio~1.0, queueDepth>0), got accept=%.3f depth=%.1f", taskAccept, taskDepth)
		}

		// Now push event-log beyond 1040 cap (e.g. 1500 write -> 1425 weighted demand, within 1040*1.45=1508!)
		mHigh := m
		mHigh.Traffic.Write = 1500
		logSt := eng.BuildMissionState(mHigh, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "q", Kind: model.NodeQueue, GridX: 4, GridY: 5, Tier: 1, Config: &model.NodeConfig{QueueMode: "event-log"}},
			{ID: "shrd", Kind: model.NodeShardedDB, GridX: 8, GridY: 5, Tier: 3, Config: &model.NodeConfig{ShardCount: 16}},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "q"},
			{From: "q", To: "shrd"},
		}, false)
		eng.Step(&logSt, mHigh, 0.04)
		var logAccept float64
		for _, n := range logSt.Nodes {
			if n.ID == "q" {
				logAccept = n.AcceptRatio
			}
		}
		if logAccept < 0.99 {
			t.Errorf("expected event-log to absorb 45%% burst cleanly, got accept=%.3f", logAccept)
		}
	})

	t.Run("MAX_HOPS loop protection and backtrack suppression", func(t *testing.T) {
		m := model.MissionDefinition{
			ID: "loop-test", GridCols: 50, GridRows: 20,
			Traffic: model.TrafficMix{Read: 50},
		}
		// Pure cycle with no DB sink -> must terminate cleanly via MAX_HOPS=10 and drop traffic without hanging
		st := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "a1", Kind: model.NodeAppServer, GridX: 4, GridY: 4, Tier: 1},
			{ID: "a2", Kind: model.NodeAppServer, GridX: 4, GridY: 6, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "a1"},
			{From: "a1", To: "a2"},
			{From: "a2", To: "a1"},
		}, false)
		if st.Telemetry.DeliveredQps != 0 {
			t.Errorf("expected cycle with no DB sink to deliver 0 QPS, got %.1f", st.Telemetry.DeliveredQps)
		}
	})
}
