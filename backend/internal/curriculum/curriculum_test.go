package curriculum

import (
	"encoding/json"
	"fmt"
	"html"
	"math"
	"strings"
	"testing"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/sim"
)

func TestCurriculumCompletenessAndOrdering(t *testing.T) {
	missions := AllMissions()
	if len(missions) != 15 {
		t.Fatalf("expected 15 missions, got %d", len(missions))
	}

	scored := model.ScoredMissionIDs()
	if len(scored) != 14 {
		t.Fatalf("expected 14 scored mission IDs, got %d", len(scored))
	}

	expectedIDs := append(append([]string{}, scored...), "sandbox")
	seenIDs := make(map[string]bool)

	for idx, m := range missions {
		wantOrder := idx + 1
		if m.Order != wantOrder {
			t.Errorf("mission %s: order=%d, want %d", m.ID, m.Order, wantOrder)
		}
		if m.ID != expectedIDs[idx] {
			t.Errorf("mission index %d: ID=%q, want %q", idx, m.ID, expectedIDs[idx])
		}
		if seenIDs[m.ID] {
			t.Errorf("duplicate mission ID %q", m.ID)
		}
		seenIDs[m.ID] = true

		if _, ok := GetMission(m.ID); !ok {
			t.Errorf("GetMission(%q) returned false", m.ID)
		}
		if m.GridCols != 50 || m.GridRows != 20 {
			t.Errorf("mission %s: grid=%dx%d, want 50x20", m.ID, m.GridCols, m.GridRows)
		}
		if strings.TrimSpace(m.Title) == "" || strings.TrimSpace(m.Subtitle) == "" {
			t.Errorf("mission %s: empty title or subtitle", m.ID)
		}
		if strings.TrimSpace(m.TaylorNote) == "" {
			t.Errorf("mission %s: empty TaylorNote", m.ID)
		}
		if strings.TrimSpace(m.OnoraCodeAnchor) == "" {
			t.Errorf("mission %s: empty OnoraCodeAnchor", m.ID)
		}
		if len(m.Objectives) < 3 {
			t.Errorf("mission %s: expected >= 3 objectives, got %d", m.ID, len(m.Objectives))
		}
		if len(m.Hints) < 3 {
			t.Errorf("mission %s: expected >= 3 hints, got %d", m.ID, len(m.Hints))
		}
		if len(m.StaffProbes) < 2 {
			t.Errorf("mission %s: expected >= 2 staffProbes, got %d", m.ID, len(m.StaffProbes))
		}
	}

	if len(MissionMap()) != 15 {
		t.Errorf("MissionMap length = %d, want 15", len(MissionMap()))
	}
}

