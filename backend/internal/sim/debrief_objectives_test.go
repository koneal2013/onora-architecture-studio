package sim

import (
	"strings"
	"testing"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func TestSpofDetectionDDIAGradingAndHistoryRing(t *testing.T) {
	eng := NewEngine(testRegistry())
	m := model.MissionDefinition{
		ID:             "spof-test",
		Code:           "09",
		GridCols:       50,
		GridRows:       20,
		BudgetPerHour:  200,
		SustainSeconds: 2.0,
		Traffic:        model.TrafficMix{Read: 80, Write: 20},
	}

	// Single LB, single app_server, un-replicated sql_db -> 3 SPOFs
	fragile := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
		{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		{ID: "lb", Kind: model.NodeLoadBalancer, GridX: 4, GridY: 5, Tier: 1},
		{ID: "app", Kind: model.NodeAppServer, GridX: 7, GridY: 5, Tier: 1},
		{ID: "sql", Kind: model.NodeSQLDB, GridX: 10, GridY: 5, Tier: 1},
	}, []model.BlueprintEdgeSpec{
		{From: "net", To: "lb"},
		{From: "lb", To: "app"},
		{From: "app", To: "sql"},
	}, false)

	if len(fragile.Telemetry.SpofNodes) != 3 {
		t.Errorf("expected 3 SPOFs (lb, app, sql), got %v", fragile.Telemetry.SpofNodes)
	}
	if fragile.Telemetry.ConsistencyPosture != model.PostureCP {
		t.Errorf("expected CP posture for pure sql_db, got %q", fragile.Telemetry.ConsistencyPosture)
	}

	// Redundant HA topology + monitor + replica -> 0 SPOFs, Hybrid posture, S/A grade
	ha := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
		{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		{ID: "gw", Kind: model.NodeGateway, GridX: 3, GridY: 5, Tier: 1},
		{ID: "lb1", Kind: model.NodeLoadBalancer, GridX: 5, GridY: 4, Tier: 1},
		{ID: "lb2", Kind: model.NodeLoadBalancer, GridX: 5, GridY: 6, Tier: 1},
		{ID: "app1", Kind: model.NodeAppServer, GridX: 8, GridY: 4, Tier: 1},
		{ID: "app2", Kind: model.NodeAppServer, GridX: 8, GridY: 6, Tier: 1},
		{ID: "sql", Kind: model.NodeSQLDB, GridX: 11, GridY: 4, Tier: 1, Config: &model.NodeConfig{ReplicationMode: "sync"}},
		{ID: "repl", Kind: model.NodeReadReplica, GridX: 11, GridY: 6, Tier: 1},
		{ID: "mon", Kind: model.NodeMonitor, GridX: 14, GridY: 5, Tier: 1},
	}, []model.BlueprintEdgeSpec{
		{From: "net", To: "gw"},
		{From: "gw", To: "lb1"},
		{From: "gw", To: "lb2"},
		{From: "lb1", To: "app1"},
		{From: "lb1", To: "app2"},
		{From: "lb2", To: "app1"},
		{From: "lb2", To: "app2"},
		{From: "app1", To: "sql"},
		{From: "app2", To: "sql"},
		{From: "app1", To: "repl"},
		{From: "app2", To: "repl"},
	}, false)

	if len(ha.Telemetry.SpofNodes) != 0 {
		t.Errorf("expected 0 SPOFs in HA topology, got %v", ha.Telemetry.SpofNodes)
	}
	if ha.Telemetry.ConsistencyPosture != model.PostureHybrid {
		t.Errorf("expected Hybrid posture, got %q", ha.Telemetry.ConsistencyPosture)
	}
	if ha.Telemetry.OverallGrade != model.GradeS && ha.Telemetry.OverallGrade != model.GradeA {
		t.Errorf("expected S or A grade for HA topology, got %s", ha.Telemetry.OverallGrade)
	}

	// Step 45 seconds -> history ring caps cleanly at 40 points
	for i := 0; i < 450; i++ {
		eng.Step(&ha, m, 0.1)
	}
	if len(ha.Telemetry.History) != maxHistoryPoints {
		t.Errorf("expected rolling history capped at %d, got %d", maxHistoryPoints, len(ha.Telemetry.History))
	}
}

