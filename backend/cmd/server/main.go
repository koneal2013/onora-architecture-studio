package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8095"
	}
	started := time.Now()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(model.HealthResponse{
			Status:         "ok",
			Version:        "0.1.0",
			ActiveSessions: 0,
			UptimeSec:      time.Since(started).Seconds(),
		})
	})

	addr := ":" + port
	log.Printf("Onora Architecture Studio scaffold server listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
