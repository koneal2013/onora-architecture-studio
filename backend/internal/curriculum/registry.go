package curriculum

import "github.com/koneal2013/onora-architecture-studio/backend/internal/model"

// AllMissions returns all 15 Onora Case-Study missions ordered 1..15
// (Act I L1..L5, Act II L6..L9, Act III B1..B5, and Optional Scale Lab sandbox).
func AllMissions() []model.MissionDefinition {
	foundations := foundationMissions()
	scale := scaleMissions()
	bosses := bossAndSandboxMissions()

	all := make([]model.MissionDefinition, 0, len(foundations)+len(scale)+len(bosses))
	all = append(all, foundations...)
	all = append(all, scale...)
	all = append(all, bosses...)
	return all
}

// MissionMap returns all 15 missions indexed by MissionDefinition.ID.
func MissionMap() map[string]model.MissionDefinition {
	all := AllMissions()
	out := make(map[string]model.MissionDefinition, len(all))
	for _, m := range all {
		out[m.ID] = m
	}
	return out
}

// GetMission returns a single mission definition by ID.
func GetMission(id string) (model.MissionDefinition, bool) {
	m, ok := MissionMap()[id]
	return m, ok
}

// FullPayload builds the static GET /api/curriculum response bundle.
func FullPayload() model.CurriculumResponse {
	return model.CurriculumResponse{
		Missions:        AllMissions(),
		ScoredIDs:       model.ScoredMissionIDs(),
		NodeCatalog:     NodeCatalog(),
		ComponentGuides: ComponentGuides(),
		StackProfiles:   StackProfiles(),
		PacketSpecs:     PacketSpecs(),
		LessonGuides:    LessonGuides(),
		Glossary:        Glossary(),
		Predictions:     Predictions(),
		Drills:          Drills(),
		ScalePresets:    ScalePresets(),
	}
}
