package server_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/curriculum"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/server"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/sim"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/store"
)

type testEnv struct {
	srv      *server.Server
	ts       *httptest.Server
	sessions *sim.SessionManager
	cancel   context.CancelFunc
}

func newTestEnv(t *testing.T, withStatic bool) *testEnv {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("store.New: %v", err)
	}
	engine := sim.NewEngine(sim.Registry{
		Catalog:  curriculum.NodeCatalog(),
		Guides:   curriculum.ComponentGuides(),
		Stacks:   curriculum.StackProfiles(),
		Missions: curriculum.MissionMap(),
	})
	sessions := sim.NewSessionManager(engine)

	staticDir := ""
	if withStatic {
		staticDir = t.TempDir()
		if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<!doctype html><div id=\"root\">Onora SPA</div>"), 0o644); err != nil {
			t.Fatalf("write index.html: %v", err)
		}
		assetsDir := filepath.Join(staticDir, "assets")
		if err := os.MkdirAll(assetsDir, 0o755); err != nil {
			t.Fatalf("mkdir assets: %v", err)
		}
		if err := os.WriteFile(filepath.Join(assetsDir, "bundle.js"), []byte("console.log('onora');"), 0o644); err != nil {
			t.Fatalf("write bundle.js: %v", err)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	srv := server.New(server.Config{
		Engine:            engine,
		Sessions:          sessions,
		Store:             st,
		StaticDir:         staticDir,
		CORSOrigins:       []string{"https://studio.onora.example"},
		SSEWriteDeadline:  5 * time.Second,
		SSEHeartbeatEvery: 150 * time.Millisecond,
		ShutdownContext:   ctx,
	})
	ts := httptest.NewServer(srv.Handler())

	t.Cleanup(func() {
		cancel()
		sessions.CloseAll()
		ts.Close()
	})

	return &testEnv{
		srv:      srv,
		ts:       ts,
		sessions: sessions,
		cancel:   cancel,
	}
}

func doJSON(t *testing.T, client *http.Client, method, url string, body any) *http.Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal request: %v", err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, reader)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, url, err)
	}
	return resp
}

func decodeBody[T any](t *testing.T, resp *http.Response) T {
	t.Helper()
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %T from %q: %v", out, string(raw), err)
	}
	return out
}

