package sim

import (
	"errors"
	"math"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func TestValidateDesign(t *testing.T) {
	reg := testRegistry()
	eng := NewEngine(reg)
	mL1 := reg.Missions["L1"]
	mL1.UnlockedKinds = []model.NodeKind{model.NodeAppServer, model.NodeSQLDB, model.NodeGateway, model.NodeShardedDB, model.NodeChunker}

	validBase := model.SavedMissionDesign{
		MissionID: "L1",
		Nodes: []model.BlueprintNodeSpec{
			{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
			{ID: "app", Kind: model.NodeAppServer, GridX: 5, GridY: 5, Tier: 1},
			{ID: "db", Kind: model.NodeSQLDB, GridX: 9, GridY: 5, Tier: 1},
		},
		Edges: []model.BlueprintEdgeSpec{
			{From: "net", To: "app"},
			{From: "app", To: "db"},
		},
	}

	t.Run("valid design passes cleanly", func(t *testing.T) {
		clean, warnings, err := eng.ValidateDesign(mL1, validBase, 50, 20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(warnings) != 0 {
			t.Errorf("expected 0 warnings, got %v", warnings)
		}
		if len(clean.Nodes) != 3 || len(clean.Edges) != 2 {
			t.Errorf("unexpected counts: nodes=%d edges=%d", len(clean.Nodes), len(clean.Edges))
		}
	})

	t.Run("numeric knobs clamped with warnings", func(t *testing.T) {
		d := model.SavedMissionDesign{
			MissionID: "L1",
			Nodes: []model.BlueprintNodeSpec{
				{ID: "net", Kind: model.NodeInternet, GridX: 1, GridY: 5, Locked: true},
				{ID: "gw", Kind: model.NodeGateway, GridX: 3, GridY: 5, Config: &model.NodeConfig{RateLimitRps: 9999}},
				{ID: "app", Kind: model.NodeAppServer, GridX: 5, GridY: 5, Config: &model.NodeConfig{DBPoolSize: 250}},
				{ID: "shrd", Kind: model.NodeShardedDB, GridX: 8, GridY: 5, Config: &model.NodeConfig{ShardCount: 32, DBPoolSize: 3}},
				{ID: "chnk", Kind: model.NodeChunker, GridX: 11, GridY: 5, Config: &model.NodeConfig{ChunkFactor: 9}},
			},
			Edges: []model.BlueprintEdgeSpec{
				{From: "net", To: "gw"},
				{From: "net", To: "gw"}, // duplicate removed with warning
			},
		}
		clean, warnings, err := eng.ValidateDesign(mL1, d, 50, 20)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(warnings) < 5 {
			t.Errorf("expected clamping + duplicate edge warnings, got %v", warnings)
		}
		if clean.Nodes[1].Config.RateLimitRps != 2000 {
			t.Errorf("expected rateLimitRps clamped to 2000, got %d", clean.Nodes[1].Config.RateLimitRps)
		}
		if clean.Nodes[2].Config.DBPoolSize != 100 {
			t.Errorf("expected app dbPoolSize clamped to 100, got %d", clean.Nodes[2].Config.DBPoolSize)
		}
		if clean.Nodes[3].Config.ShardCount != 16 || clean.Nodes[3].Config.DBPoolSize != 10 {
			t.Errorf("expected shardCount=16, dbPoolSize=10, got %+v", clean.Nodes[3].Config)
		}
		if clean.Nodes[4].Config.ChunkFactor != 6 {
			t.Errorf("expected chunkFactor=6, got %d", clean.Nodes[4].Config.ChunkFactor)
		}
		if len(clean.Edges) != 1 {
			t.Errorf("expected duplicate edge removed, got %d edges", len(clean.Edges))
		}
	})

	rejectCases := []struct {
		name   string
		mutate func(d *model.SavedMissionDesign)
	}{
		{"empty nodes", func(d *model.SavedMissionDesign) { d.Nodes = nil }},
		{"out of bounds X", func(d *model.SavedMissionDesign) { d.Nodes[1].GridX = 50 }},
		{"negative Y", func(d *model.SavedMissionDesign) { d.Nodes[1].GridY = -1 }},
		{"overlapping tile", func(d *model.SavedMissionDesign) { d.Nodes[2].GridX, d.Nodes[2].GridY = 5, 5 }},
		{"duplicate id", func(d *model.SavedMissionDesign) { d.Nodes[2].ID = "app" }},
		{"disallowed kind", func(d *model.SavedMissionDesign) { d.Nodes[1].Kind = model.NodeWSGateway }},
		{"source upgraded tier 2", func(d *model.SavedMissionDesign) { d.Nodes[0].Tier = 2 }},
		{"missing locked starter", func(d *model.SavedMissionDesign) { d.Nodes = d.Nodes[1:] }},
		{"starter unlocked", func(d *model.SavedMissionDesign) { d.Nodes[0].Locked = false }},
		{"non-starter locked", func(d *model.SavedMissionDesign) { d.Nodes[1].Locked = true }},
		{"self-loop edge", func(d *model.SavedMissionDesign) { d.Edges = append(d.Edges, model.BlueprintEdgeSpec{From: "app", To: "app"}) }},
		{"dangling edge target", func(d *model.SavedMissionDesign) { d.Edges = append(d.Edges, model.BlueprintEdgeSpec{From: "app", To: "ghost"}) }},
		{"invalid config enum", func(d *model.SavedMissionDesign) { d.Nodes[2].Config = &model.NodeConfig{StorageEngine: "nosql-magic"} }},
		{"negative sandboxTraffic", func(d *model.SavedMissionDesign) { d.SandboxTraffic = &model.TrafficMix{Read: -5} }},
		{"NaN sandboxTraffic", func(d *model.SavedMissionDesign) { d.SandboxTraffic = &model.TrafficMix{Read: math.NaN()} }},
		{"placement cap exceeded", func(d *model.SavedMissionDesign) {
			d.Nodes = append(d.Nodes,
				model.BlueprintNodeSpec{ID: "db2", Kind: model.NodeSQLDB, GridX: 10, GridY: 5},
				model.BlueprintNodeSpec{ID: "db3", Kind: model.NodeSQLDB, GridX: 11, GridY: 5},
			)
		}},
	}

	for _, tc := range rejectCases {
		t.Run("reject "+tc.name, func(t *testing.T) {
			d := model.SavedMissionDesign{
				MissionID: validBase.MissionID,
				Nodes:     append([]model.BlueprintNodeSpec(nil), validBase.Nodes...),
				Edges:     append([]model.BlueprintEdgeSpec(nil), validBase.Edges...),
			}
			tc.mutate(&d)
			_, _, err := eng.ValidateDesign(mL1, d, 50, 20)
			if !errors.Is(err, ErrInvalidDesign) {
				t.Errorf("expected ErrInvalidDesign for %s, got %v", tc.name, err)
			}
		})
	}
}

func TestSessionManagerLifecycleControlsAndRaceSafety(t *testing.T) {
	reg := testRegistry()
	eng := NewEngine(reg)
	mgr := NewSessionManager(eng)
	defer mgr.CloseAll()

	baseGoroutines := runtime.NumGoroutine()

	snap, err := mgr.Create(model.CreateSessionRequest{
		MissionID:    "L1",
		StackProfile: model.StackOnoraLightsail,
		SolutionMode: true,
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if mgr.ActiveCount() != 1 {
		t.Fatalf("expected ActiveCount=1, got %d", mgr.ActiveCount())
	}

	gotSnap, ok := mgr.Get(snap.SessionID)
	if !ok || gotSnap.SessionID != snap.SessionID {
		t.Fatalf("Get failed: ok=%v", ok)
	}

	// Subscribe and receive initial frame + live 10 Hz tick frames
	initial, ch, unsub, ok := mgr.Subscribe(snap.SessionID)
	if !ok || initial.SessionID != snap.SessionID {
		t.Fatalf("Subscribe failed")
	}
	defer func() {
		// Verify unsubscribe is idempotent
		unsub()
		unsub()
	}()

	select {
	case frame, open := <-ch:
		if !open {
			t.Fatal("channel closed unexpectedly")
		}
		if frame.Seq <= initial.Seq {
			t.Errorf("expected incrementing seq, got initial=%d frame=%d", initial.Seq, frame.Seq)
		}
	case <-time.After(600 * time.Millisecond):
		t.Fatal("timed out waiting for live 10 Hz SSE frame")
	}

	// Exercise all 8 Control actions
	if _, err := mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlPause}); err != nil {
		t.Fatalf("pause failed: %v", err)
	}
	if _, err := mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlSetSpeed, Speed: 4}); err != nil {
		t.Fatalf("set_speed failed: %v", err)
	}
	if _, err := mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlSetStack, StackProfile: model.StackAWS}); err != nil {
		t.Fatalf("set_stack failed: %v", err)
	}
	if _, err := mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlReset}); err != nil {
		t.Fatalf("reset failed: %v", err)
	}
	if _, err := mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlLoadSolution}); err != nil {
		t.Fatalf("load_solution failed: %v", err)
	}
	if _, err := mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlPlay}); err != nil {
		t.Fatalf("play failed: %v", err)
	}

	// Trigger node crash -> UpdateTopology preserves crashed health -> RepairNode twice heals it
	chaosResp, err := mgr.TriggerChaos(snap.SessionID, model.ChaosNodeCrash)
	if err != nil || chaosResp.Event.TargetNodeID == "" {
		t.Fatalf("TriggerChaos failed: err=%v resp=%+v", err, chaosResp)
	}
	victimID := chaosResp.Event.TargetNodeID

	// Pause briefly so auto-heal doesn't finish before we check RepairNode
	_, _ = mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlPause})
	// Update topology moving a node slightly -> victim retains down/repairing status
	topoNodes := make([]model.BlueprintNodeSpec, 0, len(chaosResp.State.Nodes))
	for _, n := range chaosResp.State.Nodes {
		cfg := n.Config
		topoNodes = append(topoNodes, model.BlueprintNodeSpec{
			ID: n.ID, Kind: n.Kind, GridX: n.GridX, GridY: n.GridY, Tier: n.Tier, Locked: n.Locked, Label: n.Label, Config: &cfg,
		})
	}
	topoEdges := make([]model.BlueprintEdgeSpec, 0, len(chaosResp.State.Edges))
	for _, e := range chaosResp.State.Edges {
		topoEdges = append(topoEdges, model.BlueprintEdgeSpec{From: e.From, To: e.To})
	}
	if _, err := mgr.UpdateTopology(snap.SessionID, model.UpdateTopologyRequest{Nodes: topoNodes, Edges: topoEdges}); err != nil {
		t.Fatalf("UpdateTopology failed: %v", err)
	}

	rep1, err := mgr.RepairNode(snap.SessionID, victimID)
	if err != nil || !rep1.Repaired {
		t.Fatalf("RepairNode 1 failed: err=%v rep=%+v", err, rep1)
	}
	rep2, err := mgr.RepairNode(snap.SessionID, victimID)
	if err != nil || !rep2.Repaired || rep2.Node == nil || rep2.Node.Status != model.StatusHealthy {
		t.Fatalf("RepairNode 2 expected healthy, got err=%v rep=%+v", err, rep2)
	}

	// Switch to sandbox & set_traffic
	switchResp, err := mgr.Control(snap.SessionID, model.SessionControlRequest{
		Action:    model.ControlSwitchMission,
		MissionID: "sandbox",
	})
	if err != nil || switchResp.State.MissionID != "sandbox" {
		t.Fatalf("switch_mission failed: err=%v", err)
	}
	trafficResp, err := mgr.Control(snap.SessionID, model.SessionControlRequest{
		Action:         model.ControlSetTraffic,
		SandboxTraffic: &model.TrafficMix{Read: 500, Write: 100},
	})
	if err != nil || !approxEqual(trafficResp.State.Telemetry.IncomingQps, 600, 0.5) {
		t.Fatalf("set_traffic failed: err=%v qps=%.1f", err, trafficResp.State.Telemetry.IncomingQps)
	}

	// Concurrent stress test under -race
	_, _ = mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlPlay})
	var wg sync.WaitGroup
	for g := 0; g < 6; g++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, subCh, subUnsub, ok := mgr.Subscribe(snap.SessionID)
			if !ok {
				return
			}
			defer subUnsub()
			for i := 0; i < 8; i++ {
				_, _ = mgr.Get(snap.SessionID)
				if idx%2 == 0 {
					_, _ = mgr.Control(snap.SessionID, model.SessionControlRequest{Action: model.ControlSetSpeed, Speed: 2})
				} else {
					_, _ = mgr.TriggerChaos(snap.SessionID, model.ChaosDDoSWave)
				}
				select {
				case <-subCh:
				default:
				}
				time.Sleep(5 * time.Millisecond)
			}
		}(g)
	}
	wg.Wait()

	// Clean delete & verify goroutines do not leak
	if !mgr.Delete(snap.SessionID) {
		t.Fatal("expected Delete to return true")
	}
	if mgr.Delete(snap.SessionID) {
		t.Fatal("expected second Delete to return false")
	}
	if mgr.ActiveCount() != 0 {
		t.Fatalf("expected ActiveCount=0, got %d", mgr.ActiveCount())
	}

	// Allow runtime scheduler to settle and verify no goroutine leak.
	time.Sleep(30 * time.Millisecond)
	afterGoroutines := runtime.NumGoroutine()
	if afterGoroutines > baseGoroutines+2 {
		t.Errorf("possible goroutine leak: before=%d after=%d", baseGoroutines, afterGoroutines)
	}
}
