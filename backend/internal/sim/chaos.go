package sim

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func nodeDisplayName(e *Engine, n model.CityNode) string {
	if n.Label != "" {
		return n.Label
	}
	return e.catalogEntry(n.Kind).Name
}

func (e *Engine) findSourceNode(nodes []model.CityNode, preferred model.NodeKind) *model.CityNode {
	for i := range nodes {
		if nodes[i].Kind == preferred {
			return &nodes[i]
		}
	}
	for i := range nodes {
		if e.catalogEntry(nodes[i].Kind).IsSource {
			return &nodes[i]
		}
	}
	if len(nodes) > 0 {
		return &nodes[0]
	}
	return nil
}

func filterOutChaosType(list []model.ActiveChaosEvent, kind model.ChaosEventType) []model.ActiveChaosEvent {
	out := make([]model.ActiveChaosEvent, 0, len(list))
	for _, ev := range list {
		if ev.Type != kind {
			out = append(out, ev)
		}
	}
	return out
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (e *Engine) triggerChaosInternal(
	state *model.SimulationState,
	kind model.ChaosEventType,
) (model.ActiveChaosEvent, []model.SimEvent) {
	nowMs := time.Now().UnixMilli()
	var events []model.SimEvent
	var created model.ActiveChaosEvent

	switch kind {
	case model.ChaosNodeCrash:
		preferredOrder := map[model.NodeKind]int{
			model.NodeAppServer:  0,
			model.NodeCache:      1,
			model.NodeSQLDB:      2,
			model.NodeTranscoder: 3,
		}
		var preferredIdx, fallbackIdx, degradedIdx []int
		for i, n := range state.Nodes {
			if e.catalogEntry(n.Kind).IsSource || n.Kind == model.NodeMonitor {
				continue
			}
			if n.Status == model.StatusHealthy || n.Status == model.StatusStressed {
				if _, isPref := preferredOrder[n.Kind]; isPref {
					preferredIdx = append(preferredIdx, i)
				}
				fallbackIdx = append(fallbackIdx, i)
			} else if n.Status != model.StatusDown {
				degradedIdx = append(degradedIdx, i)
			}
		}

		pool := preferredIdx
		if len(pool) == 0 {
			pool = fallbackIdx
		}
		if len(pool) == 0 {
			pool = degradedIdx
		}
		if len(pool) == 0 {
			return model.ActiveChaosEvent{}, nil
		}

		sort.Slice(pool, func(a, b int) bool {
			na := state.Nodes[pool[a]]
			nb := state.Nodes[pool[b]]
			ra, okA := preferredOrder[na.Kind]
			if !okA {
				ra = 99
			}
			rb, okB := preferredOrder[nb.Kind]
			if !okB {
				rb = 99
			}
			if ra != rb {
				return ra < rb
			}
			return na.ID < nb.ID
		})

		seed := int(math.Floor(state.Telemetry.ElapsedSec)) + state.ChaosSurvivedCount + len(state.ActiveChaos)
		victim := &state.Nodes[pool[absInt(seed)%len(pool)]]
		victim.Health = 0
		victim.Status = model.StatusDown
		victim.LoadRatio = 0
		victim.AcceptRatio = 0
		victim.RepairProgress = 0
		victim.PulseIntensity = 1.0
		victim.EffectiveCapQps = 0

		victimName := nodeDisplayName(e, *victim)
		created = model.ActiveChaosEvent{
			ID:               e.nextID("chaos"),
			Type:             model.ChaosNodeCrash,
			Title:            fmt.Sprintf("Node Crash: %s", victimName),
			Description:      fmt.Sprintf("%s went offline unexpectedly. Click the node or Repair Now to recover, or let redundant peers absorb the traffic.", victimName),
			RemainingSeconds: 10,
			DurationSeconds:  10,
			TargetNodeID:     victim.ID,
		}
		state.ActiveChaos = append(state.ActiveChaos, created)
		events = append(events,
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventFault,
				NodeID:      victim.ID,
				GridX:       victim.GridX,
				GridY:       victim.GridY,
				Label:       "CRASH",
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventChaosStarted,
				NodeID:      victim.ID,
				GridX:       victim.GridX,
				GridY:       victim.GridY,
				Label:       created.Title,
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
		)

	case model.ChaosCelebritySpike:
		state.ActiveChaos = filterOutChaosType(state.ActiveChaos, model.ChaosCelebritySpike)
		created = model.ActiveChaosEvent{
			ID:               e.nextID("chaos"),
			Type:             model.ChaosCelebritySpike,
			Title:            "Morning Burst Spike (2.2×)",
			Description:      "The 6 AM Moments burst is driving 2.2× normal read and burst traffic across your Go APIs, caches, and databases.",
			RemainingSeconds: 12,
			DurationSeconds:  12,
		}
		state.ActiveChaos = append(state.ActiveChaos, created)
		src := e.findSourceNode(state.Nodes, model.NodeCelebritySource)
		gx, gy, nodeID := 0, 0, ""
		if src != nil {
			gx, gy, nodeID = src.GridX, src.GridY, src.ID
		}
		events = append(events,
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventFault,
				NodeID:      nodeID,
				GridX:       gx,
				GridY:       gy,
				Label:       "2.2× BURST",
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventChaosStarted,
				NodeID:      nodeID,
				GridX:       gx,
				GridY:       gy,
				Label:       created.Title,
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
		)

	case model.ChaosDDoSWave:
		state.ActiveChaos = filterOutChaosType(state.ActiveChaos, model.ChaosDDoSWave)
		created = model.ActiveChaosEvent{
			ID:               e.nextID("chaos"),
			Type:             model.ChaosDDoSWave,
			Title:            "Bot & AST Abuse Wave",
			Description:      "+180 req/s of credential stuffing and GraphQL AST abuse traffic arriving. Block it at the Auth Gateway before it reaches Go APIs.",
			RemainingSeconds: 12,
			DurationSeconds:  12,
		}
		state.ActiveChaos = append(state.ActiveChaos, created)
		src := e.findSourceNode(state.Nodes, model.NodeInternet)
		gx, gy, nodeID := 0, 0, ""
		if src != nil {
			gx, gy, nodeID = src.GridX, src.GridY, src.ID
		}
		events = append(events,
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventFault,
				NodeID:      nodeID,
				GridX:       gx,
				GridY:       gy,
				Label:       "ABUSE +180",
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventChaosStarted,
				NodeID:      nodeID,
				GridX:       gx,
				GridY:       gy,
				Label:       created.Title,
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
		)

	case model.ChaosFreightSurge:
		state.ActiveChaos = filterOutChaosType(state.ActiveChaos, model.ChaosFreightSurge)
		created = model.ActiveChaosEvent{
			ID:               e.nextID("chaos"),
			Type:             model.ChaosFreightSurge,
			Title:            "Wearable Batch Surge",
			Description:      "+70 req/s of bulk wearable and lab sync batches arriving. Split uploads at the Ingestion Splitter so Go APIs do not jam.",
			RemainingSeconds: 12,
			DurationSeconds:  12,
		}
		state.ActiveChaos = append(state.ActiveChaos, created)
		src := e.findSourceNode(state.Nodes, model.NodeInternet)
		gx, gy, nodeID := 0, 0, ""
		if src != nil {
			gx, gy, nodeID = src.GridX, src.GridY, src.ID
		}
		events = append(events,
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventFault,
				NodeID:      nodeID,
				GridX:       gx,
				GridY:       gy,
				Label:       "BATCH +70",
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
			model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventChaosStarted,
				NodeID:      nodeID,
				GridX:       gx,
				GridY:       gy,
				Label:       created.Title,
				Detail:      created.Description,
				TimestampMs: nowMs,
			},
		)

	case model.ChaosRegionBrownout:
		state.ActiveChaos = filterOutChaosType(state.ActiveChaos, model.ChaosRegionBrownout)

		nodeByID := make(map[string]model.CityNode, len(state.Nodes))
		for _, n := range state.Nodes {
			nodeByID[n.ID] = n
		}
		outDegree := make(map[string]int, len(state.Nodes))
		var activeEdgeIdx []int
		for i, edge := range state.Edges {
			if !edge.Severed {
				outDegree[edge.From]++
				activeEdgeIdx = append(activeEdgeIdx, i)
			}
		}

		var redundantIdx []int
		for _, idx := range activeEdgeIdx {
			edge := state.Edges[idx]
			_, okFrom := nodeByID[edge.From]
			toNode, okTo := nodeByID[edge.To]
			if okFrom && okTo && toNode.Kind != model.NodeMonitor && outDegree[edge.From] >= 2 {
				redundantIdx = append(redundantIdx, idx)
			}
		}

		severPool := activeEdgeIdx
		hasRedundant := len(redundantIdx) > 0
		if hasRedundant {
			severPool = redundantIdx
		}
		maxToSever := 0
		if len(activeEdgeIdx) >= 4 {
			maxToSever = 2
		} else if len(activeEdgeIdx) >= 2 {
			maxToSever = 1
		}

		severedIDs := make([]string, 0, maxToSever)
		for _, idx := range severPool {
			if len(severedIDs) >= maxToSever {
				break
			}
			edge := &state.Edges[idx]
			if hasRedundant && outDegree[edge.From] <= 1 {
				continue
			}
			edge.Severed = true
			edge.Utilization = 0
			edge.EdgeQps = 0
			edge.ActivePackets = 0
			edge.PacketBreakdown = nil
			edge.DominantPacketKind = ""
			if outDegree[edge.From] > 0 {
				outDegree[edge.From]--
			}
			severedIDs = append(severedIDs, edge.ID)

			if target, ok := nodeByID[edge.To]; ok {
				events = append(events, model.SimEvent{
					ID:          e.nextID("ev"),
					Kind:        model.EventFault,
					NodeID:      target.ID,
					GridX:       target.GridX,
					GridY:       target.GridY,
					Label:       "WIRE LOST",
					Detail:      fmt.Sprintf("Link %s severed during region brownout", edge.ID),
					TimestampMs: nowMs,
				})
			}
		}

		var healthyIdx []int
		for i, n := range state.Nodes {
			if !e.catalogEntry(n.Kind).IsSource && n.Kind != model.NodeMonitor &&
				n.Status != model.StatusDown && n.Health > 45 {
				healthyIdx = append(healthyIdx, i)
			}
		}
		var brownoutNodeID string
		gx, gy := 0, 0
		if len(healthyIdx) > 0 {
			seed := int(math.Floor(state.Telemetry.ElapsedSec)) + state.ChaosSurvivedCount
			target := &state.Nodes[healthyIdx[absInt(seed)%len(healthyIdx)]]
			target.Health = 45
			target.Status = model.StatusStressed
			target.PulseIntensity = 1.0
			brownoutNodeID = target.ID
			gx, gy = target.GridX, target.GridY
			events = append(events, model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventFault,
				NodeID:      target.ID,
				GridX:       target.GridX,
				GridY:       target.GridY,
				Label:       "SLOWDOWN 45%",
				Detail:      fmt.Sprintf("%s dropped to 45%% health during region brownout", nodeDisplayName(e, *target)),
				TimestampMs: nowMs,
			})
		}

		desc := "Regional network brownout dropped one service node to 45% health."
		if len(severedIDs) == 1 {
			desc = "1 link severed and one service node dropped to 45% health."
		} else if len(severedIDs) > 1 {
			desc = fmt.Sprintf("%d links severed and one service node dropped to 45%% health.", len(severedIDs))
		}
		created = model.ActiveChaosEvent{
			ID:               e.nextID("chaos"),
			Type:             model.ChaosRegionBrownout,
			Title:            "Region Brownout",
			Description:      desc,
			RemainingSeconds: 12,
			DurationSeconds:  12,
			TargetNodeID:     brownoutNodeID,
			SeveredEdgeIDs:   severedIDs,
		}
		state.ActiveChaos = append(state.ActiveChaos, created)
		events = append(events, model.SimEvent{
			ID:          e.nextID("ev"),
			Kind:        model.EventChaosStarted,
			NodeID:      brownoutNodeID,
			GridX:       gx,
			GridY:       gy,
			Label:       created.Title,
			Detail:      created.Description,
			TimestampMs: nowMs,
		})
	}

	return created, events
}