func TestHealthCurriculumAndPlaybooks(t *testing.T) {
	env := newTestEnv(t, false)
	client := env.ts.Client()

	// 1. GET /api/health
	resp := doJSON(t, client, http.MethodGet, env.ts.URL+"/api/health", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health status: %d", resp.StatusCode)
	}
	health := decodeBody[model.HealthResponse](t, resp)
	if health.Status != "ok" || health.ActiveSessions != 0 {
		t.Fatalf("unexpected health: %+v", health)
	}

	// 2. GET /api/curriculum
	resp = doJSON(t, client, http.MethodGet, env.ts.URL+"/api/curriculum", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("curriculum status: %d", resp.StatusCode)
	}
	cur := decodeBody[model.CurriculumResponse](t, resp)
	if len(cur.Missions) != 15 {
		t.Fatalf("expected 15 missions, got %d", len(cur.Missions))
	}
	if len(cur.NodeCatalog) != 19 {
		t.Fatalf("expected 19 node catalog entries, got %d", len(cur.NodeCatalog))
	}
	if len(cur.StackProfiles) != 5 {
		t.Fatalf("expected 5 stack profiles, got %d", len(cur.StackProfiles))
	}

	// 3. GET /api/playbooks/{missionId} (JSON + HTML + 404)
	resp = doJSON(t, client, http.MethodGet, env.ts.URL+"/api/playbooks/L1", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("playbook JSON status: %d", resp.StatusCode)
	}
	pb := decodeBody[model.LessonPlaybook](t, resp)
	if pb.MissionID != "L1" || pb.Title == "" {
		t.Fatalf("unexpected playbook: %+v", pb)
	}

	resp = doJSON(t, client, http.MethodGet, env.ts.URL+"/api/playbooks/L1?format=html", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("playbook HTML status: %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("expected text/html content type, got %q", ct)
	}
	htmlBytes, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(htmlBytes), "<html") && !strings.Contains(string(htmlBytes), "<!DOCTYPE") && !strings.Contains(string(htmlBytes), "<!doctype") {
		t.Fatalf("playbook HTML missing document markup")
	}

	resp = doJSON(t, client, http.MethodGet, env.ts.URL+"/api/playbooks/does-not-exist", nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown playbook, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}

func TestEvaluateAll15RealCurriculumMissions(t *testing.T) {
	env := newTestEnv(t, false)
	client := env.ts.Client()

	missions := curriculum.AllMissions()
	if len(missions) != 15 {
		t.Fatalf("expected 15 real curriculum missions, got %d", len(missions))
	}

	for _, m := range missions {
		t.Run(m.ID, func(t *testing.T) {
			nodes := m.ReferenceBlueprint.Nodes
			edges := m.ReferenceBlueprint.Edges
			if len(nodes) == 0 {
				nodes = m.StarterNodes
				edges = m.StarterEdges
			}
			req := model.EvaluateRequest{
				MissionID:          m.ID,
				StackProfile:       model.StackOnoraLightsail,
				Nodes:              nodes,
				Edges:              edges,
				ChaosSurvivedCount: 2,
			}
			resp := doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/evaluate", req)
			if resp.StatusCode != http.StatusOK {
				raw, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				t.Fatalf("mission %s evaluate failed (%d): %s", m.ID, resp.StatusCode, string(raw))
			}
			ev := decodeBody[model.EvaluateResponse](t, resp)
			if ev.State.MissionID != m.ID {
				t.Fatalf("mission mismatch: want %s got %s", m.ID, ev.State.MissionID)
			}
			if len(ev.Debrief.StackComparisons) != 5 {
				t.Fatalf("mission %s expected 5 stack comparisons, got %d", m.ID, len(ev.Debrief.StackComparisons))
			}
			if len(ev.Objectives) == 0 {
				t.Fatalf("mission %s returned 0 objectives", m.ID)
			}
			for _, obj := range ev.Objectives {
				if !obj.Passed {
					t.Errorf("mission %s objective %q failed on reference blueprint: current=%q target=%q",
						m.ID, obj.Label, obj.CurrentText, obj.TargetText)
				}
			}
			if ev.Debrief.MarkdownSummary == "" {
				t.Fatalf("mission %s returned empty markdown summary", m.ID)
			}
		})
	}
}

func TestSimulationSessionLifecycleAndSSE(t *testing.T) {
	env := newTestEnv(t, false)
	client := env.ts.Client()

	m1, ok := curriculum.GetMission("L1")
	if !ok {
		t.Fatalf("mission L1 missing")
	}
	running := true

	// 5. POST /api/sim/sessions
	resp := doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions", model.CreateSessionRequest{
		MissionID:    "L1",
		StackProfile: model.StackOnoraLightsail,
		Nodes:        m1.ReferenceBlueprint.Nodes,
		Edges:        m1.ReferenceBlueprint.Edges,
		Running:      &running,
		Speed:        2,
	})
	if resp.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("create session status %d: %s", resp.StatusCode, string(raw))
	}
	created := decodeBody[model.SessionSnapshotResponse](t, resp)
	sid := created.SessionID
	if sid == "" {
		t.Fatalf("empty sessionId")
	}

	// Verify activeSessions == 1
	health := decodeBody[model.HealthResponse](t, doJSON(t, client, http.MethodGet, env.ts.URL+"/api/health", nil))
	if health.ActiveSessions != 1 {
		t.Fatalf("expected 1 active session, got %d", health.ActiveSessions)
	}

	// 6. GET /api/sim/sessions/{id}/stream (real HTTP SSE)
	sseCtx, sseCancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer sseCancel()
	sseReq, err := http.NewRequestWithContext(sseCtx, http.MethodGet, env.ts.URL+"/api/sim/sessions/"+sid+"/stream", nil)
	if err != nil {
		t.Fatalf("sse request: %v", err)
	}
	sseResp, err := client.Do(sseReq)
	if err != nil {
		t.Fatalf("sse connect: %v", err)
	}
	if sseResp.StatusCode != http.StatusOK {
		t.Fatalf("sse status: %d", sseResp.StatusCode)
	}
	if ct := sseResp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("unexpected SSE Content-Type: %q", ct)
	}
	if xb := sseResp.Header.Get("X-Accel-Buffering"); xb != "no" {
		t.Fatalf("expected X-Accel-Buffering: no, got %q", xb)
	}

	scanner := bufio.NewScanner(sseResp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	sawInit := false
	sawFrame := false
	sawHeartbeat := false
	var currentEvent string

	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "event:") {
			currentEvent = strings.TrimSpace(strings.TrimPrefix(line, "event:"))
		} else if strings.HasPrefix(line, "data:") {
			payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
			switch currentEvent {
			case "init":
				var frame model.SimFrame
				if err := json.Unmarshal([]byte(payload), &frame); err != nil {
					t.Fatalf("invalid init SimFrame: %v", err)
				}
				if frame.SessionID != sid {
					t.Fatalf("init frame session mismatch: want %s got %s", sid, frame.SessionID)
				}
				sawInit = true
			case "frame":
				var frame model.SimFrame
				if err := json.Unmarshal([]byte(payload), &frame); err != nil {
					t.Fatalf("invalid frame SimFrame: %v", err)
				}
				sawFrame = true
			case "heartbeat":
				sawHeartbeat = true
			}
		}
		if sawInit && sawFrame && sawHeartbeat {
			break
		}
	}
	sseCancel()
	sseResp.Body.Close()

	if !sawInit || !sawFrame || !sawHeartbeat {
		t.Fatalf("expected init=%v frame=%v heartbeat=%v over SSE", sawInit, sawFrame, sawHeartbeat)
	}

	// 7. PUT /api/sim/sessions/{id}/topology
	resp = doJSON(t, client, http.MethodPut, env.ts.URL+"/api/sim/sessions/"+sid+"/topology", model.UpdateTopologyRequest{
		GridCols: 60,
		GridRows: 24,
		Nodes:    m1.ReferenceBlueprint.Nodes,
		Edges:    m1.ReferenceBlueprint.Edges,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update topology status: %d", resp.StatusCode)
	}
	topoSnap := decodeBody[model.SessionSnapshotResponse](t, resp)
	if topoSnap.State.GridCols != 60 {
		t.Fatalf("expected updated gridCols=60, got %d", topoSnap.State.GridCols)
	}

	// 8. POST /api/sim/sessions/{id}/control
	resp = doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions/"+sid+"/control", model.SessionControlRequest{
		Action: model.ControlPause,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("control pause status: %d", resp.StatusCode)
	}
	ctrlSnap := decodeBody[model.SessionSnapshotResponse](t, resp)
	if ctrlSnap.State.Running {
		t.Fatalf("expected running=false after pause")
	}

	resp = doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions/"+sid+"/control", model.SessionControlRequest{
		Action:       model.ControlSetStack,
		StackProfile: model.StackAWS,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("control set_stack status: %d", resp.StatusCode)
	}
	ctrlSnap = decodeBody[model.SessionSnapshotResponse](t, resp)
	if ctrlSnap.State.StackProfile != model.StackAWS {
		t.Fatalf("expected aws stack profile, got %s", ctrlSnap.State.StackProfile)
	}

	// 9. POST /api/sim/sessions/{id}/chaos (valid + invalid)
	badChaos := doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions/"+sid+"/chaos", model.ChaosRequest{Type: "invalid"})
	if badChaos.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid chaos type, got %d", badChaos.StatusCode)
	}
	badChaos.Body.Close()

	resp = doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions/"+sid+"/chaos", model.ChaosRequest{
		Type: model.ChaosNodeCrash,
	})
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("chaos status %d: %s", resp.StatusCode, string(raw))
	}
	chaosResp := decodeBody[model.ChaosResponse](t, resp)
	if chaosResp.Event.Type != model.ChaosNodeCrash {
		t.Fatalf("unexpected chaos event: %+v", chaosResp.Event)
	}

	// 10. POST /api/sim/sessions/{id}/repair
	targetID := chaosResp.Event.TargetNodeID
	if targetID == "" {
		for _, n := range chaosResp.State.Nodes {
			if n.Status == model.StatusDown || n.Status == model.StatusRepairing {
				targetID = n.ID
				break
			}
		}
	}
	if targetID != "" {
		resp = doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions/"+sid+"/repair", model.RepairRequest{
			NodeID: targetID,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("repair status: %d", resp.StatusCode)
		}
		repResp := decodeBody[model.RepairResponse](t, resp)
		if !repResp.Repaired {
			t.Fatalf("expected repaired=true on crashed node %s", targetID)
		}
	}

	// Repairing an unknown nodeId must return 404 with error.code == "node_not_found".
	missingNodeResp := doJSON(t, client, http.MethodPost, env.ts.URL+"/api/sim/sessions/"+sid+"/repair", model.RepairRequest{
		NodeID: "no-such-node",
	})
	if missingNodeResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown nodeId repair, got %d", missingNodeResp.StatusCode)
	}
	missingNodeErr := decodeBody[model.ErrorResponse](t, missingNodeResp)
	if missingNodeErr.Error.Code != "node_not_found" {
		t.Fatalf("expected error.code=node_not_found, got %+v", missingNodeErr)
	}

	// 11. DELETE /api/sim/sessions/{id}
	resp = doJSON(t, client, http.MethodDelete, env.ts.URL+"/api/sim/sessions/"+sid, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("delete session status: %d", resp.StatusCode)
	}
	del := decodeBody[model.DeleteResponse](t, resp)
	if !del.Deleted {
		t.Fatalf("expected deleted=true")
	}

	health = decodeBody[model.HealthResponse](t, doJSON(t, client, http.MethodGet, env.ts.URL+"/api/health", nil))
	if health.ActiveSessions != 0 {
		t.Fatalf("expected 0 active sessions after delete, got %d", health.ActiveSessions)
	}
}

