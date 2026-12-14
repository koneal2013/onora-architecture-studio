// Package server implements the HTTP + SSE API server for Onora Architecture Studio,
// exposing all 20 REST/SSE endpoints, CORS and security headers, bounded JSON decoding,
// per-write SSE deadlines via http.ResponseController, and optional static SPA serving.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/curriculum"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/sim"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/store"
)

const (
	Version                  = "1.0.0"
	maxJSONBodyBytes   int64 = 1 << 20 // 1 MiB
	defaultSSEDeadline       = 10 * time.Second
	defaultSSEBeat           = 15 * time.Second
)

// Config configures a Studio HTTP + SSE Server.
type Config struct {
	Engine            *sim.Engine
	Sessions          *sim.SessionManager
	Store             *store.Store
	StaticDir         string
	CORSOrigins       []string
	SSEWriteDeadline  time.Duration
	SSEHeartbeatEvery time.Duration
	ShutdownContext   context.Context
}

// Server holds dependencies and the configured http.Handler tree.
type Server struct {
	engine            *sim.Engine
	sessions          *sim.SessionManager
	store             *store.Store
	staticDir         string
	corsOrigins       map[string]struct{}
	allowAllCORS      bool
	sseWriteDeadline  time.Duration
	sseHeartbeatEvery time.Duration
	shutdownCtx       context.Context
	startedAt         time.Time

	curriculumPayload model.CurriculumResponse
	stackProfiles     map[model.StackProfileId]model.StackProfile
	handler           http.Handler
}

// New constructs a Server wired to the provided engine, sessions, and store.
func New(cfg Config) *Server {
	deadline := cfg.SSEWriteDeadline
	if deadline <= 0 {
		deadline = defaultSSEDeadline
	}
	heartbeat := cfg.SSEHeartbeatEvery
	if heartbeat <= 0 {
		heartbeat = defaultSSEBeat
	}
	shutdownCtx := cfg.ShutdownContext
	if shutdownCtx == nil {
		shutdownCtx = context.Background()
	}

	origins := map[string]struct{}{
		"http://localhost:5174": {},
		"http://127.0.0.1:5174": {},
	}
	allowAll := false
	for _, raw := range cfg.CORSOrigins {
		for _, part := range strings.Split(raw, ",") {
			origin := strings.TrimSpace(part)
			if origin == "" {
				continue
			}
			if origin == "*" {
				allowAll = true
				continue
			}
			origins[origin] = struct{}{}
		}
	}

	s := &Server{
		engine:            cfg.Engine,
		sessions:          cfg.Sessions,
		store:             cfg.Store,
		staticDir:         resolveStaticDir(cfg.StaticDir),
		corsOrigins:       origins,
		allowAllCORS:      allowAll,
		sseWriteDeadline:  deadline,
		sseHeartbeatEvery: heartbeat,
		shutdownCtx:       shutdownCtx,
		startedAt:         time.Now(),
		curriculumPayload: curriculum.FullPayload(),
		stackProfiles:     curriculum.StackProfiles(),
	}

	mux := http.NewServeMux()
	s.registerRoutes(mux)
	s.handler = s.withMiddleware(mux)
	return s
}

// Handler returns the complete http.Handler (middleware + router + optional static SPA).
func (s *Server) Handler() http.Handler {
	return s.handler
}