func TestCatalogGuidesStacksAndPackets(t *testing.T) {
	validTokens := map[string]bool{
		"accent": true, "accent2": true, "text": true, "muted": true,
		"success": true, "warning": true, "danger": true, "info": true,
		"provider-coach": true, "provider-physician": true, "provider-admin": true,
		"provider-desk": true, "provider-5": true, "provider-6": true,
	}

	catalog := NodeCatalog()
	guides := ComponentGuides()
	stacks := StackProfiles()
	packets := PacketSpecs()

	allKinds := model.AllNodeKinds()
	if len(catalog) != len(allKinds) {
		t.Fatalf("NodeCatalog has %d entries, want %d", len(catalog), len(allKinds))
	}
	if len(guides) != len(allKinds) {
		t.Fatalf("ComponentGuides has %d entries, want %d", len(guides), len(allKinds))
	}

	for _, kind := range allKinds {
		entry, ok := catalog[kind]
		if !ok {
			t.Errorf("NodeCatalog missing %q", kind)
			continue
		}
		if !validTokens[entry.AccentToken] {
			t.Errorf("NodeCatalog[%s].AccentToken = %q not in canonical Onora token set", kind, entry.AccentToken)
		}
		if entry.BaseCapacityQps <= 0 {
			t.Errorf("NodeCatalog[%s].BaseCapacityQps = %v, want > 0", kind, entry.BaseCapacityQps)
		}
		if strings.TrimSpace(entry.OnoraAnchor) == "" {
			t.Errorf("NodeCatalog[%s].OnoraAnchor is empty", kind)
		}

		g, ok := guides[kind]
		if !ok {
			t.Errorf("ComponentGuides missing %q", kind)
			continue
		}
		if g.MaxCount <= 0 {
			t.Errorf("ComponentGuides[%s].MaxCount = %d, want > 0", kind, g.MaxCount)
		}
		if strings.TrimSpace(g.WhatIsIt) == "" || strings.TrimSpace(g.ScalingRule) == "" {
			t.Errorf("ComponentGuides[%s] has empty educational prose", kind)
		}
	}

	// Verify all 4 exposed numeric knobs exist in ComponentGuides
	knobFields := map[string]bool{}
	for _, g := range guides {
		for _, k := range g.NumericKnobs {
			knobFields[k.Field] = true
			if k.Min >= k.Max || k.Step <= 0 || k.DefaultValue < k.Min || k.DefaultValue > k.Max {
				t.Errorf("invalid numeric knob %s on %s: %+v", k.Field, g.Kind, k)
			}
		}
	}
	for _, want := range []string{"rateLimitRps", "shardCount", "chunkFactor", "dbPoolSize"} {
		if !knobFields[want] {
			t.Errorf("missing numeric knob %q in ComponentGuides", want)
		}
	}

	allStacks := model.AllStackProfileIDs()
	if len(stacks) != len(allStacks) {
		t.Fatalf("StackProfiles has %d entries, want %d", len(stacks), len(allStacks))
	}
	for _, stackID := range allStacks {
		sp, ok := stacks[stackID]
		if !ok {
			t.Errorf("StackProfiles missing %q", stackID)
			continue
		}
		if !validTokens[sp.BadgeToken] {
			t.Errorf("StackProfiles[%s].BadgeToken = %q not in canonical Onora token set", stackID, sp.BadgeToken)
		}
		if len(sp.Services) != len(allKinds) {
			t.Errorf("StackProfiles[%s].Services has %d entries, want %d", stackID, len(sp.Services), len(allKinds))
		}
		for _, kind := range allKinds {
			svc, ok := sp.Services[kind]
			if !ok {
				t.Errorf("StackProfiles[%s].Services missing %q", stackID, kind)
				continue
			}
			if svc.CostMultiplier <= 0 {
				t.Errorf("StackProfiles[%s].Services[%s].CostMultiplier = %v, want > 0", stackID, kind, svc.CostMultiplier)
			}
			if strings.TrimSpace(svc.ServiceName) == "" || strings.TrimSpace(svc.ShortLabel) == "" {
				t.Errorf("StackProfiles[%s].Services[%s] has empty name or shortLabel", stackID, kind)
			}
		}
	}

	allPackets := model.AllPacketKinds()
	if len(packets) != len(allPackets) {
		t.Fatalf("PacketSpecs has %d entries, want %d", len(packets), len(allPackets))
	}
	for _, pk := range allPackets {
		spec, ok := packets[pk]
		if !ok {
			t.Errorf("PacketSpecs missing %q", pk)
			continue
		}
		if !validTokens[spec.ColorToken] {
			t.Errorf("PacketSpecs[%s].ColorToken = %q not in canonical Onora token set", pk, spec.ColorToken)
		}
		if spec.Speed <= 0 || spec.PayloadKb <= 0 || spec.CargoBlocks <= 0 {
			t.Errorf("PacketSpecs[%s] invalid metrics: %+v", pk, spec)
		}
	}

	presets := ScalePresets()
	if len(presets) != 4 {
		t.Errorf("ScalePresets has %d entries, want 4", len(presets))
	}
}