func TestIacScalePersistenceAndSnapshotsEndpoints(t *testing.T) {
	env := newTestEnv(t, false)
	client := env.ts.Client()

	m3, _ := curriculum.GetMission("L3")

	// 12. POST /api/iac/generate (all 5 stacks)
	for _, stID := range model.AllIacStackIDs() {
		resp := doJSON(t, client, http.MethodPost, env.ts.URL+"/api/iac/generate", model.IacGenerateRequest{
			Stack:        stID,
			StackProfile: model.StackOnoraLightsail,
			MissionID:    "L3",
			Nodes:        m3.ReferenceBlueprint.Nodes,
			Edges:        m3.ReferenceBlueprint.Edges,
		})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("iac %s status: %d", stID, resp.StatusCode)
		}
		out := decodeBody[model.IacGenerateResponse](t, resp)
		if out.Result.Stack.ID != stID || len(out.AllStacks) != 5 || out.Result.Code == "" {
			t.Fatalf("unexpected iac response for %s", stID)
		}
	}

	// 13. POST /api/scale/estimate
	resp := doJSON(t, client, http.MethodPost, env.ts.URL+"/api/scale/estimate", model.ScaleEstimateRequest{
		Input: model.ScaleEstimateInput{
			DailyUsers:            1_000_000,
			RequestsPerUserPerDay: 20,
			PeakMultiplier:        5,
			ReadPercent:           90,
			Profile:               model.ScaleMixedClinic,
		},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("scale estimate status: %d", resp.StatusCode)
	}
	scaleResp := decodeBody[model.ScaleEstimateResponse](t, resp)
	if !scaleResp.IsValid || scaleResp.Result == nil || scaleResp.Result.PeakQps != 1158 {
		t.Fatalf("unexpected scale estimate: %+v", scaleResp)
	}

	// 14, 15, 16. GET /api/designs, PUT /api/designs/{missionId}, DELETE /api/designs/{missionId}
	resp = doJSON(t, client, http.MethodPut, env.ts.URL+"/api/designs/L3", model.SavedMissionDesign{
		MissionID:    "L3",
		StackProfile: model.StackOnoraLightsail,
		GridCols:     50,
		GridRows:     20,
		Nodes:        m3.ReferenceBlueprint.Nodes,
		Edges:        m3.ReferenceBlueprint.Edges,
	})
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("save design status %d: %s", resp.StatusCode, string(raw))
	}
	saveResp := decodeBody[model.SaveDesignResponse](t, resp)
	if !saveResp.Saved || saveResp.Design.MissionID != "L3" {
		t.Fatalf("unexpected save design resp: %+v", saveResp)
	}

	designs := decodeBody[model.SavedDesignsStore](t, doJSON(t, client, http.MethodGet, env.ts.URL+"/api/designs", nil))
	if _, ok := designs.Designs["L3"]; !ok {
		t.Fatalf("saved L3 design missing from GET /api/designs")
	}

	delDesign := decodeBody[model.DeleteResponse](t, doJSON(t, client, http.MethodDelete, env.ts.URL+"/api/designs/L3", nil))
	if !delDesign.Deleted {
		t.Fatalf("expected L3 design deleted=true")
	}

	// 17, 18. GET /api/progress, PUT /api/progress
	prog := decodeBody[model.UserProgress](t, doJSON(t, client, http.MethodGet, env.ts.URL+"/api/progress", nil))
	if prog.CurrentMissionID != "L1" {
		t.Fatalf("expected default mission L1, got %s", prog.CurrentMissionID)
	}
	prog.CompletedMissionIDs = []string{"L1", "L2"}
	prog.CurrentMissionID = "L3"
	prog.Theme = model.ThemeDark
	updatedProg := decodeBody[model.UserProgress](t, doJSON(t, client, http.MethodPut, env.ts.URL+"/api/progress", prog))
	if updatedProg.Theme != model.ThemeDark || len(updatedProg.CompletedMissionIDs) != 2 {
		t.Fatalf("unexpected saved progress: %+v", updatedProg)
	}

	// 19, 20. POST /api/snapshots, GET /api/snapshots/{id}
	resp = doJSON(t, client, http.MethodPost, env.ts.URL+"/api/snapshots", model.CreateSnapshotRequest{
		Title:        "L3 Cache-Aside Share",
		MissionID:    "L3",
		StackProfile: model.StackOnoraLightsail,
		Nodes:        m3.ReferenceBlueprint.Nodes,
		Edges:        m3.ReferenceBlueprint.Edges,
	})
	if resp.StatusCode != http.StatusCreated {
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		t.Fatalf("create snapshot status %d: %s", resp.StatusCode, string(raw))
	}
	createdSnap := decodeBody[model.CreateSnapshotResponse](t, resp)
	if createdSnap.ID == "" || createdSnap.SharePath != "/?snapshot="+createdSnap.ID {
		t.Fatalf("unexpected create snapshot resp: %+v", createdSnap)
	}

	fetchedSnap := decodeBody[model.DesignSnapshot](t, doJSON(t, client, http.MethodGet, env.ts.URL+"/api/snapshots/"+createdSnap.ID, nil))
	if fetchedSnap.ID != createdSnap.ID || fetchedSnap.Title != "L3 Cache-Aside Share" {
		t.Fatalf("unexpected fetched snapshot: %+v", fetchedSnap)
	}

	missingSnap := doJSON(t, client, http.MethodGet, env.ts.URL+"/api/snapshots/missing999", nil)
	if missingSnap.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for missing snapshot, got %d", missingSnap.StatusCode)
	}
	missingSnap.Body.Close()
}