// ServeHTTP delegates to the server's handler chain.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.handler.ServeHTTP(w, r)
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	// 1. Health & static curriculum / playbooks
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/curriculum", s.handleCurriculum)
	mux.HandleFunc("GET /api/playbooks/{missionId}", s.handlePlaybook)

	// 2. Stateless & live 25 Hz / 10 Hz SSE simulation endpoints
	mux.HandleFunc("POST /api/sim/evaluate", s.handleSimEvaluate)
	mux.HandleFunc("POST /api/sim/sessions", s.handleCreateSession)
	mux.HandleFunc("GET /api/sim/sessions/{id}/stream", s.handleSessionStream)
	mux.HandleFunc("PUT /api/sim/sessions/{id}/topology", s.handleUpdateTopology)
	mux.HandleFunc("POST /api/sim/sessions/{id}/control", s.handleSessionControl)
	mux.HandleFunc("POST /api/sim/sessions/{id}/chaos", s.handleSessionChaos)
	mux.HandleFunc("POST /api/sim/sessions/{id}/repair", s.handleSessionRepair)
	mux.HandleFunc("DELETE /api/sim/sessions/{id}", s.handleDeleteSession)

	// 3. Multi-stack codegen & Onora Clinic Scale Lab
	mux.HandleFunc("POST /api/iac/generate", s.handleIacGenerate)
	mux.HandleFunc("POST /api/scale/estimate", s.handleScaleEstimate)

	// 4. Persistence & immutable shareable snapshots
	mux.HandleFunc("GET /api/designs", s.handleListDesigns)
	mux.HandleFunc("PUT /api/designs/{missionId}", s.handleSaveDesign)
	mux.HandleFunc("DELETE /api/designs/{missionId}", s.handleDeleteDesign)
	mux.HandleFunc("GET /api/progress", s.handleGetProgress)
	mux.HandleFunc("PUT /api/progress", s.handleSaveProgress)
	mux.HandleFunc("POST /api/snapshots", s.handleCreateSnapshot)
	mux.HandleFunc("GET /api/snapshots/{id}", s.handleGetSnapshot)

	// Catch-all for unmatched /api/* routes so they never fall back to index.html.
	mux.HandleFunc("/api/", s.handleAPINotFound)

	// Optional static built React SPA with client-side fallback.
	if s.staticDir != "" {
		mux.Handle("/", s.staticSPAHandler())
	}
}

func (s *Server) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security headers on every response.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")

		// CORS handling for API endpoints.
		origin := r.Header.Get("Origin")
		if origin != "" && s.isAllowedOrigin(origin) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Accept, Cache-Control, Last-Event-ID, X-Request-Id")
			w.Header().Set("Access-Control-Max-Age", "600")
		}

		if r.Method == http.MethodOptions && strings.HasPrefix(r.URL.Path, "/api/") {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) isAllowedOrigin(origin string) bool {
	if s.allowAllCORS {
		return true
	}
	_, ok := s.corsOrigins[origin]
	return ok
}

func resolveStaticDir(candidate string) string {
	dir := strings.TrimSpace(candidate)
	if dir == "" {
		return ""
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	info, err := os.Stat(filepath.Join(abs, "index.html"))
	if err != nil || info.IsDir() {
		return ""
	}
	return abs
}

func (s *Server) staticSPAHandler() http.Handler {
	indexPath := filepath.Join(s.staticDir, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			s.handleAPINotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Only GET and HEAD are supported for static assets.")
			return
		}

		rel := strings.TrimPrefix(filepath.Clean("/"+r.URL.Path), "/")
		if rel != "" && rel != "." {
			fullPath := filepath.Join(s.staticDir, rel)
			relCheck, err := filepath.Rel(s.staticDir, fullPath)
			if err == nil && !strings.HasPrefix(relCheck, "..") {
				if info, statErr := os.Stat(fullPath); statErr == nil && !info.IsDir() {
					if strings.HasPrefix(rel, "assets/") || strings.HasPrefix(rel, "sfx/") {
						w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
					} else {
						w.Header().Set("Cache-Control", "no-cache")
					}
					http.ServeFile(w, r, fullPath)
					return
				}
			}
		}

		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFile(w, r, indexPath)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxJSONBodyBytes)
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(dst); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds the 1 MiB limit.")
			return false
		}
		if errors.Is(err, io.EOF) {
			writeError(w, http.StatusBadRequest, "empty_body", "Request body cannot be empty.")
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body contains malformed JSON.")
		return false
	}
	// Reject unexpected trailing tokens.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		writeError(w, http.StatusBadRequest, "invalid_json", "Request body must contain a single JSON object.")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "encode_failed", "Failed to encode JSON response.")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(encoded)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(model.ErrorResponse{
		Error: model.APIError{
			Code:    code,
			Message: message,
		},
	})
}

func isNotFoundErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, store.ErrNotFound) ||
		errors.Is(err, sim.ErrSessionNotFound) ||
		errors.Is(err, sim.ErrMissionNotFound) ||
		errors.Is(err, sim.ErrNodeNotFound) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "unknown mission")
}