func TestGuidesPredictionsDrillsGlossaryAndPlaybooks(t *testing.T) {
	missions := AllMissions()
	guides := LessonGuides()
	preds := Predictions()
	drills := Drills()
	glossary := Glossary()

	if len(guides) != 15 {
		t.Errorf("LessonGuides has %d entries, want 15", len(guides))
	}
	if len(preds) != 14 {
		t.Errorf("Predictions has %d entries, want 14", len(preds))
	}
	if len(drills) != 15 {
		t.Errorf("Drills has %d entries, want 15", len(drills))
	}
	if len(glossary) < 55 {
		t.Errorf("Glossary has %d terms, want >= 55", len(glossary))
	}

	seenTerms := map[string]bool{}
	for _, term := range glossary {
		if strings.TrimSpace(term.Name) == "" || strings.TrimSpace(term.Meaning) == "" || strings.TrimSpace(term.Example) == "" {
			t.Errorf("glossary term incomplete: %+v", term)
		}
		key := strings.ToLower(term.Name)
		if seenTerms[key] {
			t.Errorf("duplicate glossary term %q", term.Name)
		}
		seenTerms[key] = true
	}

	coveredSkills := map[model.InterviewPracticeSkill]bool{}

	for _, m := range missions {
		lg, ok := guides[m.ID]
		if !ok {
			t.Errorf("LessonGuides missing %q", m.ID)
		} else {
			if lg.MissionID != m.ID || len(lg.LabProcedure) < 3 || strings.TrimSpace(lg.GuideHeadline) == "" {
				t.Errorf("LessonGuide[%s] incomplete", m.ID)
			}
		}

		drill, ok := drills[m.ID]
		if !ok {
			t.Errorf("Drills missing %q", m.ID)
		} else {
			coveredSkills[drill.Skill] = true
			for _, sec := range drill.SecondarySkills {
				coveredSkills[sec] = true
			}
			if strings.TrimSpace(drill.Prompt) == "" || strings.TrimSpace(drill.WorkedAnswer) == "" || strings.TrimSpace(drill.ConcreteSpec) == "" {
				t.Errorf("Drill[%s] incomplete", m.ID)
			}
		}

		if m.ID != "sandbox" {
			pred, ok := preds[m.ID]
			if !ok {
				t.Errorf("Predictions missing scored mission %q", m.ID)
			} else {
				if len(pred.Options) != 3 {
					t.Errorf("Prediction[%s] has %d options, want 3", m.ID, len(pred.Options))
				}
				foundCorrect := false
				for _, opt := range pred.Options {
					if opt.ID == pred.CorrectOptionID {
						foundCorrect = true
					}
					if strings.TrimSpace(opt.Label) == "" || strings.TrimSpace(opt.Feedback) == "" {
						t.Errorf("Prediction[%s] option %q missing label or feedback", m.ID, opt.ID)
					}
				}
				if !foundCorrect {
					t.Errorf("Prediction[%s] correctOptionId %q does not match any option", m.ID, pred.CorrectOptionID)
				}
			}
		}

		pb, ok := GetPlaybook(m.ID)
		if !ok {
			t.Errorf("GetPlaybook(%q) returned false", m.ID)
			continue
		}
		if pb.MissionID != m.ID || strings.TrimSpace(pb.TopologyDiagram) == "" || strings.TrimSpace(pb.RealWorldSnippet.Code) == "" {
			t.Errorf("Playbook[%s] missing core fields", m.ID)
		}
		if len(pb.InterviewQA) < 3 {
			t.Errorf("Playbook[%s] has %d InterviewQA, want >= 3", m.ID, len(pb.InterviewQA))
		}

		rendered := RenderPlaybookHTML(pb)
		if len(rendered) < 1500 {
			t.Errorf("RenderPlaybookHTML(%s) unexpectedly short: %d bytes", m.ID, len(rendered))
		}
		for _, mustContain := range []string{"<!DOCTYPE html>", "#F6F1E7", "#13241C", "#B8932E", "Cormorant Garamond", "Lora", "Montserrat", "IBM Plex Mono", html.EscapeString(pb.Title)} {
			if !strings.Contains(rendered, mustContain) {
				t.Errorf("RenderPlaybookHTML(%s) missing %q", m.ID, mustContain)
			}
		}
		if err := assertNoEmoji(rendered); err != nil {
			t.Errorf("RenderPlaybookHTML(%s) failed emoji hygiene: %v", m.ID, err)
		}
	}

	requiredSkills := []model.InterviewPracticeSkill{
		model.SkillRequirements, model.SkillAPI, model.SkillSchemaIndex,
		model.SkillStorageMath, model.SkillRetryIdempotency, model.SkillAccessPrivacy,
		model.SkillObservability, model.SkillFailureRecovery, model.SkillStaffDecision,
	}
	for _, skill := range requiredSkills {
		if !coveredSkills[skill] {
			t.Errorf("interview drills missing coverage for skill %q", skill)
		}
	}
}

