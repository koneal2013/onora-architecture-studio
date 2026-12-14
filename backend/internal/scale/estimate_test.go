package scale

import (
	"math"
	"strings"
	"testing"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func TestPresetsAndNationalScaleMath(t *testing.T) {
	presets := Presets()
	if len(presets) != 4 {
		t.Fatalf("expected 4 presets, got %d", len(presets))
	}
	byID := map[string]model.ScalePreset{}
	for _, p := range presets {
		byID[p.ID] = p
	}
	for _, id := range []string{"clinic-10k", "network-100k", "national-1m", "peak-2x"} {
		if _, ok := byID[id]; !ok {
			t.Fatalf("missing preset %q", id)
		}
	}

	// National 1M: 1M * 20 * 5 / 86400 = 1157.407 -> ceil 1158 req/s
	nat := Compute(byID["national-1m"].Input)
	if nat.RequestsPerDay != 20_000_000 {
		t.Fatalf("expected 20M req/day, got %.0f", nat.RequestsPerDay)
	}
	if nat.PeakQps != 1158 {
		t.Fatalf("expected 1158 peak QPS, got %.0f", nat.PeakQps)
	}
	if nat.PeakReadQps+nat.PeakWriteQps != nat.PeakQps {
		t.Fatalf("read+write does not sum to peak QPS: %.0f + %.0f != %.0f", nat.PeakReadQps, nat.PeakWriteQps, nat.PeakQps)
	}
	mixSum := nat.PeakTrafficMix.Read + nat.PeakTrafficMix.Write + nat.PeakTrafficMix.Static + nat.PeakTrafficMix.FreightTruck
	if mixSum != nat.PeakQps {
		t.Fatalf("mixed-clinic peak mix sum %.0f != %.0f", mixSum, nat.PeakQps)
	}
	if nat.PeakTrafficMix.Static <= nat.PeakTrafficMix.Read {
		t.Fatalf("expected 60%% static share > 40%% read share, got static=%.0f read=%.0f", nat.PeakTrafficMix.Static, nat.PeakTrafficMix.Read)
	}

	// 2x Peak: 2M * 20 * 5 / 86400 = 2314.814 -> ceil 2315 req/s
	twoX := Compute(byID["peak-2x"].Input)
	if twoX.PeakQps != 2315 {
		t.Fatalf("expected 2315 peak QPS, got %.0f", twoX.PeakQps)
	}
}

func TestPortalAPIWorkloadHasZeroStaticAndFreight(t *testing.T) {
	in := DefaultInput()
	in.Profile = model.ScalePortalAPI
	res := Compute(in)
	if res.PeakTrafficMix.Static != 0 || res.PeakTrafficMix.FreightTruck != 0 {
		t.Fatalf("portal-api should have 0 static and 0 freight, got %+v", res.PeakTrafficMix)
	}
	if res.PeakTrafficMix.Read+res.PeakTrafficMix.Write != res.PeakQps {
		t.Fatalf("portal-api mix should sum to peakQps")
	}
}

func TestValidationRejectsInvalidInputs(t *testing.T) {
	resp := EvaluateRequest(model.ScaleEstimateRequest{
		Input: model.ScaleEstimateInput{
			DailyUsers:            0,
			RequestsPerUserPerDay: 20000,
			PeakMultiplier:        math.NaN(),
			ReadPercent:           120,
			Profile:               "unknown",
		},
	})
	if resp.IsValid {
		t.Fatalf("expected invalid response")
	}
	if len(resp.Errors) != 5 {
		t.Fatalf("expected 5 field errors, got %d: %+v", len(resp.Errors), resp.Errors)
	}
	if resp.FirstError == "" {
		t.Fatalf("expected non-empty firstError")
	}
}

func TestDiagnoseAndBaselineDelta(t *testing.T) {
	nodes := []model.CityNode{
		{ID: "sql1", Kind: model.NodeSQLDB, LoadRatio: 1.32, Status: model.StatusStressed},
		{ID: "app1", Kind: model.NodeAppServer, LoadRatio: 0.65, Status: model.StatusHealthy},
	}
	edges := []model.CityEdge{{ID: "e1", From: "app1", To: "sql1"}}
	tel := &model.TelemetrySnapshot{
		DeliveredQps:     920,
		P99LatencyMs:     285,
		AvailabilityPct:  93.5,
		CostPerHour:      145.5,
		OverallGrade:     model.GradeC,
		BottleneckNodeID: "sql1",
	}
	baseline := &model.ScaleBaselineSnapshot{
		Label:           "1M Baseline",
		PeakQps:         1158,
		DeliveredQps:    1150,
		P99LatencyMs:    110,
		AvailabilityPct: 99.6,
		CostPerHour:     120.0,
		Grade:           "A",
	}

	resp := EvaluateRequest(model.ScaleEstimateRequest{
		Input:     DefaultInput(),
		Nodes:     nodes,
		Edges:     edges,
		Telemetry: tel,
		Baseline:  baseline,
	})
	if !resp.IsValid || resp.Result == nil || resp.Feedback == nil || resp.Delta == nil {
		t.Fatalf("expected valid full response, got %+v", resp)
	}
	if resp.Feedback.Tone != model.ToneDanger {
		t.Fatalf("expected danger tone for saturated SQL DB, got %s", resp.Feedback.Tone)
	}
	if resp.Feedback.BottleneckLabel != "PostgreSQL 16 (RLS)" || resp.Feedback.BottleneckLoadPct != 132 {
		t.Fatalf("unexpected bottleneck info: %s %.0f%%", resp.Feedback.BottleneckLabel, resp.Feedback.BottleneckLoadPct)
	}
	if resp.Delta.DeliveredQpsDelta != -230 || resp.Delta.P99LatencyMsDelta != 175 || resp.Delta.CostPerHourDelta != 25.5 {
		t.Fatalf("unexpected delta: %+v", resp.Delta)
	}
	if !strings.Contains(resp.Delta.Summary, "Grade A -> C") {
		t.Fatalf("expected grade transition in summary, got %q", resp.Delta.Summary)
	}
}
