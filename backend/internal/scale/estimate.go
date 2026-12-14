// Package scale implements the Onora Clinic Scale Lab back-of-the-envelope
// DAU-to-QPS calculator, workload mix decomposition, live capacity diagnostics,
// and baseline delta comparison.
package scale

import (
	"fmt"
	"math"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

const (
	SecondsPerDay = 86_400.0

	// Mixed Clinic workload split assumptions:
	// - 60% of reads are React SPA bundles & lab PDFs (`static` -> Edge CDN / Object Storage)
	// - 40% of reads are GraphQL chart & vitality reads (`read` -> Go API + Cache + PG)
	// - 90% of writes are check-ins, notes & chart updates (`write` -> Go API + PG)
	// - 10% of writes are wearable/lab bulk sync batches (`freight_truck` -> Ingestion Splitter)
	MixedClinicStaticReadShare = 0.60
	MixedClinicBatchWriteShare = 0.10

	MinDailyUsers            = 1.0
	MaxDailyUsers            = 100_000_000.0
	MinRequestsPerUserPerDay = 0.1
	MaxRequestsPerUserPerDay = 10_000.0
	MinPeakMultiplier        = 1.0
	MaxPeakMultiplier        = 50.0
	MinReadPercent           = 0.0
	MaxReadPercent           = 100.0
)

// DefaultInput returns the canonical 1M-session graduation input for the Clinic Scale Lab.
func DefaultInput() model.ScaleEstimateInput {
	return model.ScaleEstimateInput{
		DailyUsers:            1_000_000,
		RequestsPerUserPerDay: 20,
		PeakMultiplier:        5,
		ReadPercent:           90,
		Profile:               model.ScaleMixedClinic,
	}
}

// Presets returns the 4 Onora clinic demand presets from the architecture spec.
func Presets() []model.ScalePreset {
	return []model.ScalePreset{
		{
			ID:          "clinic-10k",
			Label:       "10k Clinic",
			Description: "Single regional clinic network: 10k active members, 15 req/day, 4x morning peak, 85% reads",
			Input: model.ScaleEstimateInput{
				DailyUsers:            10_000,
				RequestsPerUserPerDay: 15,
				PeakMultiplier:        4,
				ReadPercent:           85,
				Profile:               model.ScaleMixedClinic,
			},
		},
		{
			ID:          "network-100k",
			Label:       "100k Network",
			Description: "Multi-clinic expansion: 100k active members, 20 req/day, 5x morning peak, 85% reads",
			Input: model.ScaleEstimateInput{
				DailyUsers:            100_000,
				RequestsPerUserPerDay: 20,
				PeakMultiplier:        5,
				ReadPercent:           85,
				Profile:               model.ScaleMixedClinic,
			},
		},
		{
			ID:          "national-1m",
			Label:       "1M National",
			Description: "National graduation target: 1M daily sessions, 20 req/day, 5x peak (1,158 req/s), 90% reads",
			Input:       DefaultInput(),
		},
		{
			ID:          "peak-2x",
			Label:       "2x Peak",
			Description: "Double national demand drill: 2M daily sessions, 20 req/day, 5x peak (2,315 req/s), 90% reads",
			Input: model.ScaleEstimateInput{
				DailyUsers:            2_000_000,
				RequestsPerUserPerDay: 20,
				PeakMultiplier:        5,
				ReadPercent:           90,
				Profile:               model.ScaleMixedClinic,
			},
		},
	}
}

func ceilWithEpsilon(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) || value <= 0 {
		return 0
	}
	return math.Max(1, math.Ceil(value-1e-9))
}

func round2(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*100) / 100
}