func TestTopologiesCoordinatesCapsAndBudgets(t *testing.T) {
	catalog := NodeCatalog()
	guides := ComponentGuides()
	stacks := StackProfiles()

	validateGraph := func(missionID, label string, nodes []model.BlueprintNodeSpec, edges []model.BlueprintEdgeSpec, unlocked map[model.NodeKind]bool) {
		t.Helper()
		nodeByID := make(map[string]model.BlueprintNodeSpec, len(nodes))
		coordUsed := make(map[string]string, len(nodes))
		kindCounts := make(map[model.NodeKind]int)

		for _, n := range nodes {
			if n.ID == "" {
				t.Errorf("%s (%s): node with empty ID", missionID, label)
			}
			if _, dup := nodeByID[n.ID]; dup {
				t.Errorf("%s (%s): duplicate node ID %q", missionID, label, n.ID)
			}
			nodeByID[n.ID] = n

			if !model.IsValidNodeKind(n.Kind) {
				t.Errorf("%s (%s): invalid node kind %q on %s", missionID, label, n.Kind, n.ID)
				continue
			}
			if n.GridX < 2 || n.GridX > 47 || n.GridY < 2 || n.GridY > 17 {
				t.Errorf("%s (%s): node %s coord (%d,%d) outside safe bounds [2..47]x[2..17]", missionID, label, n.ID, n.GridX, n.GridY)
			}
			coordKey := fmt.Sprintf("%d,%d", n.GridX, n.GridY)
			if prev, exists := coordUsed[coordKey]; exists {
				t.Errorf("%s (%s): coordinate collision at (%s) between %s and %s", missionID, label, coordKey, prev, n.ID)
			}
			coordUsed[coordKey] = n.ID

			if n.Tier != 0 && (n.Tier < 1 || n.Tier > 3) {
				t.Errorf("%s (%s): node %s invalid tier %d", missionID, label, n.ID, n.Tier)
			}
			kindCounts[n.Kind]++

			entry := catalog[n.Kind]
			if !entry.IsSource && !unlocked[n.Kind] {
				t.Errorf("%s (%s): node %s uses locked kind %q not in mission.UnlockedKinds", missionID, label, n.ID, n.Kind)
			}
		}

		for kind, count := range kindCounts {
			if maxCap := guides[kind].MaxCount; count > maxCap {
				t.Errorf("%s (%s): kind %q count %d exceeds MaxCount %d", missionID, label, kind, count, maxCap)
			}
		}

		edgeSeen := make(map[string]bool, len(edges))
		for _, e := range edges {
			if _, ok := nodeByID[e.From]; !ok {
				t.Errorf("%s (%s): edge from missing node %q", missionID, label, e.From)
			}
			if _, ok := nodeByID[e.To]; !ok {
				t.Errorf("%s (%s): edge to missing node %q", missionID, label, e.To)
			}
			if e.From == e.To {
				t.Errorf("%s (%s): self-loop edge on %q", missionID, label, e.From)
			}
			key := e.From + "->" + e.To
			if edgeSeen[key] {
				t.Errorf("%s (%s): duplicate edge %s", missionID, label, key)
			}
			edgeSeen[key] = true
		}
	}

	tierCostMult := map[int]float64{0: 1.0, 1: 1.0, 2: 1.6, 3: 2.3}

	for _, m := range AllMissions() {
		unlocked := make(map[model.NodeKind]bool, len(m.UnlockedKinds))
		for _, k := range m.UnlockedKinds {
			unlocked[k] = true
		}

		validateGraph(m.ID, "starter", m.StarterNodes, m.StarterEdges, unlocked)
		validateGraph(m.ID, "reference", m.ReferenceBlueprint.Nodes, m.ReferenceBlueprint.Edges, unlocked)

		// Verify locked starter sources are preserved identically in referenceBlueprint
		refByID := make(map[string]model.BlueprintNodeSpec, len(m.ReferenceBlueprint.Nodes))
		for _, n := range m.ReferenceBlueprint.Nodes {
			refByID[n.ID] = n
		}
		for _, sn := range m.StarterNodes {
			if !sn.Locked {
				continue
			}
			rn, ok := refByID[sn.ID]
			if !ok {
				t.Errorf("%s: locked starter source %q missing in referenceBlueprint", m.ID, sn.ID)
				continue
			}
			if rn.Kind != sn.Kind || rn.GridX != sn.GridX || rn.GridY != sn.GridY || !rn.Locked {
				t.Errorf("%s: locked source %q altered in referenceBlueprint (%+v vs %+v)", m.ID, sn.ID, rn, sn)
			}
		}

		// Verify referenceBlueprint cost passes strictly under BudgetPerHour across all 5 stacks
		for _, stackID := range model.AllStackProfileIDs() {
			stack := stacks[stackID]
			totalCost := 0.0
			for _, n := range m.ReferenceBlueprint.Nodes {
				cat := catalog[n.Kind]
				if cat.IsSource || cat.CostPerHour <= 0 {
					continue
				}
				svc := stack.Services[n.Kind]
				shardMult := 1.0
				if n.Kind == model.NodeShardedDB && n.Config != nil && n.Config.ShardCount > 4 {
					shardMult = 1.0 + math.Min(0.6, float64(n.Config.ShardCount-4)*0.04)
				}
				variantMult := 1.0
				if n.Config != nil {
					if n.Kind == model.NodeLoadBalancer && n.Config.LBMode == "l4-network" {
						variantMult = 0.9
					} else if n.Kind == model.NodeAppServer && n.Config.ComputeMode == "serverless" {
						variantMult = 0.9
					} else if n.Kind == model.NodeShardRouter && n.Config.ShardRouterMode == "smart-client" {
						variantMult = 0.85
					}
				}
				totalCost += cat.CostPerHour * tierCostMult[n.Tier] * svc.CostMultiplier * shardMult * variantMult
			}
			if totalCost > m.BudgetPerHour {
				t.Errorf("%s on stack %s: referenceBlueprint hourly cost $%.2f exceeds budget $%.2f", m.ID, stackID, totalCost, m.BudgetPerHour)
			}
		}
	}
}

