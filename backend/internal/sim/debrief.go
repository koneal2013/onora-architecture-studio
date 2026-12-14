package sim

import (
	"fmt"
	"math"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

const (
	secondsPerDay  = 86400.0
	secondsPerYear = 365.25 * secondsPerDay
	hoursPerMonth  = 730.0
)

var spofRemediationByKind = map[model.NodeKind]string{
	model.NodeInternet:        "Protect clinic ingress with redundant DNS and dual edge gateways.",
	model.NodeCelebritySource: "Buffer 6 AM Moments bursts with Edge CDN, Valkey cache-aside, and HITL fan-out workers.",
	model.NodeDNS:             "Configure health-checked DNS failover pointing to redundant Caddy/ALB ingress targets.",
	model.NodeCDN:             "Add a second Edge CDN lane or origin shield so Care Portal bundles and lab PDFs stay fast.",
	model.NodeGateway:         "Deploy two Auth Gateway instances behind Clinic DNS so JWKS validation and AST limits survive a node loss.",
	model.NodeLoadBalancer:    "Run two Reverse Proxy / Load Balancer instances behind Clinic DNS for zero-downtime failover.",
	model.NodeAppServer:       "Run at least 2 stateless Go API replicas behind a Load Balancer so a pod restart never interrupts Care Portal or mobile traffic.",
	model.NodeWSGateway:       "Run 2 Ask Onora SSE & Guardrail gateways backed by a Durable Job Queue so live coach streams failover cleanly.",
	model.NodeChunker:         "Add a second Ingestion Splitter so 7 AM Whoop/Oura/lab batches keep streaming during a worker crash.",
	model.NodeTranscoder:      "Run multiple Vitality & Lab Workers consuming from a Durable Job Queue for fault-tolerant recomputation.",
	model.NodeFanoutWorker:    "Run 2+ HITL & Moments Workers behind a queue so morning member summaries never stall.",
	model.NodeQueue:           "Add a redundant Durable Job Queue path or event-log cluster so async clinical jobs never block.",
	model.NodeCache:           "Pair Valkey cache instances or add Postgres read replicas so a cache restart never stampedes PG-16.",
	model.NodeSQLDB:           "Add PostgreSQL 16 Read Replicas (or sync standby) and Valkey cache-aside to shield primary RLS writes from read saturation.",
	model.NodeReadReplica:     "Add a second Postgres Read Replica so Care Portal roster and vitality reads survive a replica outage.",
	model.NodeShardRouter:     "Deploy two stateless Shard Proxy routers (or smart-client routing) behind Go API services.",
	model.NodeShardedDB:       "Add a second Partitioned Telemetry DB cluster node so multi-clinic biomarker writes remain reachable.",
	model.NodeObjectStorage:   "Pair Object Storage with Edge CDN for clinical PDF reads and a queue for async lab ingestion.",
	model.NodeMonitor:         "Watchdog & Telemetry monitors fleet health; pair with redundant compute and data tiers.",
}

func gradeVerdict(grade model.OverallGrade) string {
	switch grade {
	case model.GradeS:
		return "Staff-Grade Production Architecture"
	case model.GradeA:
		return "Clinic-Ready High-Confidence Design"
	case model.GradeB:
		return "Solid Baseline — Minor Hardening Needed"
	case model.GradeC:
		return "Bottlenecks Detected — Needs Tuning"
	case model.GradeD:
		return "Underprovisioned or Fragile Under Load"
	default:
		return "Critical Drop Rate — Redesign Required"
	}
}

func postureSummary(posture model.ConsistencyPosture) string {
	switch posture {
	case model.PostureCP:
		return "Strong ACID consistency on PostgreSQL 16 with Forced RLS; ideal for concierge bookings and Stripe credit ledgers, though read-heavy charts benefit from caching or replicas."
	case model.PostureAP:
		return "High availability and low tail latency via caches, shards, or async buffers; monitor staleness windows so clinicians see fresh member updates."
	case model.PostureHybrid:
		return "Balanced ACID durability for clinical writes and payments paired with Valkey cache-aside, read replicas, or Edge CDN offload for fast member and Care Portal reads."
	default:
		return "Active faults or overload are degrading reliability. Add rate-limiting gateways, redundant compute, durable queues, and a Watchdog monitor."
	}
}

// BuildDebrief produces the unified architecture debrief report with zero cost
// drift (every live cost and 5-stack comparison uses Engine.NodeHourlyCost).
func (e *Engine) BuildDebrief(
	state model.SimulationState,
	mission model.MissionDefinition,
) model.DebriefReport {
	t := state.Telemetry
	mix := e.EffectiveTrafficMix(state, mission)

	// Recompute exact live cost via single source of truth NodeHourlyCost.
	activeHourlyCost := 0.0
	for _, n := range state.Nodes {
		activeHourlyCost += e.NodeHourlyCost(n, state.StackProfile)
	}
	activeHourlyCost = round2(activeHourlyCost)

	// Resolve SPOF findings with Onora Go+React remediation.
	nodeByID := make(map[string]model.CityNode, len(state.Nodes))
	deployableCount := 0
	maxLoadRatio := 0.0
	var bottleneckNode *model.CityNode
	hasKind := make(map[model.NodeKind]bool)
	hasPoolOneDeadlock := false

	for i := range state.Nodes {
		n := state.Nodes[i]
		nodeByID[n.ID] = n
		hasKind[n.Kind] = true
		if !e.catalogEntry(n.Kind).IsSource {
			deployableCount++
			if n.Kind != model.NodeMonitor {
				if n.LoadRatio >= maxLoadRatio {
					maxLoadRatio = n.LoadRatio
					nCopy := n
					bottleneckNode = &nCopy
				}
			}
		}
		if n.Kind == model.NodeAppServer && n.Config.DBPoolSize == 1 {
			hasPoolOneDeadlock = true
		}
	}
	if t.BottleneckNodeID != "" {
		if bn, ok := nodeByID[t.BottleneckNodeID]; ok {
			bnCopy := bn
			bottleneckNode = &bnCopy
			if bn.LoadRatio > maxLoadRatio {
				maxLoadRatio = bn.LoadRatio
			}
		}
	}

	spofFindings := make([]model.DebriefSpofFinding, 0, len(t.SpofNodes))
	for _, id := range t.SpofNodes {
		if n, ok := nodeByID[id]; ok {
			rem := spofRemediationByKind[n.Kind]
			if rem == "" {
				rem = "Add a redundant peer behind a Load Balancer or DNS failover path."
			}
			spofFindings = append(spofFindings, model.DebriefSpofFinding{
				NodeID:      n.ID,
				NodeKind:    n.Kind,
				NodeLabel:   nodeDisplayName(e, n),
				Remediation: rem,
			})
		} else {
			spofFindings = append(spofFindings, model.DebriefSpofFinding{
				NodeID:      id,
				NodeLabel:   id,
				Remediation: "Add redundant capacity behind a Load Balancer or failover route.",
			})
		}
	}

	// Back-of-the-envelope capacity math.
	liveQps := math.Max(0, t.IncomingQps)
	dailyReqs := round1(liveQps * secondsPerDay)
	hourlyReqs := liveQps * 3600.0
	monthlyCost := round2(activeHourlyCost * hoursPerMonth)
	costPerMillion := 0.0
	if hourlyReqs > 0 {
		costPerMillion = round2((activeHourlyCost / hourlyReqs) * 1_000_000.0)
	}
	writeKBPerSec := mix.Write*4.0 + mix.Payment*2.0 + mix.FreightTruck*512.0 + mix.Realtime*0.5
	annualStorageGB := (writeKBPerSec * secondsPerYear) / (1024.0 * 1024.0)
	if annualStorageGB <= 0 && t.ThroughputMbps > 0 {
		annualStorageGB = ((t.ThroughputMbps * secondsPerYear) / 8000.0) * 0.10
	}
	capacityMath := model.BackOfEnvelopeMath{
		DailyRequests:      dailyReqs,
		AnnualStorageGB:    round1(annualStorageGB),
		Headroom3xPeakQps:  round1(liveQps * 3.0),
		CostPerMillionReqs: costPerMillion,
		MonthlyInfraCost:   monthlyCost,
	}

	// Auto-generated key findings (Onora Go + React lens, zero emoji).
	keyFindings := make([]model.DebriefFinding, 0, 8)
	if hasPoolOneDeadlock {
		keyFindings = append(keyFindings, model.DebriefFinding{
			Tone:    model.ToneDanger,
			Title:   "Go DB Pool Serialization Hazard (dbPoolSize = 1)",
			Summary: "An app server has dbPoolSize set to 1, serializing concurrent GraphQL/RLS queries (mirroring Onora's gql/server.go per-tx mutex bottleneck). Raise dbPoolSize into the 20-40 sweet spot.",
		})
	}
	if len(spofFindings) == 0 && deployableCount > 0 {
		keyFindings = append(keyFindings, model.DebriefFinding{
			Tone:    model.ToneOK,
			Title:   "Zero Single Points of Failure",
			Summary: fmt.Sprintf("No active traffic path depends on a single unprotected component across %d placed services.", deployableCount),
		})
	} else if len(spofFindings) > 0 {
		keyFindings = append(keyFindings, model.DebriefFinding{
			Tone:    model.ToneWarn,
			Title:   fmt.Sprintf("%d Single Point(s) of Failure Detected", len(spofFindings)),
			Summary: "One node crash on a critical lane will drop >30% of legitimate clinic traffic. Add N+1 peers before production rollout.",
		})
	}

	projected3x := maxLoadRatio * 3.0
	bnName := "busiest tier"
	if bottleneckNode != nil {
		bnName = fmt.Sprintf("%s (Lv%d)", nodeDisplayName(e, *bottleneckNode), clampTier(bottleneckNode.Tier))
	}
	if deployableCount > 0 && liveQps > 0 {
		switch {
		case t.ActiveFaults > 0 || t.ErrorRatePct >= 5:
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneDanger,
				Title:   "Degraded at Baseline Load",
				Summary: fmt.Sprintf("Currently dropping %.1f%% of traffic around %s. Stabilize baseline load before testing a 3x spike (%.0f req/s).", t.ErrorRatePct, bnName, capacityMath.Headroom3xPeakQps),
			})
		case projected3x <= 0.85:
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneOK,
				Title:   "Ready for 3x Clinic Peak",
				Summary: fmt.Sprintf("Absorbs a 3x surge (%.0f req/s) cleanly — %s projects to %d%% utilization.", capacityMath.Headroom3xPeakQps, bnName, int(math.Round(projected3x*100))),
			})
		case projected3x <= 1.05:
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneWarn,
				Title:   "Tight 3x Spike Margin",
				Summary: fmt.Sprintf("%s reaches %d%% projected load at 3x peak (%.0f req/s). Upgrade tier or add a peer for headroom.", bnName, int(math.Round(projected3x*100)), capacityMath.Headroom3xPeakQps),
			})
		default:
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneWarn,
				Title:   "Saturates Under 3x Surge",
				Summary: fmt.Sprintf("%s projects to %d%% load at 3x peak (%.0f req/s). Add caching, async queues, or horizontal replicas.", bnName, int(math.Round(projected3x*100)), capacityMath.Headroom3xPeakQps),
			})
		}
	}

	if mix.Static > 0 {
		if t.CdnOffloadPct >= 65 {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneOK,
				Title:   "Edge CDN Offload Active",
				Summary: fmt.Sprintf("Edge CDN serves %.0f%% of React SPA bundles and clinical PDFs before requests hit Go APIs.", t.CdnOffloadPct),
			})
		} else {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneWarn,
				Title:   "Static Assets Hitting Origin",
				Summary: fmt.Sprintf("Only %.0f%% of static traffic is served at the edge. Wire an Edge CDN lane with Object Storage.", t.CdnOffloadPct),
			})
		}
	}

	if t.CacheHitRatePct >= 55 {
		keyFindings = append(keyFindings, model.DebriefFinding{
			Tone:    model.ToneOK,
			Title:   "Cache-Aside Shielding Postgres",
			Summary: fmt.Sprintf("Valkey / Redis serves %.0f%% of repeat vitality and chart reads, cutting PG-16 connection pressure.", t.CacheHitRatePct),
		})
	} else if mix.Read >= 200 && !hasKind[model.NodeCache] {
		keyFindings = append(keyFindings, model.DebriefFinding{
			Tone:    model.ToneWarn,
			Title:   "Uncached Read-Heavy Workload",
			Summary: "High chart read volume is hitting primary storage directly. Pair Go singleflight + Valkey cache-aside with React query caching.",
		})
	}

	if mix.Attack > 0 {
		if t.LeakedAttackQps <= 1 && hasKind[model.NodeGateway] {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneOK,
				Title:   "Auth Gateway Blocking Abuse",
				Summary: fmt.Sprintf("Blocking %.0f req/s of credential stuffing and GraphQL AST abuse at the edge with minimal leakage.", t.BlockedAttackQps),
			})
		} else {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneDanger,
				Title:   "Unfiltered Abuse Reaching Compute",
				Summary: fmt.Sprintf("%.1f req/s of abuse traffic is bypassing edge controls. Place an Auth Gateway ahead of Load Balancers.", t.LeakedAttackQps),
			})
		}
	}

	if mix.FreightTruck > 0 {
		if t.ChunkedFreightPct >= 80 {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneOK,
				Title:   "Async Wearable & Lab Ingestion",
				Summary: fmt.Sprintf("Ingestion Splitter chunks %.0f%% of bulk wearable batches so Go API goroutines stay responsive.", t.ChunkedFreightPct),
			})
		} else {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneWarn,
				Title:   "Unchunked Bulk Batches Jamming Compute",
				Summary: fmt.Sprintf("Only %.0f%% of wearable/lab batches are chunked. Route bulk payloads through Splitter -> Queue -> Vitality Worker -> Blob.", t.ChunkedFreightPct),
			})
		}
	}

	if mix.Payment > 0 {
		if t.DurabilityPct >= 99.5 && t.TotalPaymentsDropped == 0 {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneOK,
				Title:   "ACID Checkout & Credit Durability",
				Summary: fmt.Sprintf("Payment durability holding at %.2f%% with zero dropped concierge bookings.", t.DurabilityPct),
			})
		} else {
			keyFindings = append(keyFindings, model.DebriefFinding{
				Tone:    model.ToneDanger,
				Title:   "Booking / Payment Durability Risk",
				Summary: fmt.Sprintf("Durability is %.2f%%. Route payments through Auth Gateway -> Go API -> PostgreSQL 16 (sync replication).", t.DurabilityPct),
			})
		}
	}

	if mission.BudgetPerHour > 0 && activeHourlyCost > mission.BudgetPerHour {
		keyFindings = append(keyFindings, model.DebriefFinding{
			Tone:    model.ToneWarn,
			Title:   "Over Hourly Budget",
			Summary: fmt.Sprintf("Current topology costs %s against the %s mission budget. Right-size tiers or switch stack profile.", formatHourlyCost(activeHourlyCost), formatHourlyCost(mission.BudgetPerHour)),
		})
	}

	// 5-Stack Cost & Latency Comparison Matrix using Engine.NodeHourlyCost (ZERO drift).
	hasBrownout := false
	for _, c := range state.ActiveChaos {
		if c.Type == model.ChaosRegionBrownout && c.RemainingSeconds > 0 {
			hasBrownout = true
			break
		}
	}
	ctx := buildGraphContext(e, state.Nodes, state.Edges)
	stackIDs := model.AllStackProfileIDs()
	comparisons := make([]model.DebriefStackComparison, 0, len(stackIDs))

	for _, stackID := range stackIDs {
		stackCost := 0.0
		seenSvc := make(map[string]bool)
		keyServices := make([]string, 0, 6)

		for _, n := range state.Nodes {
			stackCost += e.NodeHourlyCost(n, stackID)
			if e.catalogEntry(n.Kind).IsSource {
				continue
			}
			svcName := e.catalogEntry(n.Kind).Name
			if svc, ok := e.stackService(stackID, n.Kind); ok && svc.ServiceName != "" {
				svcName = svc.ServiceName
			}
			if !seenSvc[svcName] && len(keyServices) < 6 {
				seenSvc[svcName] = true
				keyServices = append(keyServices, svcName)
			}
		}
		stackCost = round2(stackCost)

		// Solve true steady-state p99 latency on this stack profile.
		stackFlow := e.solveTrafficFlow(state.Nodes, state.Edges, ctx, mix, stackID, hasBrownout, 0)
		estP99 := round1(stackFlow.p99LatencyMs)

		deltaPct := 0.0
		if activeHourlyCost > 0 {
			deltaPct = round1(((stackCost - activeHourlyCost) / activeHourlyCost) * 100.0)
		}

		stackName := string(stackID)
		if e.reg.Stacks != nil {
			if sp, ok := e.reg.Stacks[stackID]; ok && sp.Name != "" {
				stackName = sp.Name
			}
		}

		comparisons = append(comparisons, model.DebriefStackComparison{
			StackID:      stackID,
			StackName:    stackName,
			CostPerHour:  stackCost,
			CostPerMonth: round2(stackCost * hoursPerMonth),
			EstP99Ms:     estP99,
			DeltaCostPct: deltaPct,
			KeyServices:  keyServices,
		})
	}

	verdict := gradeVerdict(t.OverallGrade)
	postureDesc := postureSummary(t.ConsistencyPosture)

	report := model.DebriefReport{
		MissionID:        mission.ID,
		StackProfile:     state.StackProfile,
		OverallGrade:     t.OverallGrade,
		Verdict:          verdict,
		Posture:          t.ConsistencyPosture,
		PostureSummary:   postureDesc,
		SpofFindings:     spofFindings,
		KeyFindings:      keyFindings,
		CapacityMath:     capacityMath,
		StackComparisons: comparisons,
	}
	report.MarkdownSummary = formatDebriefMarkdown(report, state, mission, activeHourlyCost, deployableCount)
	return report
}

