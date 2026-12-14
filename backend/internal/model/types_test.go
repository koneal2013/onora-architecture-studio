package model

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestEnumCardinalsAndValidation(t *testing.T) {
	if got := len(AllNodeKinds()); got != 19 {
		t.Fatalf("expected 19 canonical NodeKinds, got %d", got)
	}
	for _, k := range AllNodeKinds() {
		if !IsValidNodeKind(k) {
			t.Fatalf("expected node kind %q to be valid", k)
		}
	}
	if IsValidNodeKind("unknown_kind") {
		t.Fatalf("expected unknown_kind to be invalid")
	}

	if got := len(AllPacketKinds()); got != 9 {
		t.Fatalf("expected 9 canonical PacketKinds, got %d", got)
	}
	for _, p := range AllPacketKinds() {
		if !IsValidPacketKind(p) {
			t.Fatalf("expected packet kind %q to be valid", p)
		}
	}
	if IsValidPacketKind("bogus") {
		t.Fatalf("expected bogus packet kind to be invalid")
	}

	if got := len(AllStackProfileIDs()); got != 5 {
		t.Fatalf("expected 5 canonical StackProfiles, got %d", got)
	}
	for _, s := range AllStackProfileIDs() {
		if !IsValidStackProfile(s) {
			t.Fatalf("expected stack profile %q to be valid", s)
		}
	}

	if got := len(AllIacStackIDs()); got != 5 {
		t.Fatalf("expected 5 canonical IaC stacks, got %d", got)
	}
	for _, s := range AllIacStackIDs() {
		if !IsValidIacStack(s) {
			t.Fatalf("expected IaC stack %q to be valid", s)
		}
	}

	if got := len(ScoredMissionIDs()); got != 14 {
		t.Fatalf("expected 14 scored missions, got %d", got)
	}
}

