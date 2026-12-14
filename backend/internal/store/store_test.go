package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func TestDesignsCRUDAndAtomicity(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New store: %v", err)
	}

	initial, err := st.ListDesigns()
	if err != nil {
		t.Fatalf("ListDesigns: %v", err)
	}
	if initial.Version != 1 || len(initial.Designs) != 0 {
		t.Fatalf("expected empty v1 designs store, got %+v", initial)
	}

	saved, err := st.SaveDesign(model.SavedMissionDesign{
		MissionID:    "L1",
		StackProfile: model.StackOnoraLightsail,
		GridCols:     50,
		GridRows:     20,
		Nodes: []model.BlueprintNodeSpec{
			{ID: "inet", Kind: model.NodeInternet, GridX: 3, GridY: 9, Locked: true},
			{ID: "app1", Kind: model.NodeAppServer, GridX: 12, GridY: 9, Tier: 1, Config: &model.NodeConfig{DBPoolSize: 25}},
		},
		Edges: []model.BlueprintEdgeSpec{{From: "inet", To: "app1"}},
	})
	if err != nil {
		t.Fatalf("SaveDesign: %v", err)
	}
	if saved.UpdatedAt == "" {
		t.Fatalf("expected UpdatedAt timestamp")
	}

	got, ok, err := st.GetDesign("L1")
	if err != nil || !ok {
		t.Fatalf("GetDesign L1: ok=%v err=%v", ok, err)
	}
	if len(got.Nodes) != 2 || got.Nodes[1].Config == nil || got.Nodes[1].Config.DBPoolSize != 25 {
		t.Fatalf("unexpected loaded design: %+v", got)
	}

	// Ensure no leftover temp files exist in data dir.
	entries, err := os.ReadDir(st.DataDir())
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	for _, e := range entries {
		if filepath.Ext(e.Name()) == "" && e.Name() != snapshotsSubdir {
			t.Fatalf("unexpected temp artifact left behind: %s", e.Name())
		}
	}

	deleted, err := st.DeleteDesign("L1")
	if err != nil || !deleted {
		t.Fatalf("DeleteDesign L1: deleted=%v err=%v", deleted, err)
	}
	deletedAgain, err := st.DeleteDesign("L1")
	if err != nil || deletedAgain {
		t.Fatalf("second DeleteDesign should return false, got %v err=%v", deletedAgain, err)
	}
}

func TestProgressDefaultsAndPersistence(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New store: %v", err)
	}

	def, err := st.GetProgress()
	if err != nil {
		t.Fatalf("GetProgress default: %v", err)
	}
	if def.CurrentMissionID != "L1" || def.StackProfile != model.StackOnoraLightsail || def.Theme != model.ThemeLight || def.GridCols != 50 {
		t.Fatalf("unexpected default progress: %+v", def)
	}

	updated, err := st.SaveProgress(model.UserProgress{
		CompletedMissionIDs: []string{"L1", "L2", "L1", " "},
		CurrentMissionID:    "L3",
		StackProfile:        model.StackAWS,
		Theme:               model.ThemeDark,
		SoundEnabled:        false,
		GridCols:            75,
		GridRows:            30,
	})
	if err != nil {
		t.Fatalf("SaveProgress: %v", err)
	}
	if len(updated.CompletedMissionIDs) != 2 {
		t.Fatalf("expected deduped completed list, got %+v", updated.CompletedMissionIDs)
	}

	reloaded, err := st.GetProgress()
	if err != nil {
		t.Fatalf("GetProgress reload: %v", err)
	}
	if reloaded.Theme != model.ThemeDark || reloaded.StackProfile != model.StackAWS || reloaded.GridCols != 75 {
		t.Fatalf("reloaded progress mismatch: %+v", reloaded)
	}
}

func TestSnapshotsImmutableAndPathSafe(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New store: %v", err)
	}

	snap, err := st.CreateSnapshot(model.CreateSnapshotRequest{
		Title:        "Care Portal Cache-Aside Reference",
		MissionID:    "L3",
		StackProfile: model.StackOnoraLightsail,
		Nodes: []model.BlueprintNodeSpec{
			{ID: "inet", Kind: model.NodeInternet, GridX: 2, GridY: 9, Locked: true},
			{ID: "c1", Kind: model.NodeCache, GridX: 20, GridY: 9, Tier: 2},
		},
		Edges:          []model.BlueprintEdgeSpec{{From: "inet", To: "c1"}},
		SandboxTraffic: &model.TrafficMix{Read: 320, Write: 40},
	})
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}
	if len(snap.ID) != 10 {
		t.Fatalf("expected 10-char hex snapshot id, got %q", snap.ID)
	}

	loaded, err := st.GetSnapshot(snap.ID)
	if err != nil {
		t.Fatalf("GetSnapshot: %v", err)
	}
	if loaded.Title != snap.Title || loaded.MissionID != "L3" || loaded.SandboxTraffic == nil || loaded.SandboxTraffic.Read != 320 {
		t.Fatalf("loaded snapshot mismatch: %+v", loaded)
	}

	// Path traversal & missing IDs must fail with ErrNotFound.
	for _, bad := range []string{"../designs", "../../etc/passwd", "nonexistent123", ""} {
		if _, err := st.GetSnapshot(bad); !errors.Is(err, ErrNotFound) {
			t.Fatalf("GetSnapshot(%q): expected ErrNotFound, got %v", bad, err)
		}
	}
}

func TestConcurrentWritesRaceSafe(t *testing.T) {
	st, err := New(t.TempDir())
	if err != nil {
		t.Fatalf("New store: %v", err)
	}

	var wg sync.WaitGroup
	for i := range 12 {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			missionID := fmt.Sprintf("L%d", (idx%5)+1)
			if _, err := st.SaveDesign(model.SavedMissionDesign{
				MissionID: missionID,
				Nodes:     []model.BlueprintNodeSpec{{ID: "inet", Kind: model.NodeInternet}},
				Edges:     []model.BlueprintEdgeSpec{},
			}); err != nil {
				t.Errorf("concurrent SaveDesign(%s): %v", missionID, err)
			}
			if _, err := st.ListDesigns(); err != nil {
				t.Errorf("concurrent ListDesigns: %v", err)
			}
			if _, err := st.CreateSnapshot(model.CreateSnapshotRequest{
				MissionID: missionID,
				Nodes:     []model.BlueprintNodeSpec{{ID: "inet", Kind: model.NodeInternet}},
			}); err != nil {
				t.Errorf("concurrent CreateSnapshot: %v", err)
			}
		}(i)
	}
	wg.Wait()
}