// ValidateInput checks bounds on all numeric scale lab inputs and returns
// normalized values or per-field validation errors.
func ValidateInput(raw model.ScaleEstimateInput) (model.ScaleEstimateInput, map[string]string, string) {
	errs := make(map[string]string)

	if math.IsNaN(raw.DailyUsers) || math.IsInf(raw.DailyUsers, 0) || raw.DailyUsers < MinDailyUsers || raw.DailyUsers > MaxDailyUsers {
		errs["dailyUsers"] = "Daily members/sessions must be between 1 and 100,000,000."
	}
	if math.IsNaN(raw.RequestsPerUserPerDay) || math.IsInf(raw.RequestsPerUserPerDay, 0) || raw.RequestsPerUserPerDay < MinRequestsPerUserPerDay || raw.RequestsPerUserPerDay > MaxRequestsPerUserPerDay {
		errs["requestsPerUserPerDay"] = "Requests per user per day must be between 0.1 and 10,000."
	}
	if math.IsNaN(raw.PeakMultiplier) || math.IsInf(raw.PeakMultiplier, 0) || raw.PeakMultiplier < MinPeakMultiplier || raw.PeakMultiplier > MaxPeakMultiplier {
		errs["peakMultiplier"] = "Peak multiplier must be between 1x and 50x."
	}
	if math.IsNaN(raw.ReadPercent) || math.IsInf(raw.ReadPercent, 0) || raw.ReadPercent < MinReadPercent || raw.ReadPercent > MaxReadPercent {
		errs["readPercent"] = "Read percentage must be between 0% and 100%."
	}

	profile := raw.Profile
	if profile == "" {
		profile = model.ScaleMixedClinic
	}
	if profile != model.ScaleMixedClinic && profile != model.ScalePortalAPI {
		errs["profile"] = "Workload profile must be mixed-clinic or portal-api."
	}

	fieldOrder := []string{"dailyUsers", "requestsPerUserPerDay", "peakMultiplier", "readPercent", "profile"}
	for _, key := range fieldOrder {
		if msg, ok := errs[key]; ok {
			return model.ScaleEstimateInput{}, errs, msg
		}
	}

	return model.ScaleEstimateInput{
		DailyUsers:            math.Round(raw.DailyUsers),
		RequestsPerUserPerDay: raw.RequestsPerUserPerDay,
		PeakMultiplier:        raw.PeakMultiplier,
		ReadPercent:           raw.ReadPercent,
		Profile:               profile,
	}, nil, ""
}

// BuildTrafficMixFromReadWrite decomposes read/write QPS into Onora's TrafficMix channels.
func BuildTrafficMixFromReadWrite(readQps, writeQps float64, profile model.ScaleWorkloadProfile) model.TrafficMix {
	safeReads := 0.0
	if !math.IsNaN(readQps) && !math.IsInf(readQps, 0) && readQps > 0 {
		safeReads = math.Round(readQps)
	}
	safeWrites := 0.0
	if !math.IsNaN(writeQps) && !math.IsInf(writeQps, 0) && writeQps > 0 {
		safeWrites = math.Round(writeQps)
	}

	if profile == model.ScalePortalAPI {
		return model.TrafficMix{
			Read:  safeReads,
			Write: safeWrites,
		}
	}

	staticReads := math.Round(safeReads * MixedClinicStaticReadShare)
	apiReads := safeReads - staticReads
	batchWrites := math.Round(safeWrites * MixedClinicBatchWriteShare)
	chartWrites := safeWrites - batchWrites

	return model.TrafficMix{
		Read:         apiReads,
		Write:        chartWrites,
		Static:       staticReads,
		FreightTruck: batchWrites,
	}
}

