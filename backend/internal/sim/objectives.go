package sim

import (
	"fmt"
	"math"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

// EvaluateObjectives evaluates all declarative mission objectives against the
// current simulation topology and telemetry snapshot.
func (e *Engine) EvaluateObjectives(
	state model.SimulationState,
	mission model.MissionDefinition,
) []model.ObjectiveEvaluation {
	out := make([]model.ObjectiveEvaluation, 0, len(mission.Objectives))
	for _, obj := range mission.Objectives {
		passed, currentText := e.evalRule(state, mission, obj.Rule)
		out = append(out, model.ObjectiveEvaluation{
			ID:          obj.ID,
			Label:       obj.Label,
			Detail:      obj.Detail,
			Passed:      passed,
			CurrentText: currentText,
			TargetText:  obj.TargetText,
		})
	}
	return out
}

func formatHourlyCost(cost float64) string {
	if math.Abs(cost-math.Round(cost)) < 0.05 {
		return fmt.Sprintf("$%.0f/hr", math.Round(cost))
	}
	return fmt.Sprintf("$%.1f/hr", cost)
}

func countNodesByKind(nodes []model.CityNode, kind model.NodeKind) int {
	count := 0
	for _, n := range nodes {
		if n.Kind == kind {
			count++
		}
	}
	return count
}

func kindSet(primary model.NodeKind, list []model.NodeKind) map[model.NodeKind]bool {
	set := make(map[model.NodeKind]bool, len(list)+1)
	if primary != "" {
		set[primary] = true
	}
	for _, k := range list {
		if k != "" {
			set[k] = true
		}
	}
	return set
}

func countWiredTargets(
	nodes []model.CityNode,
	edges []model.CityEdge,
	fromKinds map[model.NodeKind]bool,
	toKinds map[model.NodeKind]bool,
) int {
	nodeKindByID := make(map[string]model.NodeKind, len(nodes))
	for _, n := range nodes {
		nodeKindByID[n.ID] = n.Kind
	}
	matchedTargets := make(map[string]struct{})
	for _, edge := range edges {
		srcKind, okSrc := nodeKindByID[edge.From]
		dstKind, okDst := nodeKindByID[edge.To]
		if !okSrc || !okDst {
			continue
		}
		if len(fromKinds) > 0 && !fromKinds[srcKind] {
			continue
		}
		if len(toKinds) > 0 && !toKinds[dstKind] {
			continue
		}
		matchedTargets[edge.To] = struct{}{}
	}
	return len(matchedTargets)
}

func hasDirectedPathBetweenKinds(
	nodes []model.CityNode,
	edges []model.CityEdge,
	startKind model.NodeKind,
	targetKind model.NodeKind,
) bool {
	kindByID := make(map[string]model.NodeKind, len(nodes))
	adj := make(map[string][]string, len(nodes))
	queue := make([]string, 0, len(nodes))
	visited := make(map[string]bool, len(nodes))

	for _, n := range nodes {
		kindByID[n.ID] = n.Kind
		if n.Kind == startKind {
			queue = append(queue, n.ID)
			visited[n.ID] = true
		}
	}
	if len(queue) == 0 {
		return false
	}

	for _, edge := range edges {
		adj[edge.From] = append(adj[edge.From], edge.To)
	}

	for head := 0; head < len(queue); head++ {
		curr := queue[head]
		for _, nextID := range adj[curr] {
			if kindByID[nextID] == targetKind {
				return true
			}
			if !visited[nextID] {
				visited[nextID] = true
				queue = append(queue, nextID)
			}
		}
	}
	return false
}

func ruleMinCount(rule model.ObjectiveRule, defaultMin int) int {
	if rule.MinCount > 0 {
		return rule.MinCount
	}
	if rule.Threshold > 0 {
		return int(math.Round(rule.Threshold))
	}
	return defaultMin
}

func (e *Engine) evalRule(
	state model.SimulationState,
	mission model.MissionDefinition,
	rule model.ObjectiveRule,
) (bool, string) {
	t := state.Telemetry
	hasFlow := t.DeliveredQps > 0 || t.TotalCompleted > 0

	switch rule.Kind {
	case model.RuleAvailabilityMin:
		if !hasFlow && t.IncomingQps <= 0 {
			return false, "—"
		}
		passed := hasFlow && t.AvailabilityPct >= rule.Threshold-1e-6
		return passed, fmt.Sprintf("%.1f%%", t.AvailabilityPct)

	case model.RuleP99Max:
		if !hasFlow && t.P99LatencyMs <= 0 {
			return false, "—"
		}
		passed := hasFlow && t.P99LatencyMs > 0 && t.P99LatencyMs <= rule.Threshold+1e-6
		return passed, fmt.Sprintf("%dms", int(math.Round(t.P99LatencyMs)))

	case model.RuleCostMax:
		budget := rule.Threshold
		if budget <= 0 {
			budget = mission.BudgetPerHour
		}
		passed := t.CostPerHour <= budget+1e-6
		return passed, formatHourlyCost(t.CostPerHour)

	case model.RuleCacheHitMin:
		passed := t.CacheHitRatePct >= rule.Threshold-1e-6
		return passed, fmt.Sprintf("%.1f%%", t.CacheHitRatePct)

	case model.RuleCdnOffloadMin:
		passed := t.CdnOffloadPct >= rule.Threshold-1e-6
		return passed, fmt.Sprintf("%.1f%%", t.CdnOffloadPct)

	case model.RuleChunkedFreightMin:
		passed := t.ChunkedFreightPct >= rule.Threshold-1e-6
		return passed, fmt.Sprintf("%.1f%%", t.ChunkedFreightPct)

	case model.RuleBlockedAttackPctMin:
		mix := e.EffectiveTrafficMix(state, mission)
		denom := math.Max(t.BlockedAttackQps+t.LeakedAttackQps, mix.Attack)
		pct := 0.0
		if denom > 0 {
			pct = clampFloat((t.BlockedAttackQps/denom)*100.0, 0, 100)
		}
		passed := denom > 0 && pct >= rule.Threshold-1e-6
		return passed, fmt.Sprintf("%.1f%%", pct)

	case model.RuleLeakedAttackMax:
		hasActivity := t.IncomingQps > 0 || t.TotalCompleted > 0 || t.BlockedAttackQps > 0
		passed := hasActivity && t.LeakedAttackQps <= rule.Threshold+1e-6
		return passed, fmt.Sprintf("%.1f/s", t.LeakedAttackQps)

	case model.RuleDurabilityMin:
		passed := t.DurabilityPct >= rule.Threshold-1e-6
		return passed, fmt.Sprintf("%.2f%%", t.DurabilityPct)

	case model.RuleGradeIn:
		allowed := false
		for _, g := range rule.AllowedGrades {
			if t.OverallGrade == g {
				allowed = true
				break
			}
		}
		passed := hasFlow && allowed
		return passed, fmt.Sprintf("Grade %s", t.OverallGrade)

	case model.RulePillarsMin:
		minRel := rule.MinReliability
		minScale := rule.MinScalability
		if minRel == 0 && minScale == 0 && rule.Threshold > 0 {
			minRel = rule.Threshold
			minScale = rule.Threshold
		}
		passed := t.ReliabilityScore >= minRel-1e-6 && t.ScalabilityScore >= minScale-1e-6
		return passed, fmt.Sprintf("Rel %d · Scale %d", int(math.Round(t.ReliabilityScore)), int(math.Round(t.ScalabilityScore)))

	case model.RuleChaosSurvivedMin:
		minReq := ruleMinCount(rule, 1)
		passed := state.ChaosSurvivedCount >= minReq
		return passed, fmt.Sprintf("%d/%d survived", state.ChaosSurvivedCount, minReq)

	case model.RuleSpofMax:
		maxAllowed := int(math.Round(rule.Threshold))
		count := len(t.SpofNodes)
		passed := count <= maxAllowed
		if count == 1 {
			return passed, "1 SPOF"
		}
		return passed, fmt.Sprintf("%d SPOFs", count)

	case model.RuleNodeCountMin:
		minReq := ruleMinCount(rule, 1)
		count := countNodesByKind(state.Nodes, rule.NodeKind)
		passed := count >= minReq
		return passed, fmt.Sprintf("%d/%d placed", count, minReq)

	case model.RuleAllKindsPresent:
		present := 0
		for _, k := range rule.RequiredKinds {
			if countNodesByKind(state.Nodes, k) > 0 {
				present++
			}
		}
		passed := present == len(rule.RequiredKinds)
		return passed, fmt.Sprintf("%d/%d placed", present, len(rule.RequiredKinds))

	case model.RulePathSequence:
		n := len(rule.PathKinds)
		if n == 0 {
			return true, "Connected"
		}
		if n == 1 {
			ok := countNodesByKind(state.Nodes, rule.PathKinds[0]) > 0
			if ok {
				return true, "Connected"
			}
			return false, "Missing node"
		}
		matched := 0
		for i := 0; i < n-1; i++ {
			if hasDirectedPathBetweenKinds(state.Nodes, state.Edges, rule.PathKinds[i], rule.PathKinds[i+1]) {
				matched++
			}
		}
		if matched == n-1 {
			return true, "Connected"
		}
		return false, fmt.Sprintf("%d/%d hops wired", matched, n-1)

	case model.RuleEdgeFanoutMin:
		fromSet := kindSet(rule.FromKind, rule.FromAny)
		toSet := kindSet(rule.ToKind, rule.ToAny)
		if len(toSet) == 0 && rule.NodeKind != "" {
			toSet[rule.NodeKind] = true
		}
		minReq := ruleMinCount(rule, 1)
		count := countWiredTargets(state.Nodes, state.Edges, fromSet, toSet)
		return count >= minReq, fmt.Sprintf("%d/%d wired", count, minReq)

	case model.RuleEdgeFromAnyTo:
		fromSet := kindSet(rule.FromKind, rule.FromAny)
		toSet := kindSet(rule.ToKind, rule.ToAny)
		if len(toSet) == 0 && rule.NodeKind != "" {
			toSet[rule.NodeKind] = true
		}
		minReq := ruleMinCount(rule, 1)
		count := countWiredTargets(state.Nodes, state.Edges, fromSet, toSet)
		passed := count >= minReq
		if minReq <= 1 {
			if passed {
				return true, "Wired"
			}
			return false, "Not wired"
		}
		return passed, fmt.Sprintf("%d/%d wired", count, minReq)

	case model.RuleEdgeFromToAny:
		fromSet := kindSet(rule.FromKind, rule.FromAny)
		toSet := kindSet(rule.ToKind, rule.ToAny)
		if len(toSet) == 0 && rule.NodeKind != "" {
			toSet[rule.NodeKind] = true
		}
		minReq := ruleMinCount(rule, 1)
		count := countWiredTargets(state.Nodes, state.Edges, fromSet, toSet)
		passed := count >= minReq
		if minReq <= 1 {
			if passed {
				return true, "Wired"
			}
			return false, "Not wired"
		}
		return passed, fmt.Sprintf("%d/%d wired", count, minReq)

	case model.RuleWiredTargetCountMin:
		fromSet := kindSet(rule.FromKind, rule.FromAny)
		toSet := kindSet(rule.ToKind, rule.ToAny)
		if len(toSet) == 0 && rule.NodeKind != "" {
			toSet[rule.NodeKind] = true
		}
		minReq := ruleMinCount(rule, 1)
		count := countWiredTargets(state.Nodes, state.Edges, fromSet, toSet)
		return count >= minReq, fmt.Sprintf("%d/%d wired", count, minReq)

	case model.RuleCompoundAll:
		if len(rule.SubRules) == 0 {
			return true, "Met"
		}
		allPassed := true
		passedCount := 0
		parts := make([]string, 0, len(rule.SubRules))
		for _, sub := range rule.SubRules {
			ok, txt := e.evalRule(state, mission, sub)
			if ok {
				passedCount++
			} else {
				allPassed = false
			}
			parts = append(parts, txt)
		}
		if len(parts) <= 2 {
			return allPassed, strings.Join(parts, " · ")
		}
		return allPassed, fmt.Sprintf("%d/%d checks met", passedCount, len(rule.SubRules))

	default:
		return false, "—"
	}
}
