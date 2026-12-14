package server

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/curriculum"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/iac"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/scale"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/sim"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/store"
)

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	active := 0
	if s.sessions != nil {
		active = s.sessions.ActiveCount()
	}
	writeJSON(w, http.StatusOK, model.HealthResponse{
		Status:         "ok",
		Version:        Version,
		ActiveSessions: active,
		UptimeSec:      time.Since(s.startedAt).Seconds(),
	})
}

func (s *Server) handleCurriculum(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, s.curriculumPayload)
}

func (s *Server) handlePlaybook(w http.ResponseWriter, r *http.Request) {
	missionID := strings.TrimSpace(r.PathValue("missionId"))
	pb, ok := curriculum.GetPlaybook(missionID)
	if !ok {
		writeError(w, http.StatusNotFound, "playbook_not_found", "Study playbook not found for mission.")
		return
	}
	if strings.EqualFold(r.URL.Query().Get("format"), "html") {
		html := curriculum.RenderPlaybookHTML(pb)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(html))
		return
	}
	writeJSON(w, http.StatusOK, pb)
}

func (s *Server) handleSimEvaluate(w http.ResponseWriter, r *http.Request) {
	var req model.EvaluateRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.MissionID) == "" {
		writeError(w, http.StatusBadRequest, "missing_mission_id", "missionId is required.")
		return
	}
	resp, err := s.engine.Evaluate(req)
	if err != nil {
		if isNotFoundErr(err) {
			writeError(w, http.StatusNotFound, "mission_not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "evaluate_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSessionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.MissionID) == "" {
		req.MissionID = "L1"
	}
	resp, err := s.sessions.Create(req)
	if err != nil {
		if isNotFoundErr(err) {
			writeError(w, http.StatusNotFound, "mission_not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "session_create_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleUpdateTopology(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if _, ok := s.sessions.Get(id); !ok {
		writeError(w, http.StatusNotFound, "session_not_found", "Simulation session not found.")
		return
	}
	var req model.UpdateTopologyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	resp, err := s.sessions.UpdateTopology(id, req)
	if err != nil {
		if isNotFoundErr(err) {
			writeError(w, http.StatusNotFound, "session_not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "topology_update_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSessionControl(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if _, ok := s.sessions.Get(id); !ok {
		writeError(w, http.StatusNotFound, "session_not_found", "Simulation session not found.")
		return
	}
	var req model.SessionControlRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(string(req.Action)) == "" {
		writeError(w, http.StatusBadRequest, "missing_action", "Control action is required.")
		return
	}
	resp, err := s.sessions.Control(id, req)
	if err != nil {
		if isNotFoundErr(err) {
			writeError(w, http.StatusNotFound, "not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "control_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSessionChaos(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if _, ok := s.sessions.Get(id); !ok {
		writeError(w, http.StatusNotFound, "session_not_found", "Simulation session not found.")
		return
	}
	var req model.ChaosRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if !model.IsValidChaosEventType(req.Type) {
		writeError(w, http.StatusBadRequest, "invalid_chaos_type", "Unsupported chaos event type.")
		return
	}
	resp, err := s.sessions.TriggerChaos(id, req.Type)
	if err != nil {
		if isNotFoundErr(err) {
			writeError(w, http.StatusNotFound, "session_not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "chaos_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleSessionRepair(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if _, ok := s.sessions.Get(id); !ok {
		writeError(w, http.StatusNotFound, "session_not_found", "Simulation session not found.")
		return
	}
	var req model.RepairRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if strings.TrimSpace(req.NodeID) == "" {
		writeError(w, http.StatusBadRequest, "missing_node_id", "nodeId is required.")
		return
	}
	resp, err := s.sessions.RepairNode(id, req.NodeID)
	if err != nil {
		if errors.Is(err, sim.ErrNodeNotFound) {
			writeError(w, http.StatusNotFound, "node_not_found", err.Error())
			return
		}
		if isNotFoundErr(err) {
			writeError(w, http.StatusNotFound, "session_not_found", err.Error())
			return
		}
		writeError(w, http.StatusBadRequest, "repair_failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteSession(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	deleted := s.sessions.Delete(id)
	writeJSON(w, http.StatusOK, model.DeleteResponse{Deleted: deleted})
}

func (s *Server) handleIacGenerate(w http.ResponseWriter, r *http.Request) {
	var req model.IacGenerateRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Stack != "" && !model.IsValidIacStack(req.Stack) {
		writeError(w, http.StatusBadRequest, "invalid_iac_stack", "Unsupported IaC stack identifier.")
		return
	}
	if req.StackProfile != "" && !model.IsValidStackProfile(req.StackProfile) {
		writeError(w, http.StatusBadRequest, "invalid_stack_profile", "Unsupported stack profile identifier.")
		return
	}
	missionCtx := iac.MissionContext{ID: req.MissionID}
	if m, ok := curriculum.GetMission(req.MissionID); ok {
		missionCtx = iac.MissionContext{
			ID:    m.ID,
			Code:  m.Code,
			Title: m.Title,
		}
	}
	resp := iac.Generate(req, missionCtx, s.stackProfiles)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleScaleEstimate(w http.ResponseWriter, r *http.Request) {
	var req model.ScaleEstimateRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	resp := scale.EvaluateRequest(req)
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleListDesigns(w http.ResponseWriter, _ *http.Request) {
	designs, err := s.store.ListDesigns()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "store_read_failed", "Unable to load saved designs.")
		return
	}
	writeJSON(w, http.StatusOK, designs)
}

func (s *Server) handleSaveDesign(w http.ResponseWriter, r *http.Request) {
	missionID := strings.TrimSpace(r.PathValue("missionId"))
	mission, ok := curriculum.GetMission(missionID)
	if !ok {
		writeError(w, http.StatusNotFound, "mission_not_found", "Unknown mission identifier.")
		return
	}

	var design model.SavedMissionDesign
	if !decodeJSON(w, r, &design) {
		return
	}
	design.MissionID = missionID

	gridCols := design.GridCols
	if gridCols == 0 {
		gridCols = mission.GridCols
	}
	gridRows := design.GridRows
	if gridRows == 0 {
		gridRows = mission.GridRows
	}

	validated, warnings, err := s.engine.ValidateDesign(mission, design, gridCols, gridRows)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_design", err.Error())
		return
	}
	validated.MissionID = missionID
	if validated.GridCols == 0 {
		validated.GridCols = gridCols
	}
	if validated.GridRows == 0 {
		validated.GridRows = gridRows
	}

	saved, err := s.store.SaveDesign(validated)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "store_write_failed", "Unable to persist mission design.")
		return
	}
	writeJSON(w, http.StatusOK, model.SaveDesignResponse{
		Saved:    true,
		Design:   saved,
		Warnings: warnings,
	})
}

func (s *Server) handleDeleteDesign(w http.ResponseWriter, r *http.Request) {
	missionID := strings.TrimSpace(r.PathValue("missionId"))
	deleted, err := s.store.DeleteDesign(missionID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "store_write_failed", "Unable to delete saved design.")
		return
	}
	writeJSON(w, http.StatusOK, model.DeleteResponse{Deleted: deleted})
}

func (s *Server) handleGetProgress(w http.ResponseWriter, _ *http.Request) {
	progress, err := s.store.GetProgress()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "store_read_failed", "Unable to load learner progress.")
		return
	}
	writeJSON(w, http.StatusOK, progress)
}

func (s *Server) handleSaveProgress(w http.ResponseWriter, r *http.Request) {
	var progress model.UserProgress
	if !decodeJSON(w, r, &progress) {
		return
	}
	saved, err := s.store.SaveProgress(progress)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "store_write_failed", "Unable to save learner progress.")
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) handleCreateSnapshot(w http.ResponseWriter, r *http.Request) {
	var req model.CreateSnapshotRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	missionID := strings.TrimSpace(req.MissionID)
	mission, ok := curriculum.GetMission(missionID)
	if !ok {
		writeError(w, http.StatusBadRequest, "invalid_mission_id", "Snapshot missionId must match a known mission.")
		return
	}

	gridCols := req.GridCols
	if gridCols == 0 {
		gridCols = mission.GridCols
	}
	gridRows := req.GridRows
	if gridRows == 0 {
		gridRows = mission.GridRows
	}

	validated, _, err := s.engine.ValidateDesign(mission, model.SavedMissionDesign{
		MissionID:      missionID,
		StackProfile:   req.StackProfile,
		GridCols:       gridCols,
		GridRows:       gridRows,
		Nodes:          req.Nodes,
		Edges:          req.Edges,
		SandboxTraffic: req.SandboxTraffic,
	}, gridCols, gridRows)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_snapshot_design", err.Error())
		return
	}

	req.MissionID = missionID
	req.GridCols = gridCols
	req.GridRows = gridRows
	req.Nodes = validated.Nodes
	req.Edges = validated.Edges
	req.SandboxTraffic = validated.SandboxTraffic

	snap, err := s.store.CreateSnapshot(req)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "snapshot_create_failed", "Unable to store architecture snapshot.")
		return
	}

	writeJSON(w, http.StatusCreated, model.CreateSnapshotResponse{
		ID:        snap.ID,
		SharePath: "/?snapshot=" + snap.ID,
		CreatedAt: snap.CreatedAt,
		Snapshot:  snap,
	})
}

func (s *Server) handleGetSnapshot(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	snap, err := s.store.GetSnapshot(id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "snapshot_not_found", "Architecture snapshot not found.")
			return
		}
		writeError(w, http.StatusInternalServerError, "snapshot_read_failed", "Unable to read architecture snapshot.")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600, immutable")
	writeJSON(w, http.StatusOK, snap)
}

func (s *Server) handleAPINotFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, http.StatusNotFound, "not_found", "API endpoint not found.")
}