func formatDebriefMarkdown(
	r model.DebriefReport,
	state model.SimulationState,
	mission model.MissionDefinition,
	activeHourlyCost float64,
	deployableCount int,
) string {
	t := state.Telemetry
	var b strings.Builder

	fmt.Fprintf(&b, "# Onora Architecture Debrief — %s: %s\n\n", mission.Code, mission.Title)
	fmt.Fprintf(&b, "- **Mission**: %s\n", mission.Subtitle)
	fmt.Fprintf(&b, "- **Active Stack**: `%s`\n", state.StackProfile)
	fmt.Fprintf(&b, "- **Overall Grade**: **%s** (%s)\n", r.OverallGrade, r.Verdict)
	fmt.Fprintf(&b, "- **Live Telemetry**: %.0f req/s incoming (%.0f req/s delivered) · p50 %.0fms / p99 %.0fms · Availability %.2f%% (%s) · Cost %s (Budget %s)\n\n",
		t.IncomingQps, t.DeliveredQps, t.P50LatencyMs, t.P99LatencyMs,
		t.AvailabilityPct, t.AvailabilityNines,
		formatHourlyCost(activeHourlyCost), formatHourlyCost(mission.BudgetPerHour),
	)

	b.WriteString("## 1. DDIA 4-Pillar Scorecard\n\n")
	b.WriteString("| Pillar | Score | Key Signal |\n")
	b.WriteString("| :--- | :---: | :--- |\n")
	fmt.Fprintf(&b, "| **Reliability** | %d/100 | Durability %.2f%% · Active Faults %d · Payments Dropped %d · Abuse Leaked %d |\n",
		int(math.Round(t.ReliabilityScore)), t.DurabilityPct, t.ActiveFaults, t.TotalPaymentsDropped, t.TotalAttacksLeaked)
	fmt.Fprintf(&b, "| **Availability** | %d/100 | %.2f%% (%s) |\n",
		int(math.Round(t.AvailabilityScore)), t.AvailabilityPct, t.AvailabilityNines)
	fmt.Fprintf(&b, "| **Scalability** | %d/100 | p99 %.0fms · Cache Hit %.0f%% · CDN Offload %.0f%% |\n",
		int(math.Round(t.ScalabilityScore)), t.P99LatencyMs, t.CacheHitRatePct, t.CdnOffloadPct)
	fmt.Fprintf(&b, "| **Maintainability** | %d/100 | %d Components · %d Links · %d Repaired |\n\n",
		int(math.Round(t.MaintainabilityScore)), deployableCount, len(state.Edges), t.RepairedCount)

	fmt.Fprintf(&b, "- **Consistency Posture**: `%s` — %s (Replication Lag: %.0fms)\n", r.Posture, r.PostureSummary, t.ReplicationLagMs)
	if len(r.SpofFindings) == 0 {
		fmt.Fprintf(&b, "- **SPOF Audit**: Zero single points of failure across %d placed components.\n\n", deployableCount)
	} else {
		fmt.Fprintf(&b, "- **SPOF Audit (%d Found)**:\n", len(r.SpofFindings))
		for _, sp := range r.SpofFindings {
			fmt.Fprintf(&b, "  - **%s** (`%s`): %s\n", sp.NodeLabel, sp.NodeKind, sp.Remediation)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 2. Back-of-the-Envelope Capacity Math\n\n")
	fmt.Fprintf(&b, "- **Daily Requests**: %.0f req/day\n", r.CapacityMath.DailyRequests)
	fmt.Fprintf(&b, "- **Projected Annual Storage**: %.1f GB/year\n", r.CapacityMath.AnnualStorageGB)
	fmt.Fprintf(&b, "- **3x Peak Headroom Target**: %.0f req/s\n", r.CapacityMath.Headroom3xPeakQps)
	fmt.Fprintf(&b, "- **Unit Economics**: $%.2f / 1M requests · $%.2f/mo infrastructure burn\n\n",
		r.CapacityMath.CostPerMillionReqs, r.CapacityMath.MonthlyInfraCost)

	b.WriteString("## 3. Five-Stack Cost & Latency Comparison\n\n")
	b.WriteString("| Stack Profile | Hourly Cost | Monthly Cost | Est. p99 | Delta vs Active |\n")
	b.WriteString("| :--- | :---: | :---: | :---: | :---: |\n")
	for _, sc := range r.StackComparisons {
		activeTag := ""
		if sc.StackID == state.StackProfile {
			activeTag = " *(Active)*"
		}
		deltaStr := "0.0%"
		if sc.DeltaCostPct > 0 {
			deltaStr = fmt.Sprintf("+%.1f%%", sc.DeltaCostPct)
		} else if sc.DeltaCostPct < 0 {
			deltaStr = fmt.Sprintf("%.1f%%", sc.DeltaCostPct)
		}
		fmt.Fprintf(&b, "| **%s**%s | $%.2f/hr | $%.0f/mo | %.0fms | %s |\n",
			sc.StackName, activeTag, sc.CostPerHour, sc.CostPerMonth, sc.EstP99Ms, deltaStr)
	}
	b.WriteString("\n")

	if len(r.KeyFindings) > 0 {
		b.WriteString("## 4. Key Findings\n\n")
		for _, f := range r.KeyFindings {
			fmt.Fprintf(&b, "- **%s**: %s\n", f.Title, f.Summary)
		}
		b.WriteString("\n")
	}

	if mission.InterviewRule != "" || mission.OnoraCodeAnchor != "" {
		b.WriteString("## 5. Onora Production Notes\n\n")
		if mission.DDIAReference != "" {
			fmt.Fprintf(&b, "- **DDIA Reference**: %s\n", mission.DDIAReference)
		}
		if mission.InterviewRule != "" {
			fmt.Fprintf(&b, "- **Staff Rule of Thumb**: %s\n", mission.InterviewRule)
		}
		if mission.OnoraCodeAnchor != "" {
			fmt.Fprintf(&b, "- **Onora Code Anchor**: %s\n", mission.OnoraCodeAnchor)
		}
	}

	return b.String()
}