// TriggerChaos injects a chaos fault event into state, updates steady-state
// telemetry immediately, and returns the created event plus emitted SimEvents.
func (e *Engine) TriggerChaos(
	state *model.SimulationState,
	mission model.MissionDefinition,
	kind model.ChaosEventType,
) (model.ActiveChaosEvent, []model.SimEvent) {
	created, events := e.triggerChaosInternal(state, kind)
	if created.ID != "" {
		e.RecalculateLiveMetrics(state, mission)
	}
	return created, events
}

// RepairNode advances a down/repairing/degraded/stressed node's recovery by
// +0.55 repairProgress (restoring immediately to healthy/100% once >= 1.0)
// and emits a repair SimEvent.
func (e *Engine) RepairNode(
	state *model.SimulationState,
	mission model.MissionDefinition,
	nodeID string,
) (bool, *model.CityNode, []model.SimEvent) {
	idx := -1
	for i := range state.Nodes {
		if state.Nodes[i].ID == nodeID {
			idx = i
			break
		}
	}
	if idx == -1 {
		return false, nil, nil
	}

	target := &state.Nodes[idx]
	if e.catalogEntry(target.Kind).IsSource {
		return false, nil, nil
	}
	if target.Status == model.StatusHealthy && target.Health >= 99.5 && target.RepairProgress <= 0 {
		nodeCopy := *target
		return false, &nodeCopy, nil
	}

	nowMs := time.Now().UnixMilli()
	name := nodeDisplayName(e, *target)
	var events []model.SimEvent

	switch target.Status {
	case model.StatusDown, model.StatusRepairing, model.StatusDegraded:
		nextProgress := target.RepairProgress + 0.55
		if nextProgress >= 1.0 {
			target.Status = model.StatusHealthy
			target.Health = 100
			target.RepairProgress = 0
			target.PulseIntensity = 1.0
			state.Telemetry.RepairedCount++
			events = append(events, model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventRepair,
				NodeID:      target.ID,
				GridX:       target.GridX,
				GridY:       target.GridY,
				Label:       "ONLINE",
				Detail:      fmt.Sprintf("%s manually restored to healthy", name),
				TimestampMs: nowMs,
			})
		} else {
			target.Status = model.StatusRepairing
			target.RepairProgress = round3(nextProgress)
			target.Health = math.Max(target.Health, math.Round(20+nextProgress*65))
			target.PulseIntensity = 1.0
			events = append(events, model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventRepair,
				NodeID:      target.ID,
				GridX:       target.GridX,
				GridY:       target.GridY,
				Label:       "REPAIRING",
				Detail:      fmt.Sprintf("%s repair accelerated to %d%%", name, int(math.Round(nextProgress*100))),
				TimestampMs: nowMs,
			})
		}

	default:
		// Stressed or partially heated node (e.g., 45% health after region brownout)
		target.Health = math.Min(100, target.Health+55)
		target.PulseIntensity = 1.0
		if target.Health >= 100 {
			target.Status = model.StatusHealthy
			target.RepairProgress = 0
			state.Telemetry.RepairedCount++
			events = append(events, model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventRepair,
				NodeID:      target.ID,
				GridX:       target.GridX,
				GridY:       target.GridY,
				Label:       "ONLINE",
				Detail:      fmt.Sprintf("%s restored to 100%% health", name),
				TimestampMs: nowMs,
			})
		} else {
			events = append(events, model.SimEvent{
				ID:          e.nextID("ev"),
				Kind:        model.EventRepair,
				NodeID:      target.ID,
				GridX:       target.GridX,
				GridY:       target.GridY,
				Label:       "REPAIRING",
				Detail:      fmt.Sprintf("%s health boosted to %d%%", name, int(math.Round(target.Health))),
				TimestampMs: nowMs,
			})
		}
	}

	e.RecalculateLiveMetrics(state, mission)
	updatedCopy := state.Nodes[idx]
	return true, &updatedCopy, events
}