func TestJSONRoundTripCoreContracts(t *testing.T) {
	frame := SimFrame{
		Seq:                42,
		ServerTimeMs:       1765680000000,
		SessionID:          "sess-abc",
		MissionID:          "boss-concierge",
		StackProfile:       StackOnoraLightsail,
		GridCols:           50,
		GridRows:           20,
		Running:            true,
		Speed:              2,
		SolutionMode:       false,
		SustainProgressSec: 1.8,
		MissionComplete:    false,
		ChaosSurvivedCount: 1,
		SandboxTraffic: TrafficMix{
			Read:         180,
			Write:        90,
			Static:       40,
			FreightTruck: 12,
			Realtime:     60,
			Celebrity:    25,
			Payment:      160,
			Attack:       120,
		},
		Nodes: []CityNode{
			{
				ID:              "gw-1",
				Kind:            NodeGateway,
				GridX:           8,
				GridY:           10,
				Label:           "Clinic Auth GW",
				Tier:            2,
				Health:          100,
				Status:          StatusHealthy,
				LoadRatio:       0.62,
				AcceptRatio:     1.0,
				OfferedQps:      550,
				EffectiveCapQps: 1575,
				EffectiveLatMs:  9,
				Config: NodeConfig{
					GatewayMode:  "sliding-window",
					RateLimitRps: 750,
				},
			},
			{
				ID:     "app-1",
				Kind:   NodeAppServer,
				GridX:  14,
				GridY:  10,
				Tier:   2,
				Health: 100,
				Status: StatusHealthy,
				Config: NodeConfig{
					ComputeMode: "containers",
					DBPoolSize:  30,
				},
			},
			{
				ID:     "shrd-1",
				Kind:   NodeShardedDB,
				GridX:  22,
				GridY:  10,
				Tier:   2,
				Health: 100,
				Status: StatusHealthy,
				Config: NodeConfig{
					StorageEngine: "lsm-tree",
					ShardMode:     "consistent-hash",
					ShardCount:    8,
					DBPoolSize:    120,
				},
			},
		},
		Edges: []CityEdge{
			{
				ID:                 "gw-1__app-1",
				From:               "gw-1",
				To:                 "app-1",
				Utilization:        0.54,
				EdgeQps:            430,
				ActivePackets:      12,
				DominantPacketKind: PacketPayment,
				PacketBreakdown: map[PacketKind]float64{
					PacketRead:    180,
					PacketWrite:   90,
					PacketPayment: 160,
				},
			},
		},
		ActiveChaos: []ActiveChaosEvent{
			{
				ID:               "chaos-1",
				Type:             ChaosDDoSWave,
				Title:            "Credential Stuffing Wave",
				Description:      "+180 req/s abuse wave probing /query",
				RemainingSeconds: 8.5,
				DurationSeconds:  12,
			},
		},
		Events: []SimEvent{
			{
				ID:          "ev-1",
				Kind:        EventBlock,
				NodeID:      "gw-1",
				GridX:       8,
				GridY:       10,
				Label:       "BLOCKED",
				TimestampMs: 1765680000000,
			},
		},
		Telemetry: TelemetrySnapshot{
			ElapsedSec:           14.4,
			IncomingQps:          550,
			DeliveredQps:         430,
			BlockedAttackQps:     120,
			P50LatencyMs:         34,
			P99LatencyMs:         96,
			AvailabilityPct:      99.8,
			AvailabilityNines:    "99.8%",
			DurabilityPct:        99.95,
			CostPerHour:          142.5,
			ReliabilityScore:     94,
			AvailabilityScore:    96,
			ScalabilityScore:     91,
			MaintainabilityScore: 88,
			OverallGrade:         GradeS,
			ConsistencyPosture:   PostureHybrid,
			SpofNodes:            []string{},
			History: []TelemetryPoint{
				{TimeSec: 14, Qps: 430, P99Ms: 96, Availability: 99.8, ErrorRate: 0.2},
			},
		},
		Objectives: []ObjectiveEvaluation{
			{
				ID:          "obj-durability",
				Label:       "Zero-loss booking & Stripe durability",
				Detail:      "Use sync PostgreSQL 16 + gateway protection",
				Passed:      true,
				CurrentText: "99.95%",
				TargetText:  ">= 99.5%",
			},
		},
	}

	raw, err := json.Marshal(frame)
	if err != nil {
		t.Fatalf("marshal SimFrame: %v", err)
	}

	var decoded SimFrame
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal SimFrame: %v", err)
	}

	if !reflect.DeepEqual(frame, decoded) {
		t.Fatalf("SimFrame JSON round-trip mismatch:\nwant: %+v\ngot:  %+v", frame, decoded)
	}
}

func TestJSONRoundTripEvaluateAndDebrief(t *testing.T) {
	req := EvaluateRequest{
		MissionID:    "L7",
		StackProfile: StackAWS,
		Nodes: []BlueprintNodeSpec{
			{
				ID:    "gw-1",
				Kind:  NodeGateway,
				GridX: 10,
				GridY: 10,
				Tier:  1,
				Config: &NodeConfig{
					GatewayMode:  "token-bucket",
					RateLimitRps: 750,
				},
			},
		},
		Edges: []BlueprintEdgeSpec{{From: "inet-1", To: "gw-1"}},
	}

	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("marshal EvaluateRequest: %v", err)
	}
	var gotReq EvaluateRequest
	if err := json.Unmarshal(raw, &gotReq); err != nil {
		t.Fatalf("unmarshal EvaluateRequest: %v", err)
	}
	if !reflect.DeepEqual(req, gotReq) {
		t.Fatalf("EvaluateRequest mismatch")
	}

	snapshot := DesignSnapshot{
		ID:           "snap-01",
		Title:        "Onora Care Portal HA",
		MissionID:    "L9",
		StackProfile: StackOnoraLightsail,
		GridCols:     50,
		GridRows:     20,
		Nodes:        req.Nodes,
		Edges:        req.Edges,
		CreatedAt:    "2026-07-15T14:00:00Z",
	}
	snapRaw, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal DesignSnapshot: %v", err)
	}
	var gotSnap DesignSnapshot
	if err := json.Unmarshal(snapRaw, &gotSnap); err != nil {
		t.Fatalf("unmarshal DesignSnapshot: %v", err)
	}
	if !reflect.DeepEqual(snapshot, gotSnap) {
		t.Fatalf("DesignSnapshot mismatch")
	}
}