// Compute runs the exact DAU-to-QPS math for a valid (or clamped) ScaleEstimateInput.
func Compute(raw model.ScaleEstimateInput) model.ScaleEstimateResult {
	profile := raw.Profile
	if profile != model.ScaleMixedClinic && profile != model.ScalePortalAPI {
		profile = model.ScaleMixedClinic
	}
	def := DefaultInput()
	dailyUsers := clampFloat(raw.DailyUsers, MinDailyUsers, MaxDailyUsers, def.DailyUsers)
	dailyUsers = math.Round(dailyUsers)
	reqsPerDayPerUser := clampFloat(raw.RequestsPerUserPerDay, MinRequestsPerUserPerDay, MaxRequestsPerUserPerDay, def.RequestsPerUserPerDay)
	peakMult := clampFloat(raw.PeakMultiplier, MinPeakMultiplier, MaxPeakMultiplier, def.PeakMultiplier)
	readPct := clampFloat(raw.ReadPercent, MinReadPercent, MaxReadPercent, def.ReadPercent)

	readRatio := readPct / 100.0
	writeRatio := 1.0 - readRatio

	requestsPerDay := dailyUsers * reqsPerDayPerUser
	averageQps := requestsPerDay / SecondsPerDay
	averageReadQps := averageQps * readRatio
	averageWriteQps := averageQps * writeRatio

	// Multiply before dividing so exact integer rates avoid rounding drift.
	peakQpsExact := (requestsPerDay * peakMult) / SecondsPerDay
	peakQps := ceilWithEpsilon(peakQpsExact)
	peakReadQps := math.Round(peakQps * readRatio)
	peakWriteQps := peakQps - peakReadQps

	avgRounded := int(ceilWithEpsilon(averageQps))
	avgReadRounded := int(math.Round(float64(avgRounded) * readRatio))
	avgWriteRounded := avgRounded - avgReadRounded

	normalized := model.ScaleEstimateInput{
		DailyUsers:            dailyUsers,
		RequestsPerUserPerDay: reqsPerDayPerUser,
		PeakMultiplier:        peakMult,
		ReadPercent:           readPct,
		Profile:               profile,
	}

	return model.ScaleEstimateResult{
		Input:                  normalized,
		RequestsPerDay:         requestsPerDay,
		AverageQps:             averageQps,
		AverageReadQps:         averageReadQps,
		AverageWriteQps:        averageWriteQps,
		PeakQpsExact:           peakQpsExact,
		PeakQps:                peakQps,
		PeakReadQps:            peakReadQps,
		PeakWriteQps:           peakWriteQps,
		AverageQpsRounded:      avgRounded,
		AverageReadQpsRounded:  avgReadRounded,
		AverageWriteQpsRounded: avgWriteRounded,
		PeakTrafficMix:         BuildTrafficMixFromReadWrite(peakReadQps, peakWriteQps, profile),
		AverageTrafficMix:      BuildTrafficMixFromReadWrite(float64(avgReadRounded), float64(avgWriteRounded), profile),
	}
}

