package sim

import (
	"strings"
	"testing"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func TestChaosAllFiveTypes(t *testing.T) {
	eng := NewEngine(testRegistry())

	mission := model.MissionDefinition{
		ID:       "chaos-lab",
		Code:     "09",
		GridCols: 50,
		GridRows: 20,
		Traffic:  model.TrafficMix{Read: 100, Write: 40, Celebrity: 50, FreightTruck: 20, Attack: 30},
		StarterNodes: []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		},
	}

	buildRedundant := func() model.SimulationState {
		return eng.BuildMissionState(mission, model.StackGoReactStd, []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "vip", Kind: model.NodeCelebritySource, GridX: 1, GridY: 8, Locked: true},
			{ID: "lb1", Kind: model.NodeLoadBalancer, GridX: 4, GridY: 4, Tier: 1},
			{ID: "lb2", Kind: model.NodeLoadBalancer, GridX: 4, GridY: 6, Tier: 1},
			{ID: "app1", Kind: model.NodeAppServer, GridX: 7, GridY: 4, Tier: 1},
			{ID: "app2", Kind: model.NodeAppServer, GridX: 7, GridY: 6, Tier: 1},
			{ID: "sql", Kind: model.NodeSQLDB, GridX: 11, GridY: 5, Tier: 2},
			{ID: "mon", Kind: model.NodeMonitor, GridX: 11, GridY: 8, Tier: 1},
		}, []model.BlueprintEdgeSpec{
			{From: "net", To: "lb1"},
			{From: "net", To: "lb2"},
			{From: "lb1", To: "app1"},
			{From: "lb1", To: "app2"},
			{From: "lb2", To: "app1"},
			{From: "lb2", To: "app2"},
			{From: "app1", To: "sql"},
			{From: "app2", To: "sql"},
		}, false)
	}

	t.Run("celebrity_spike applies exact 2.2x multiplier and honest copy", func(t *testing.T) {
		st := buildRedundant()
		ev, simEvs := eng.TriggerChaos(&st, mission, model.ChaosCelebritySpike)
		if ev.Type != model.ChaosCelebritySpike || ev.DurationSeconds != 12 {
			t.Fatalf("unexpected chaos event: %+v", ev)
		}
		if !strings.Contains(ev.Title, "2.2") {
			t.Errorf("expected honest 2.2x copy in title, got %q", ev.Title)
		}
		if len(simEvs) == 0 {
			t.Error("expected chaos SimEvents emitted")
		}
		mix := eng.EffectiveTrafficMix(st, mission)
		if !approxEqual(mix.Read, 100*2.2, 0.01) || !approxEqual(mix.Celebrity, 50*2.2, 0.01) {
			t.Errorf("expected exact 2.2x on read/celebrity, got read=%.1f celeb=%.1f", mix.Read, mix.Celebrity)
		}
		if !approxEqual(mix.Write, 40, 0.01) {
			t.Errorf("write traffic should not scale on celebrity_spike, got %.1f", mix.Write)
		}
	})

	t.Run("ddos_wave adds +180 attack", func(t *testing.T) {
		st := buildRedundant()
		ev, _ := eng.TriggerChaos(&st, mission, model.ChaosDDoSWave)
		if ev.DurationSeconds != 12 {
			t.Errorf("expected 12s duration, got %.1f", ev.DurationSeconds)
		}
		mix := eng.EffectiveTrafficMix(st, mission)
		if !approxEqual(mix.Attack, 30+180, 0.01) {
			t.Errorf("expected attack=210, got %.1f", mix.Attack)
		}
	})

	t.Run("freight_surge adds +70 freight", func(t *testing.T) {
		st := buildRedundant()
		ev, _ := eng.TriggerChaos(&st, mission, model.ChaosFreightSurge)
		if ev.DurationSeconds != 12 {
			t.Errorf("expected 12s duration, got %.1f", ev.DurationSeconds)
		}
		mix := eng.EffectiveTrafficMix(st, mission)
		if !approxEqual(mix.FreightTruck, 20+70, 0.01) {
			t.Errorf("expected freight_truck=90, got %.1f", mix.FreightTruck)
		}
	})

	t.Run("node_crash knocks preferred node down and auto-heals with monitor", func(t *testing.T) {
		st := buildRedundant()
		ev, _ := eng.TriggerChaos(&st, mission, model.ChaosNodeCrash)
		if ev.DurationSeconds != 10 || ev.TargetNodeID == "" {
			t.Fatalf("expected 10s node_crash with target, got %+v", ev)
		}
		var crashed model.CityNode
		for _, n := range st.Nodes {
			if n.ID == ev.TargetNodeID {
				crashed = n
			}
		}
		if crashed.Status != model.StatusDown || crashed.Health != 0 {
			t.Errorf("expected victim down with 0 health, got status=%s health=%.1f", crashed.Status, crashed.Health)
		}
		// Step 1 tick -> enters repairing with AUTO-HEAL
		evs := eng.Step(&st, mission, 0.04)
		foundAutoHeal := false
		for _, se := range evs {
			if se.Kind == model.EventRepair && se.Label == "AUTO-HEAL" {
				foundAutoHeal = true
			}
		}
		if !foundAutoHeal {
			t.Errorf("expected AUTO-HEAL repair event with monitor present, got %+v", evs)
		}
		// Step 4 seconds -> monitor heals at 0.28/s (0.05 + 4*0.28 > 1.0) -> ONLINE!
		for i := 0; i < 40; i++ {
			eng.Step(&st, mission, 0.1)
		}
		for _, n := range st.Nodes {
			if n.ID == ev.TargetNodeID && n.Status != model.StatusHealthy {
				t.Errorf("expected victim to finish monitor auto-heal within 4s, got status=%s progress=%.2f", n.Status, n.RepairProgress)
			}
		}
		if st.Telemetry.RepairedCount < 1 {
			t.Errorf("expected RepairedCount >= 1, got %d", st.Telemetry.RepairedCount)
		}
	})

	t.Run("region_brownout severs up to 2 wires, drops 1 node to 45%, and restores on expiry", func(t *testing.T) {
		st := buildRedundant()
		ev, _ := eng.TriggerChaos(&st, mission, model.ChaosRegionBrownout)
		if ev.DurationSeconds != 12 {
			t.Errorf("expected 12s duration, got %.1f", ev.DurationSeconds)
		}
		if len(ev.SeveredEdgeIDs) != 2 {
			t.Errorf("expected 2 severed edges on redundant topology, got %d", len(ev.SeveredEdgeIDs))
		}
		foundBrownoutNode := false
		for _, n := range st.Nodes {
			if n.ID == ev.TargetNodeID && approxEqual(n.Health, 45, 0.01) {
				foundBrownoutNode = true
			}
		}
		if !foundBrownoutNode {
			t.Errorf("expected target node %q at 45%% health", ev.TargetNodeID)
		}

		// Step past 12s -> brownout expires and wires restore!
		for i := 0; i < 130; i++ {
			eng.Step(&st, mission, 0.1)
		}
		for _, edge := range st.Edges {
			if edge.Severed {
				t.Errorf("expected edge %q restored after brownout expiry", edge.ID)
			}
		}
	})
}