func TestPublicRepoHygieneAndZeroEmoji(t *testing.T) {
	payload := FullPayload()
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("failed to marshal FullPayload: %v", err)
	}
	text := string(raw)

	if err := assertNoEmoji(text); err != nil {
		t.Fatalf("FullPayload contains emoji: %v", err)
	}

	forbidden := []string{"sk-ant-", "sk_live_", "pk_live_", "whsec_", "BEGIN PRIVATE KEY", "BEGIN RSA PRIVATE KEY"}
	for _, secret := range forbidden {
		if strings.Contains(text, secret) {
			t.Errorf("FullPayload contains forbidden pattern %q", secret)
		}
	}
}

func assertNoEmoji(s string) error {
	for _, r := range s {
		if (r >= 0x1F300 && r <= 0x1FAFF) ||
			(r >= 0x2600 && r <= 0x27BF) ||
			(r >= 0x1F000 && r <= 0x1F2FF) ||
			r == 0xFE0F {
			return fmt.Errorf("disallowed emoji/variation selector rune U+%04X", r)
		}
	}
	return nil
}

func TestReferenceBlueprintsPassLiveSimEngine(t *testing.T) {
	engine := sim.NewEngine(sim.Registry{
		Catalog:  NodeCatalog(),
		Guides:   ComponentGuides(),
		Stacks:   StackProfiles(),
		Missions: MissionMap(),
	})

	for _, m := range AllMissions() {
		if _, warns, err := engine.ValidateDesign(m, model.SavedMissionDesign{
			MissionID: m.ID,
			Nodes:     m.StarterNodes,
			Edges:     m.StarterEdges,
		}, m.GridCols, m.GridRows); err != nil || len(warns) > 0 {
			t.Errorf("%s starter ValidateDesign: err=%v warns=%v", m.ID, err, warns)
		}
		if _, warns, err := engine.ValidateDesign(m, model.SavedMissionDesign{
			MissionID: m.ID,
			Nodes:     m.ReferenceBlueprint.Nodes,
			Edges:     m.ReferenceBlueprint.Edges,
		}, m.GridCols, m.GridRows); err != nil || len(warns) > 0 {
			t.Errorf("%s reference ValidateDesign: err=%v warns=%v", m.ID, err, warns)
		}

		chaosSurvived := 0
		if m.AutoChaos != nil {
			chaosSurvived = 1
		}
		for _, stackID := range model.AllStackProfileIDs() {
			resp, err := engine.Evaluate(model.EvaluateRequest{
				MissionID:          m.ID,
				StackProfile:       stackID,
				Nodes:              m.ReferenceBlueprint.Nodes,
				Edges:              m.ReferenceBlueprint.Edges,
				ChaosSurvivedCount: chaosSurvived,
			})
			if err != nil {
				t.Errorf("%s (%s): engine.Evaluate error: %v", m.ID, stackID, err)
				continue
			}
			for _, obj := range resp.Objectives {
				if !obj.Passed {
					t.Errorf("%s (%s): referenceBlueprint FAILED objective %q (%s): current=%q target=%q (avail=%.1f%% p99=%.0fms cost=$%.1f/hr dur=%.2f%% cache=%.1f%% cdn=%.1f%% chunk=%.1f%% spofs=%d grade=%s)",
						m.ID, stackID, obj.ID, obj.Label, obj.CurrentText, obj.TargetText,
						resp.State.Telemetry.AvailabilityPct,
						resp.State.Telemetry.P99LatencyMs,
						resp.State.Telemetry.CostPerHour,
						resp.State.Telemetry.DurabilityPct,
						resp.State.Telemetry.CacheHitRatePct,
						resp.State.Telemetry.CdnOffloadPct,
						resp.State.Telemetry.ChunkedFreightPct,
						len(resp.State.Telemetry.SpofNodes),
						resp.State.Telemetry.OverallGrade,
					)
				}
			}
		}
	}
}
