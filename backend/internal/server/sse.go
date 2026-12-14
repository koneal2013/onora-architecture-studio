package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type sseHeartbeatPayload struct {
	ServerTimeMs int64  `json:"serverTimeMs"`
	SessionID    string `json:"sessionId"`
}

// handleSessionStream streams live 10 Hz SimFrames over Server-Sent Events.
// Every write+flush is guarded by a per-write deadline via http.ResponseController,
// cleared immediately afterward so slow clients cannot pin goroutines while healthy
// long-lived streams remain uninterrupted (mirroring Onora's boundedResponseWrites).
func (s *Server) handleSessionStream(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	initial, ch, unsubscribe, ok := s.sessions.Subscribe(id)
	if !ok {
		writeError(w, http.StatusNotFound, "session_not_found", "Simulation session not found.")
		return
	}
	defer unsubscribe()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	rc := http.NewResponseController(w)

	if err := s.writeSSEEvent(w, rc, "init", strconv.FormatInt(initial.Seq, 10), initial); err != nil {
		return
	}

	heartbeat := time.NewTicker(s.sseHeartbeatEvery)
	defer heartbeat.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.shutdownCtx.Done():
			return
		case frame, open := <-ch:
			if !open {
				return
			}
			if err := s.writeSSEEvent(w, rc, "frame", strconv.FormatInt(frame.Seq, 10), frame); err != nil {
				return
			}
		case now := <-heartbeat.C:
			if err := s.writeSSEEvent(w, rc, "heartbeat", "", sseHeartbeatPayload{
				ServerTimeMs: now.UnixMilli(),
				SessionID:    id,
			}); err != nil {
				return
			}
		}
	}
}

func (s *Server) writeSSEEvent(w http.ResponseWriter, rc *http.ResponseController, eventName, eventID string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	// Set a bounded per-write deadline (10s default) and clear immediately after flush.
	if err := rc.SetWriteDeadline(time.Now().Add(s.sseWriteDeadline)); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	defer func() {
		_ = rc.SetWriteDeadline(time.Time{})
	}()

	if eventID != "" {
		if _, err := fmt.Fprintf(w, "id: %s\n", eventID); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", eventName, raw); err != nil {
		return err
	}
	if err := rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return err
	}
	return nil
}