func TestManualRepairNodeAndOverloadHealth(t *testing.T) {
	eng := NewEngine(testRegistry())
	m := model.MissionDefinition{
		ID:       "repair-test",
		GridCols: 50,
		GridRows: 20,
		Traffic:  model.TrafficMix{Read: 260}, // overloads single Lv1 app_server (cap 140)
	}
	st := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
		{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		{ID: "app", Kind: model.NodeAppServer, GridX: 5, GridY: 5, Tier: 1},
		{ID: "sql", Kind: model.NodeSQLDB, GridX: 9, GridY: 5, Tier: 3},
	}, []model.BlueprintEdgeSpec{
		{From: "net", To: "app"},
		{From: "app", To: "sql"},
	}, false)

	// Step heavily under overload -> health drains down to 40% floor, never below 40!
	for i := 0; i < 120; i++ {
		eng.Step(&st, m, 0.1)
	}
	var app model.CityNode
	for _, n := range st.Nodes {
		if n.ID == "app" {
			app = n
		}
	}
	if app.Health < 40 || app.Health > 41 {
		t.Errorf("expected overload health to hit 40%% floor, got %.1f%%", app.Health)
	}

	// Repairing the stressed 40%-health app boosts its health by +55 -> 95%
	repairedStressed, appAfter, _ := eng.RepairNode(&st, m, "app")
	if !repairedStressed || appAfter == nil || appAfter.Health < 95 {
		t.Fatalf("expected stressed node health boost to >=95%%, got repaired=%v node=%+v", repairedStressed, appAfter)
	}

	// Crash a node and test manual RepairNode (+0.55 per click -> 2 clicks to full ONLINE!)
	crashEv, _ := eng.TriggerChaos(&st, m, model.ChaosNodeCrash)
	if crashEv.TargetNodeID == "" {
		t.Fatal("expected node_crash to select a target node")
	}
	victimID := crashEv.TargetNodeID

	repaired1, node1, evs1 := eng.RepairNode(&st, m, victimID)
	if !repaired1 || node1 == nil || node1.Status != model.StatusRepairing || !approxEqual(node1.RepairProgress, 0.55, 0.01) {
		t.Fatalf("first RepairNode click on %s: repaired=%v node=%+v", victimID, repaired1, node1)
	}
	if len(evs1) == 0 || evs1[0].Kind != model.EventRepair {
		t.Errorf("expected EventRepair on first click, got %+v", evs1)
	}

	repaired2, node2, evs2 := eng.RepairNode(&st, m, victimID)
	if !repaired2 || node2 == nil || node2.Health != 100 || node2.RepairProgress != 0 || node2.Status == model.StatusDown || node2.Status == model.StatusRepairing {
		t.Fatalf("second RepairNode click on %s should restore online/100%%, got repaired=%v node=%+v", victimID, repaired2, node2)
	}
	if len(evs2) == 0 || evs2[0].Kind != model.EventRepair || evs2[0].Label != "ONLINE" {
		t.Errorf("expected ONLINE EventRepair on second click, got %+v", evs2)
	}
}