func clampFloat(v, lo, hi, fallback float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func bottleneckActionForKind(kind model.NodeKind) string {
	switch kind {
	case model.NodeSQLDB:
		return "Offload chart & vitality reads to Valkey/Redis Cache or Postgres Read Replicas, wire Edge CDN to Object Store, or shard telemetry writes."
	case model.NodeAppServer:
		return "Add Go API Service replicas behind Reverse Proxy & LB, raise dbPoolSize if starved, or offload static PDFs to Edge CDN."
	case model.NodeGateway:
		return "Add a second Auth Gateway or raise rateLimitRps in Node Inspector so legitimate clinic peak traffic is not throttled."
	case model.NodeLoadBalancer:
		return "Add a second Reverse Proxy & LB for N+1 capacity or switch to L4 Network mode to raise front-door throughput."
	case model.NodeCache:
		return "Upgrade Valkey/Redis Cache or add a second cache node to absorb hot roster and vitality reads."
	case model.NodeCDN:
		return "Upgrade Edge CDN or add a second CDN node for heavy Care Portal bundle and lab PDF downloads."
	case model.NodeShardRouter:
		return "Add a second stateless Shard Proxy or switch to smart-client mode to remove the routing hop."
	case model.NodeShardedDB:
		return "Increase shardCount or switch storageEngine to lsm-tree in Node Inspector for higher wearable write throughput."
	case model.NodeChunker, model.NodeTranscoder, model.NodeQueue:
		return "Add parallel Vitality & Lab Workers, tune chunkFactor, or buffer 7 AM wearable bursts behind Durable Job Queue."
	case model.NodeWSGateway:
		return "Add a second Ask Onora SSE & Guardrails node so long-lived AI streams do not saturate a single instance."
	case model.NodeReadReplica:
		return "Add another Postgres Read Replica or place Valkey/Redis Cache in front of hot Care Portal reads."
	case model.NodeObjectStorage:
		return "Place Edge CDN in front of Object Store so clinical lab PDFs and SPA assets are served from edge memory."
	default:
		return "Scale or add redundancy to the saturated tier, then re-verify peak availability and p99 latency."
	}
}

func nodeDisplayName(n model.CityNode) string {
	if strings.TrimSpace(n.Label) != "" {
		return n.Label
	}
	switch n.Kind {
	case model.NodeSQLDB:
		return "PostgreSQL 16 (RLS)"
	case model.NodeAppServer:
		return "Go API Service"
	case model.NodeLoadBalancer:
		return "Reverse Proxy & LB"
	case model.NodeGateway:
		return "Auth Gateway & PHI Shield"
	case model.NodeCache:
		return "Valkey / Redis Cache"
	case model.NodeCDN:
		return "Edge CDN (SPA & PDFs)"
	case model.NodeReadReplica:
		return "Postgres Read Replica"
	case model.NodeShardedDB:
		return "Partitioned Telemetry DB"
	case model.NodeShardRouter:
		return "Shard Proxy / Citus"
	case model.NodeChunker:
		return "Ingestion Splitter"
	case model.NodeTranscoder:
		return "Vitality & Lab Worker"
	case model.NodeQueue:
		return "Durable Job Queue"
	case model.NodeObjectStorage:
		return "Object Store (PDFs & Labs)"
	case model.NodeWSGateway:
		return "Ask Onora SSE & Guardrails"
	case model.NodeFanoutWorker:
		return "HITL & Moments Worker"
	case model.NodeMonitor:
		return "Watchdog & Telemetry"
	case model.NodeDNS:
		return "Clinic DNS"
	default:
		return string(n.Kind)
	}
}

// Diagnose inspects live board topology & telemetry against a Scale Lab estimate.
func Diagnose(
	nodes []model.CityNode,
	edges []model.CityEdge,
	telemetry *model.TelemetrySnapshot,
	estimate *model.ScaleEstimateResult,
) model.ScaleLiveFeedback {
	if telemetry == nil {
		action := "Adjust the clinic demand inputs and click Apply Peak to test against your live architecture."
		if estimate != nil {
			action = fmt.Sprintf("Click Apply Peak (%.0f req/s) to load-test this clinic workload on your board.", estimate.PeakQps)
		}
		return model.ScaleLiveFeedback{
			Tone:     model.ToneInfo,
			Headline: "Estimate ready to apply",
			Action:   action,
		}
	}

	var bottleneck *model.CityNode
	if telemetry.BottleneckNodeID != "" {
		for i := range nodes {
			if nodes[i].ID == telemetry.BottleneckNodeID {
				bottleneck = &nodes[i]
				break
			}
		}
	}
	bottleneckLabel := ""
	bottleneckLoadPct := 0.0
	if bottleneck != nil {
		bottleneckLabel = nodeDisplayName(*bottleneck)
		bottleneckLoadPct = math.Round(bottleneck.LoadRatio * 100)
	}

	if len(edges) == 0 {
		return model.ScaleLiveFeedback{
			Tone:              model.ToneWarn,
			Headline:          "No clinic traffic path wired yet",
			Action:            "Wire Members & Care Portal to Go API Service and PostgreSQL 16 (RLS), then apply peak demand.",
			BottleneckLabel:   bottleneckLabel,
			BottleneckLoadPct: bottleneckLoadPct,
		}
	}

	hasDownOrRepairing := false
	hasHealthyChunker := false
	for _, n := range nodes {
		if n.Status == model.StatusDown || n.Status == model.StatusRepairing {
			hasDownOrRepairing = true
		}
		if n.Kind == model.NodeChunker && n.Status != model.StatusDown {
			hasHealthyChunker = true
		}
	}

	if hasDownOrRepairing || telemetry.ActiveFaults > 0 {
		if telemetry.AvailabilityPct < 97.0 {
			return model.ScaleLiveFeedback{
				Tone:              model.ToneDanger,
				Headline:          fmt.Sprintf("Failure dropped clinic uptime to %.1f%%", telemetry.AvailabilityPct),
				Action:            "Identify which single tier failed, add N+1 redundancy or Watchdog & Telemetry, and repeat Lose a Server.",
				BottleneckLabel:   bottleneckLabel,
				BottleneckLoadPct: bottleneckLoadPct,
			}
		}
		return model.ScaleLiveFeedback{
			Tone:              model.ToneOK,
			Headline:          fmt.Sprintf("Holding %.1f%% uptime through failure", telemetry.AvailabilityPct),
			Action:            "Compare p99 latency and hourly cost against your recorded baseline to confirm headroom.",
			BottleneckLabel:   bottleneckLabel,
			BottleneckLoadPct: bottleneckLoadPct,
		}
	}

	hasBatchJam := !hasHealthyChunker && telemetry.TotalTrucksJammed > 0
	isOverloaded := (bottleneck != nil && bottleneck.LoadRatio >= 0.95) ||
		telemetry.AvailabilityPct < 97.0 ||
		telemetry.P99LatencyMs > 240.0
	isSevere := telemetry.AvailabilityPct < 95.0 || (bottleneck != nil && bottleneck.LoadRatio >= 1.25)

	if hasBatchJam && !isSevere && !isOverloaded {
		return model.ScaleLiveFeedback{
			Tone:              model.ToneWarn,
			Headline:          "Wearable & lab batches jamming Go API",
			Action:            "Route bulk sync batches through Ingestion Splitter -> Durable Job Queue -> Object Store so API threads stay free.",
			BottleneckLabel:   bottleneckLabel,
			BottleneckLoadPct: bottleneckLoadPct,
		}
	}

	if isOverloaded {
		tone := model.ToneWarn
		if isSevere {
			tone = model.ToneDanger
		}
		batchNote := ""
		if hasBatchJam && bottleneck != nil && (bottleneck.Kind == model.NodeAppServer || bottleneck.Kind == model.NodeSQLDB) {
			batchNote = " Also route bulk wearable/lab uploads through Ingestion Splitter -> Object Store."
		}
		if bottleneck != nil {
			return model.ScaleLiveFeedback{
				Tone:              tone,
				Headline:          fmt.Sprintf("%s saturated (%.0f%% load)", bottleneckLabel, bottleneckLoadPct),
				Action:            bottleneckActionForKind(bottleneck.Kind) + batchNote,
				BottleneckLabel:   bottleneckLabel,
				BottleneckLoadPct: bottleneckLoadPct,
			}
		}
		if telemetry.AvailabilityPct < 97.0 {
			return model.ScaleLiveFeedback{
				Tone:              tone,
				Headline:          fmt.Sprintf("Availability dropped to %.1f%%", telemetry.AvailabilityPct),
				Action:            "Add horizontal capacity or caching on the stressed tier and re-check peak telemetry." + batchNote,
				BottleneckLabel:   bottleneckLabel,
				BottleneckLoadPct: bottleneckLoadPct,
			}
		}
		return model.ScaleLiveFeedback{
			Tone:              model.ToneWarn,
			Headline:          fmt.Sprintf("Elevated tail latency (%.0fms p99)", telemetry.P99LatencyMs),
			Action:            "Add Valkey/Redis Cache or Edge CDN to shorten the hottest Care Portal and lab read paths." + batchNote,
			BottleneckLabel:   bottleneckLabel,
			BottleneckLoadPct: bottleneckLoadPct,
		}
	}

	if len(telemetry.SpofNodes) > 0 {
		spofName := "a single tier"
		for _, n := range nodes {
			if n.ID == telemetry.SpofNodes[0] {
				spofName = nodeDisplayName(n)
				break
			}
		}
		return model.ScaleLiveFeedback{
			Tone:              model.ToneOK,
			Headline:          "Load passing — SPOF risk detected",
			Action:            fmt.Sprintf("%s has no backup. Record baseline, then run Lose a Server to observe failover impact.", spofName),
			BottleneckLabel:   bottleneckLabel,
			BottleneckLoadPct: bottleneckLoadPct,
		}
	}

	return model.ScaleLiveFeedback{
		Tone:              model.ToneOK,
		Headline:          "Clinic workload stable with headroom",
		Action:            "Run Lose a Server to prove failover resilience, then click 2x Peak to verify growth margin.",
		BottleneckLabel:   bottleneckLabel,
		BottleneckLoadPct: bottleneckLoadPct,
	}
}

// CompareBaseline calculates exact deltas between a recorded baseline snapshot and live telemetry.
func CompareBaseline(baseline model.ScaleBaselineSnapshot, telemetry model.TelemetrySnapshot) model.ScaleBaselineDelta {
	qpsDelta := round2(telemetry.DeliveredQps - baseline.DeliveredQps)
	p99Delta := round2(telemetry.P99LatencyMs - baseline.P99LatencyMs)
	availDelta := round2(telemetry.AvailabilityPct - baseline.AvailabilityPct)
	costDelta := round2(telemetry.CostPerHour - baseline.CostPerHour)

	costSign := "+"
	if costDelta < 0 {
		costSign = "-"
	}
	parts := []string{
		fmt.Sprintf("Delivered %+.0f req/s", qpsDelta),
		fmt.Sprintf("p99 %+.0fms", p99Delta),
		fmt.Sprintf("Uptime %+.2f%%", availDelta),
		fmt.Sprintf("Cost %s$%.1f/hr", costSign, math.Abs(costDelta)),
	}
	if baseline.Grade != "" && string(telemetry.OverallGrade) != "" && baseline.Grade != string(telemetry.OverallGrade) {
		parts = append(parts, fmt.Sprintf("Grade %s -> %s", baseline.Grade, telemetry.OverallGrade))
	} else if string(telemetry.OverallGrade) != "" {
		parts = append(parts, fmt.Sprintf("Grade %s", telemetry.OverallGrade))
	}

	return model.ScaleBaselineDelta{
		DeliveredQpsDelta:    qpsDelta,
		P99LatencyMsDelta:    p99Delta,
		AvailabilityPctDelta: availDelta,
		CostPerHourDelta:     costDelta,
		Summary:              strings.Join(parts, " · "),
	}
}

// EvaluateRequest validates inputs, computes QPS/traffic mix, diagnoses live telemetry, and compares baseline.
func EvaluateRequest(req model.ScaleEstimateRequest) model.ScaleEstimateResponse {
	validInput, errs, firstErr := ValidateInput(req.Input)
	if len(errs) > 0 {
		return model.ScaleEstimateResponse{
			IsValid:    false,
			Errors:     errs,
			FirstError: firstErr,
		}
	}

	res := Compute(validInput)
	fb := Diagnose(req.Nodes, req.Edges, req.Telemetry, &res)

	resp := model.ScaleEstimateResponse{
		IsValid:  true,
		Result:   &res,
		Feedback: &fb,
	}
	if req.Baseline != nil && req.Telemetry != nil {
		delta := CompareBaseline(*req.Baseline, *req.Telemetry)
		resp.Delta = &delta
	}
	return resp
}