func TestAllObjectiveRulesAndStickySustain(t *testing.T) {
	eng := NewEngine(testRegistry())
	m := model.MissionDefinition{
		ID:             "obj-test",
		Code:           "T1",
		GridCols:       50,
		GridRows:       20,
		BudgetPerHour:  250,
		SustainSeconds: 1.0,
		Traffic:        model.TrafficMix{Read: 120, Write: 30, Static: 100, FreightTruck: 30, Payment: 20, Attack: 60},
	}

	st := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
		{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		{ID: "cdn", Kind: model.NodeCDN, GridX: 4, GridY: 2, Tier: 1},
		{ID: "gw", Kind: model.NodeGateway, GridX: 4, GridY: 5, Tier: 1},
		{ID: "lb", Kind: model.NodeLoadBalancer, GridX: 7, GridY: 6, Tier: 1},
		{ID: "app1", Kind: model.NodeAppServer, GridX: 10, GridY: 5, Tier: 1},
		{ID: "app2", Kind: model.NodeAppServer, GridX: 10, GridY: 7, Tier: 1},
		{ID: "cache", Kind: model.NodeCache, GridX: 13, GridY: 5, Tier: 1},
		{ID: "sql", Kind: model.NodeSQLDB, GridX: 16, GridY: 5, Tier: 1, Config: &model.NodeConfig{ReplicationMode: "sync"}},
		{ID: "repl1", Kind: model.NodeReadReplica, GridX: 16, GridY: 7, Tier: 1},
		{ID: "repl2", Kind: model.NodeReadReplica, GridX: 16, GridY: 9, Tier: 1},
		{ID: "chnk", Kind: model.NodeChunker, GridX: 7, GridY: 3, Tier: 1},
		{ID: "q", Kind: model.NodeQueue, GridX: 10, GridY: 3, Tier: 1},
		{ID: "xcod", Kind: model.NodeTranscoder, GridX: 13, GridY: 3, Tier: 1},
		{ID: "blob", Kind: model.NodeObjectStorage, GridX: 16, GridY: 2, Tier: 1},
		{ID: "mon", Kind: model.NodeMonitor, GridX: 19, GridY: 5, Tier: 1},
	}, []model.BlueprintEdgeSpec{
		{From: "net", To: "cdn"},
		{From: "cdn", To: "blob"},
		{From: "net", To: "gw"},
		{From: "gw", To: "chnk"},
		{From: "chnk", To: "q"},
		{From: "q", To: "xcod"},
		{From: "xcod", To: "blob"},
		{From: "gw", To: "lb"},
		{From: "lb", To: "app1"},
		{From: "lb", To: "app2"},
		{From: "app1", To: "cache"},
		{From: "app2", To: "cache"},
		{From: "cache", To: "repl1"},
		{From: "cache", To: "repl2"},
		{From: "app1", To: "sql"},
		{From: "app2", To: "sql"},
	}, false)
	st.ChaosSurvivedCount = 2

	rules := []struct {
		name string
		rule model.ObjectiveRule
		want bool
	}{
		{"availability_min pass", model.ObjectiveRule{Kind: model.RuleAvailabilityMin, Threshold: 95}, true},
		{"p99_max pass", model.ObjectiveRule{Kind: model.RuleP99Max, Threshold: 250}, true},
		{"cost_max pass", model.ObjectiveRule{Kind: model.RuleCostMax, Threshold: 250}, true},
		{"cost_max fail", model.ObjectiveRule{Kind: model.RuleCostMax, Threshold: 10}, false},
		{"cache_hit_min pass", model.ObjectiveRule{Kind: model.RuleCacheHitMin, Threshold: 55}, true},
		{"cdn_offload_min pass", model.ObjectiveRule{Kind: model.RuleCdnOffloadMin, Threshold: 65}, true},
		{"chunked_freight_min pass", model.ObjectiveRule{Kind: model.RuleChunkedFreightMin, Threshold: 80}, true},
		{"blocked_attack_pct_min pass", model.ObjectiveRule{Kind: model.RuleBlockedAttackPctMin, Threshold: 85}, true},
		{"leaked_attack_max pass", model.ObjectiveRule{Kind: model.RuleLeakedAttackMax, Threshold: 5}, true},
		{"durability_min pass", model.ObjectiveRule{Kind: model.RuleDurabilityMin, Threshold: 99.5}, true},
		{"grade_in pass", model.ObjectiveRule{Kind: model.RuleGradeIn, AllowedGrades: []model.OverallGrade{model.GradeS, model.GradeA, model.GradeB}}, true},
		{"pillars_min pass", model.ObjectiveRule{Kind: model.RulePillarsMin, MinReliability: 70, MinScalability: 60}, true},
		{"chaos_survived_min pass", model.ObjectiveRule{Kind: model.RuleChaosSurvivedMin, MinCount: 2}, true},
		{"spof_max pass (1 lb)", model.ObjectiveRule{Kind: model.RuleSpofMax, Threshold: 1}, true},
		{"node_count_min pass", model.ObjectiveRule{Kind: model.RuleNodeCountMin, NodeKind: model.NodeMonitor, MinCount: 1}, true},
		{"all_kinds_present pass", model.ObjectiveRule{Kind: model.RuleAllKindsPresent, RequiredKinds: []model.NodeKind{model.NodeGateway, model.NodeCache, model.NodeSQLDB}}, true},
		{"path_sequence pass", model.ObjectiveRule{Kind: model.RulePathSequence, PathKinds: []model.NodeKind{model.NodeInternet, model.NodeAppServer, model.NodeSQLDB}}, true},
		{"edge_fanout_min pass", model.ObjectiveRule{Kind: model.RuleEdgeFanoutMin, FromKind: model.NodeLoadBalancer, ToKind: model.NodeAppServer, MinCount: 2}, true},
		{"edge_from_any_to pass", model.ObjectiveRule{Kind: model.RuleEdgeFromAnyTo, FromAny: []model.NodeKind{model.NodeDNS, model.NodeInternet}, ToKind: model.NodeCDN}, true},
		{"edge_from_to_any pass", model.ObjectiveRule{Kind: model.RuleEdgeFromToAny, FromKind: model.NodeGateway, ToAny: []model.NodeKind{model.NodeLoadBalancer, model.NodeAppServer}}, true},
		{"wired_target_count_min pass", model.ObjectiveRule{Kind: model.RuleWiredTargetCountMin, FromAny: []model.NodeKind{model.NodeCache, model.NodeAppServer, model.NodeSQLDB}, ToKind: model.NodeReadReplica, MinCount: 2}, true},
		{"compound_all pass", model.ObjectiveRule{Kind: model.RuleCompoundAll, SubRules: []model.ObjectiveRule{
			{Kind: model.RuleNodeCountMin, NodeKind: model.NodeSQLDB, MinCount: 1},
			{Kind: model.RuleDurabilityMin, Threshold: 99.5},
		}}, true},
		{"compound_all fail", model.ObjectiveRule{Kind: model.RuleCompoundAll, SubRules: []model.ObjectiveRule{
			{Kind: model.RuleNodeCountMin, NodeKind: model.NodeSQLDB, MinCount: 1},
			{Kind: model.RuleCostMax, Threshold: 1},
		}}, false},
	}

	for _, tc := range rules {
		t.Run(tc.name, func(t *testing.T) {
			mOne := m
			mOne.Objectives = []model.MissionObjective{{ID: "o", Label: tc.name, TargetText: "target", Rule: tc.rule}}
			evals := eng.EvaluateObjectives(st, mOne)
			if len(evals) != 1 || evals[0].Passed != tc.want {
				t.Errorf("rule %s: got passed=%v (text=%q), want %v", tc.name, evals[0].Passed, evals[0].CurrentText, tc.want)
			}
		})
	}

	// Test sustain decay (0.75*dt) and sticky missionComplete
	reg := testRegistry()
	mL1 := reg.Missions["L1"]
	l1State := eng.BuildMissionState(mL1, model.StackOnoraLightsail, nil, nil, true)
	// Step halfway (1.5s of 2.5s)
	for i := 0; i < 15; i++ {
		eng.Step(&l1State, mL1, 0.1)
	}
	if !approxEqual(l1State.SustainProgressSec, 1.5, 0.05) || l1State.MissionComplete {
		t.Fatalf("expected 1.5s sustain progress not yet complete, got %.2f complete=%v", l1State.SustainProgressSec, l1State.MissionComplete)
	}
	// Disconnect edges -> should decay at 0.75*dt!
	savedEdges := l1State.Edges
	l1State.Edges = nil
	eng.Step(&l1State, mL1, 0.1)
	if !approxEqual(l1State.SustainProgressSec, 1.5-0.075, 0.01) {
		t.Errorf("expected sustain decay by 0.075s to 1.425s, got %.3f", l1State.SustainProgressSec)
	}
	// Reconnect edges and finish sustain -> missionComplete becomes sticky!
	l1State.Edges = savedEdges
	completedEv := false
	for i := 0; i < 20; i++ {
		evs := eng.Step(&l1State, mL1, 0.1)
		for _, ev := range evs {
			if ev.Kind == model.EventMissionComplete {
				completedEv = true
			}
		}
	}
	if !l1State.MissionComplete || !completedEv {
		t.Fatalf("expected MissionComplete=true and EventMissionComplete emitted")
	}
	// Break edges again -> MissionComplete stays sticky!
	l1State.Edges = nil
	eng.Step(&l1State, mL1, 0.1)
	if !l1State.MissionComplete {
		t.Error("expected MissionComplete to remain sticky once met")
	}
}