func TestAutoChaosPausesWhenUnwiredAndCountsSurvival(t *testing.T) {
	eng := NewEngine(testRegistry())
	m := model.MissionDefinition{
		ID:       "L9",
		Code:     "09",
		GridCols: 50,
		GridRows: 20,
		Traffic:  model.TrafficMix{Read: 80},
		AutoChaos: &model.AutoChaosConfig{
			IntervalSec: 5,
			Types:       []model.ChaosEventType{model.ChaosDDoSWave},
		},
		StarterNodes: []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		},
	}

	// Unwired blank canvas -> auto-chaos must NOT fire
	unwired := eng.BuildMissionState(m, model.StackGoReactStd, nil, nil, false)
	for i := 0; i < 80; i++ {
		eng.Step(&unwired, m, 0.1)
	}
	if len(unwired.ActiveChaos) != 0 || unwired.AutoChaosElapsed != 0 {
		t.Errorf("expected auto-chaos paused with 0 edges, got active=%d elapsed=%.1f", len(unwired.ActiveChaos), unwired.AutoChaosElapsed)
	}

	// Wired resilient canvas -> auto-chaos fires at 5s and survives at 17s!
	wired := eng.BuildMissionState(m, model.StackGoReactStd, []model.BlueprintNodeSpec{
		{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
		{ID: "gw", Kind: model.NodeGateway, GridX: 4, GridY: 5, Tier: 1},
		{ID: "app", Kind: model.NodeAppServer, GridX: 7, GridY: 5, Tier: 1},
		{ID: "sql", Kind: model.NodeSQLDB, GridX: 10, GridY: 5, Tier: 1},
	}, []model.BlueprintEdgeSpec{
		{From: "net", To: "gw"},
		{From: "gw", To: "app"},
		{From: "app", To: "sql"},
	}, false)

	sawChaos := false
	for i := 0; i < 180; i++ {
		eng.Step(&wired, m, 0.1)
		if len(wired.ActiveChaos) > 0 {
			sawChaos = true
		}
	}
	if !sawChaos {
		t.Fatal("expected auto-chaos to trigger once wired")
	}
	if wired.ChaosSurvivedCount < 1 {
		t.Errorf("expected ChaosSurvivedCount >= 1 after surviving ddos_wave, got %d", wired.ChaosSurvivedCount)
	}
}
