package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/curriculum"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/server"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/sim"
	"github.com/koneal2013/onora-architecture-studio/backend/internal/store"
)

func main() {
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = strings.TrimSpace(os.Getenv("ONORA_GAME_PORT"))
	}
	if port == "" {
		port = "8095"
	}

	dataDir := strings.TrimSpace(os.Getenv("ONORA_GAME_DATA_DIR"))
	if dataDir == "" {
		dataDir = store.DefaultDataDir
	}

	st, err := store.New(dataDir)
	if err != nil {
		log.Fatalf("initialize store (%s): %v", dataDir, err)
	}

	engine := sim.NewEngine(sim.Registry{
		Catalog:  curriculum.NodeCatalog(),
		Guides:   curriculum.ComponentGuides(),
		Stacks:   curriculum.StackProfiles(),
		Missions: curriculum.MissionMap(),
	})
	sessions := sim.NewSessionManager(engine)

	staticDir := detectStaticDir()
	var corsOrigins []string
	if raw := strings.TrimSpace(os.Getenv("ONORA_GAME_CORS_ORIGIN")); raw != "" {
		corsOrigins = append(corsOrigins, raw)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	apiServer := server.New(server.Config{
		Engine:          engine,
		Sessions:        sessions,
		Store:           st,
		StaticDir:       staticDir,
		CORSOrigins:     corsOrigins,
		ShutdownContext: ctx,
	})

	addr := ":" + port
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           apiServer.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       60 * time.Second,
		// WriteTimeout is intentionally omitted so long-lived SSE streams stay open;
		// SSE writes enforce a per-write 10s deadline via http.ResponseController.
	}

	go func() {
		<-ctx.Done()
		log.Printf("shutdown signal received; closing active simulation sessions...")
		sessions.CloseAll()
		shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := httpSrv.Shutdown(shutCtx); err != nil {
			log.Printf("graceful HTTP shutdown error: %v", err)
		}
	}()

	if staticDir != "" {
		log.Printf("Onora Architecture Studio listening on %s (data=%s, static=%s)", addr, st.DataDir(), staticDir)
	} else {
		log.Printf("Onora Architecture Studio API listening on %s (data=%s)", addr, st.DataDir())
	}

	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		sessions.CloseAll()
		log.Fatalf("server stopped unexpectedly: %v", err)
	}
}

func detectStaticDir() string {
	candidates := []string{
		strings.TrimSpace(os.Getenv("ONORA_GAME_STATIC_DIR")),
		strings.TrimSpace(os.Getenv("ONORA_STATIC_DIR")),
		filepath.Join("..", "frontend", "dist"),
		filepath.Join("frontend", "dist"),
	}
	for _, candidate := range candidates {
		if candidate == "" {
			continue
		}
		if info, err := os.Stat(filepath.Join(candidate, "index.html")); err == nil && !info.IsDir() {
			return candidate
		}
	}
	return ""
}