func TestZeroCostDriftBetweenTelemetryAndDebrief(t *testing.T) {
	eng := NewEngine(testRegistry())
	m := testRegistry().Missions["L1"]

	// Include variant cost multipliers (l4-network 0.9x, serverless 0.9x, smart-client 0.85x) AND shardCount > 4!
	nodes := []model.BlueprintNodeSpec{
		{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		{ID: "lb", Kind: model.NodeLoadBalancer, GridX: 3, GridY: 5, Tier: 2, Config: &model.NodeConfig{LBMode: "l4-network"}},
		{ID: "app", Kind: model.NodeAppServer, GridX: 6, GridY: 5, Tier: 2, Config: &model.NodeConfig{ComputeMode: "serverless", DBPoolSize: 1}},
		{ID: "rt", Kind: model.NodeShardRouter, GridX: 9, GridY: 5, Tier: 1, Config: &model.NodeConfig{ShardRouterMode: "smart-client"}},
		{ID: "shrd", Kind: model.NodeShardedDB, GridX: 12, GridY: 5, Tier: 2, Config: &model.NodeConfig{ShardCount: 12}},
	}
	edges := []model.BlueprintEdgeSpec{
		{From: "net", To: "lb"},
		{From: "lb", To: "app"},
		{From: "app", To: "rt"},
		{From: "rt", To: "shrd"},
	}

	for _, activeStack := range model.AllStackProfileIDs() {
		resp, err := eng.Evaluate(model.EvaluateRequest{
			MissionID:    "L1",
			StackProfile: activeStack,
			Nodes:        nodes,
			Edges:        edges,
		})
		if err != nil {
			t.Fatalf("Evaluate(%s) error: %v", activeStack, err)
		}
		if len(resp.Debrief.StackComparisons) != 5 {
			t.Fatalf("expected 5 stack comparisons, got %d", len(resp.Debrief.StackComparisons))
		}
		matched := false
		for _, sc := range resp.Debrief.StackComparisons {
			if sc.StackID == activeStack {
				matched = true
				if !approxEqual(sc.CostPerHour, resp.State.Telemetry.CostPerHour, 0.001) {
					t.Errorf("cost drift on %s: telemetry=%.2f vs debrief=%.2f", activeStack, resp.State.Telemetry.CostPerHour, sc.CostPerHour)
				}
				if sc.DeltaCostPct != 0 {
					t.Errorf("expected 0%% delta on active stack %s, got %.1f%%", activeStack, sc.DeltaCostPct)
				}
			}
		}
		if !matched {
			t.Errorf("active stack %s missing from StackComparisons", activeStack)
		}

		// Verify dbPoolSize=1 hazard finding surfaced & Markdown summary generated cleanly
		foundPoolWarn := false
		for _, f := range resp.Debrief.KeyFindings {
			if strings.Contains(f.Title, "dbPoolSize") {
				foundPoolWarn = true
			}
		}
		if !foundPoolWarn {
			t.Error("expected dbPoolSize=1 deadlock finding in DebriefReport.KeyFindings")
		}
		if !strings.Contains(resp.Debrief.MarkdownSummary, m.Title) {
			t.Error("expected MarkdownSummary to contain mission title")
		}
	}
}