func TestCORSBodyLimitsErrorsAndStaticSPAFallback(t *testing.T) {
	env := newTestEnv(t, true)
	client := env.ts.Client()

	// CORS preflight on allowed dev origin and custom configured origin.
	for _, origin := range []string{"http://localhost:5174", "https://studio.onora.example"} {
		req, _ := http.NewRequest(http.MethodOptions, env.ts.URL+"/api/sim/sessions", nil)
		req.Header.Set("Origin", origin)
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("OPTIONS failed: %v", err)
		}
		if resp.StatusCode != http.StatusNoContent {
			t.Fatalf("OPTIONS status for %s: want 204 got %d", origin, resp.StatusCode)
		}
		if got := resp.Header.Get("Access-Control-Allow-Origin"); got != origin {
			t.Fatalf("CORS allow-origin mismatch: want %q got %q", origin, got)
		}
		if nosniff := resp.Header.Get("X-Content-Type-Options"); nosniff != "nosniff" {
			t.Fatalf("missing nosniff header")
		}
		resp.Body.Close()
	}

	// Oversized JSON payload (> 1 MiB) -> 413 Payload Too Large.
	big := bytes.Repeat([]byte("a"), (1<<20)+128)
	bigPayload := append([]byte(`{"missionId":"`), big...)
	bigPayload = append(bigPayload, []byte(`"}`)...)
	req, _ := http.NewRequest(http.MethodPost, env.ts.URL+"/api/sim/evaluate", bytes.NewReader(bigPayload))
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("oversized request: %v", err)
	}
	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", resp.StatusCode)
	}
	errBody := decodeBody[model.ErrorResponse](t, resp)
	if errBody.Error.Code != "payload_too_large" {
		t.Fatalf("expected payload_too_large error code, got %+v", errBody)
	}

	// Malformed JSON -> 400 invalid_json.
	req, _ = http.NewRequest(http.MethodPost, env.ts.URL+"/api/scale/estimate", strings.NewReader(`{not-json`))
	resp, err = client.Do(req)
	if err != nil {
		t.Fatalf("malformed json request: %v", err)
	}
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
	errBody = decodeBody[model.ErrorResponse](t, resp)
	if errBody.Error.Code != "invalid_json" {
		t.Fatalf("expected invalid_json, got %+v", errBody)
	}

	// Static SPA serving: root, asset file, SPA route fallback, AND /api/* still returns JSON 404.
	rootResp, err := client.Get(env.ts.URL + "/")
	if err != nil {
		t.Fatalf("GET /: %v", err)
	}
	rootBody, _ := io.ReadAll(rootResp.Body)
	rootResp.Body.Close()
	if rootResp.StatusCode != http.StatusOK || !strings.Contains(string(rootBody), "Onora SPA") {
		t.Fatalf("unexpected root SPA response: %d %q", rootResp.StatusCode, string(rootBody))
	}

	assetResp, err := client.Get(env.ts.URL + "/assets/bundle.js")
	if err != nil {
		t.Fatalf("GET /assets/bundle.js: %v", err)
	}
	assetBody, _ := io.ReadAll(assetResp.Body)
	assetResp.Body.Close()
	if assetResp.StatusCode != http.StatusOK || !strings.Contains(string(assetBody), "console.log") {
		t.Fatalf("unexpected static asset response: %d %q", assetResp.StatusCode, string(assetBody))
	}
	if cc := assetResp.Header.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("expected immutable Cache-Control on /assets/*, got %q", cc)
	}

	spaResp, err := client.Get(env.ts.URL + "/missions/boss-ask-onora")
	if err != nil {
		t.Fatalf("GET SPA route: %v", err)
	}
	spaBody, _ := io.ReadAll(spaResp.Body)
	spaResp.Body.Close()
	if spaResp.StatusCode != http.StatusOK || !strings.Contains(string(spaBody), "Onora SPA") {
		t.Fatalf("expected SPA fallback to index.html, got %d %q", spaResp.StatusCode, string(spaBody))
	}

	api404Resp, err := client.Get(env.ts.URL + "/api/unknown-endpoint")
	if err != nil {
		t.Fatalf("GET /api/unknown-endpoint: %v", err)
	}
	if api404Resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown /api route even with SPA enabled, got %d", api404Resp.StatusCode)
	}
	api404Err := decodeBody[model.ErrorResponse](t, api404Resp)
	if api404Err.Error.Code != "not_found" {
		t.Fatalf("expected JSON not_found error, got %+v", api404Err)
	}
}