// Step advances the simulation state in place by dt seconds (scaled by Speed),
// handling auto-chaos, fault expiry, analytical two-pass flow, node health,
// telemetry smoothing, and objective sustain progression.
func (e *Engine) Step(
	state *model.SimulationState,
	mission model.MissionDefinition,
	dt float64,
) []model.SimEvent {
	if !state.Running {
		return nil
	}
	speed := state.Speed
	if speed != 1 && speed != 2 && speed != 4 {
		speed = 1
	}
	stepDt := clampFloat(dt, 0, 0.1) * float64(speed)
	if stepDt <= 0 {
		return nil
	}

	var events []model.SimEvent

	// 1. Auto-chaos schedule (pauses while no edges are wired).
	if len(state.Edges) > 0 &&
		mission.AutoChaos != nil &&
		mission.AutoChaos.IntervalSec > 0 &&
		len(mission.AutoChaos.Types) > 0 {
		interval := mission.AutoChaos.IntervalSec
		prevAuto := state.AutoChaosElapsed
		nextAuto := prevAuto + stepDt
		state.AutoChaosElapsed = nextAuto

		prevBucket := int(math.Floor(prevAuto / interval))
		nextBucket := int(math.Floor(nextAuto / interval))
		if nextBucket > prevBucket && nextBucket >= 1 && len(state.ActiveChaos) == 0 {
			chaosKind := mission.AutoChaos.Types[(nextBucket-1)%len(mission.AutoChaos.Types)]
			_, chaosEvents := e.triggerChaosInternal(state, chaosKind)
			events = append(events, chaosEvents...)
		}
	}

	// 2. Advance & expire active chaos events.
	restoredBrownoutEdges := false
	nextActiveChaos := make([]model.ActiveChaosEvent, 0, len(state.ActiveChaos))
	for _, ev := range state.ActiveChaos {
		remaining := ev.RemainingSeconds - stepDt
		elapsedEv := ev.DurationSeconds - remaining

		targetRepaired := false
		if ev.Type == model.ChaosNodeCrash && ev.TargetNodeID != "" {
			for _, n := range state.Nodes {
				if n.ID == ev.TargetNodeID && n.Status == model.StatusHealthy {
					targetRepaired = true
					break
				}
			}
		}

		if remaining > 0 && !(targetRepaired && elapsedEv >= 2.5) {
			ev.RemainingSeconds = remaining
			nextActiveChaos = append(nextActiveChaos, ev)
		} else {
			if ev.Type == model.ChaosRegionBrownout {
				restoredBrownoutEdges = true
			}
			if state.Telemetry.AvailabilityPct >= 80 || targetRepaired {
				state.ChaosSurvivedCount++
			}
		}
	}
	state.ActiveChaos = nextActiveChaos

	hasRegionBrownout := false
	for _, ev := range state.ActiveChaos {
		if ev.Type == model.ChaosRegionBrownout {
			hasRegionBrownout = true
			break
		}
	}
	if restoredBrownoutEdges && !hasRegionBrownout {
		for i := range state.Edges {
			if state.Edges[i].Severed {
				state.Edges[i].Severed = false
			}
		}
	}

	// 3. Compute effective traffic mix and solve two-pass analytical flow.
	prevElapsed := state.Telemetry.ElapsedSec
	mix := e.EffectiveTrafficMix(*state, mission)
	ctx := buildGraphContext(e, state.Nodes, state.Edges)
	flow := e.solveTrafficFlow(state.Nodes, state.Edges, ctx, mix, state.StackProfile, hasRegionBrownout, stepDt)

	// 4. Step node health, heat drain, auto-heal & counters.
	newlyRepaired, nodeEvents := e.stepNodeHealthAndCounters(
		state.Nodes,
		flow,
		state.StackProfile,
		ctx.hasActiveMonitor,
		ctx.healthyMonitorCount,
		stepDt,
		prevElapsed,
	)
	events = append(events, nodeEvents...)

	// 5. Update edge telemetry (QPS, utilization, packet breakdown, dominant kind).
	nextCtx := buildGraphContext(e, state.Nodes, state.Edges)
	e.applyEdgeTelemetry(state.Edges, nextCtx, flow)

	// 6. Compute smoothed telemetry snapshot.
	state.Telemetry = e.computeTelemetrySnapshot(
		state.Telemetry,
		state.Nodes,
		flow,
		mission,
		state.StackProfile,
		ctx.hasActiveMonitor,
		newlyRepaired,
		stepDt,
		false,
	)

	// 7. Evaluate mission objectives & rolling sustain progress (sticky completion).
	if len(mission.Objectives) > 0 && mission.SustainSeconds > 0 {
		evals := e.EvaluateObjectives(*state, mission)
		allPassed := true
		for _, ev := range evals {
			if !ev.Passed {
				allPassed = false
				break
			}
		}

		if allPassed {
			state.SustainProgressSec = math.Min(mission.SustainSeconds, state.SustainProgressSec+stepDt)
			if state.SustainProgressSec >= mission.SustainSeconds && !state.MissionComplete {
				state.MissionComplete = true
				events = append(events, model.SimEvent{
					ID:          e.nextID("ev"),
					Kind:        model.EventMissionComplete,
					Label:       "MISSION COMPLETE",
					Detail:      fmt.Sprintf("%s sustained all objectives for %.1fs", mission.Code, mission.SustainSeconds),
					TimestampMs: time.Now().UnixMilli(),
				})
			}
		} else if !state.MissionComplete {
			state.SustainProgressSec = math.Max(0, state.SustainProgressSec-stepDt*0.75)
		}
	}

	return events
}
