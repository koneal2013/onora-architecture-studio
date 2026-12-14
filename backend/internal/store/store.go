// Package store provides atomic, concurrency-safe JSON file persistence for
// saved mission designs, learner progress, and immutable shareable snapshots.
package store

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

const (
	DefaultDataDir  = ".onora-game-data"
	designsFilename = "designs.json"
	progressFile    = "progress.json"
	snapshotsSubdir = "snapshots"
)

var (
	// ErrNotFound is returned when a requested design or snapshot does not exist.
	ErrNotFound = errors.New("not found")
	// ErrInvalidID is returned when an identifier contains unsafe or malformed characters.
	ErrInvalidID = errors.New("invalid identifier")

	validSnapshotIDRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,64}$`)
)

// Store manages atomic JSON persistence inside dataDir.
type Store struct {
	mu      sync.RWMutex
	dataDir string
}

// New initializes a Store rooted at dataDir (defaulting to ".onora-game-data").
func New(dataDir string) (*Store, error) {
	dir := strings.TrimSpace(dataDir)
	if dir == "" {
		dir = DefaultDataDir
	}
	if err := os.MkdirAll(filepath.Join(dir, snapshotsSubdir), 0o755); err != nil {
		return nil, fmt.Errorf("create store directories: %w", err)
	}
	return &Store{dataDir: dir}, nil
}

// DataDir returns the resolved storage directory path.
func (s *Store) DataDir() string {
	return s.dataDir
}

// DefaultProgress returns initial learner progress when progress.json does not yet exist.
func DefaultProgress() model.UserProgress {
	return model.UserProgress{
		CompletedMissionIDs: []string{},
		CurrentMissionID:    "L1",
		StackProfile:        model.StackOnoraLightsail,
		Theme:               model.ThemeLight,
		SoundEnabled:        true,
		GridCols:            50,
		GridRows:            20,
	}
}

func (s *Store) designsPath() string {
	return filepath.Join(s.dataDir, designsFilename)
}

func (s *Store) progressPath() string {
	return filepath.Join(s.dataDir, progressFile)
}

func (s *Store) snapshotPath(id string) string {
	return filepath.Join(s.dataDir, snapshotsSubdir, id+".json")
}

// ListDesigns loads all saved mission designs.
func (s *Store) ListDesigns() (model.SavedDesignsStore, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readDesignsLocked()
}

// GetDesign fetches a single saved mission design by mission ID.
func (s *Store) GetDesign(missionID string) (model.SavedMissionDesign, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	all, err := s.readDesignsLocked()
	if err != nil {
		return model.SavedMissionDesign{}, false, err
	}
	design, ok := all.Designs[missionID]
	return design, ok, nil
}

// SaveDesign atomically persists a validated mission design.
func (s *Store) SaveDesign(design model.SavedMissionDesign) (model.SavedMissionDesign, error) {
	missionID := strings.TrimSpace(design.MissionID)
	if missionID == "" {
		return model.SavedMissionDesign{}, fmt.Errorf("%w: missionId is required", ErrInvalidID)
	}
	design.MissionID = missionID
	if design.Nodes == nil {
		design.Nodes = []model.BlueprintNodeSpec{}
	}
	if design.Edges == nil {
		design.Edges = []model.BlueprintEdgeSpec{}
	}
	if design.StackProfile != "" && !model.IsValidStackProfile(design.StackProfile) {
		design.StackProfile = model.StackOnoraLightsail
	}
	design.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := s.readDesignsLocked()
	if err != nil {
		return model.SavedMissionDesign{}, err
	}
	all.Version = 1
	all.Designs[missionID] = cloneDesign(design)
	if err := writeJSONAtomic(s.designsPath(), all); err != nil {
		return model.SavedMissionDesign{}, err
	}
	return cloneDesign(design), nil
}

// DeleteDesign removes a saved mission design if present.
func (s *Store) DeleteDesign(missionID string) (bool, error) {
	missionID = strings.TrimSpace(missionID)
	if missionID == "" {
		return false, fmt.Errorf("%w: missionId is required", ErrInvalidID)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	all, err := s.readDesignsLocked()
	if err != nil {
		return false, err
	}
	if _, exists := all.Designs[missionID]; !exists {
		return false, nil
	}
	delete(all.Designs, missionID)
	if err := writeJSONAtomic(s.designsPath(), all); err != nil {
		return false, err
	}
	return true, nil
}

// GetProgress loads saved user progress or returns sensible defaults if absent.
func (s *Store) GetProgress() (model.UserProgress, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	raw, err := os.ReadFile(s.progressPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultProgress(), nil
		}
		return model.UserProgress{}, fmt.Errorf("read progress: %w", err)
	}
	var p model.UserProgress
	if err := json.Unmarshal(raw, &p); err != nil {
		return model.UserProgress{}, fmt.Errorf("decode progress: %w", err)
	}
	return normalizeProgress(p), nil
}

// SaveProgress validates, normalizes, and atomically writes user progress.
func (s *Store) SaveProgress(p model.UserProgress) (model.UserProgress, error) {
	normalized := normalizeProgress(p)

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := writeJSONAtomic(s.progressPath(), normalized); err != nil {
		return model.UserProgress{}, err
	}
	return cloneProgress(normalized), nil
}

// CreateSnapshot writes a new immutable architecture snapshot with a short random hex ID.
func (s *Store) CreateSnapshot(req model.CreateSnapshotRequest) (model.DesignSnapshot, error) {
	missionID := strings.TrimSpace(req.MissionID)
	if missionID == "" {
		return model.DesignSnapshot{}, fmt.Errorf("%w: missionId is required", ErrInvalidID)
	}

	profile := req.StackProfile
	if !model.IsValidStackProfile(profile) {
		profile = model.StackOnoraLightsail
	}
	gridCols := clampInt(req.GridCols, 14, 120, 50)
	gridRows := clampInt(req.GridRows, 8, 60, 20)
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = fmt.Sprintf("Onora %s Architecture Snapshot", missionID)
	}
	if len(title) > 120 {
		title = title[:120]
	}

	nodes := make([]model.BlueprintNodeSpec, len(req.Nodes))
	copy(nodes, req.Nodes)
	edges := make([]model.BlueprintEdgeSpec, len(req.Edges))
	copy(edges, req.Edges)

	var trafficCopy *model.TrafficMix
	if req.SandboxTraffic != nil {
		t := *req.SandboxTraffic
		trafficCopy = &t
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id, err := s.generateUniqueSnapshotIDLocked()
	if err != nil {
		return model.DesignSnapshot{}, err
	}

	snap := model.DesignSnapshot{
		ID:             id,
		Title:          title,
		MissionID:      missionID,
		StackProfile:   profile,
		GridCols:       gridCols,
		GridRows:       gridRows,
		Nodes:          nodes,
		Edges:          edges,
		SandboxTraffic: trafficCopy,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	if err := writeJSONAtomic(s.snapshotPath(id), snap); err != nil {
		return model.DesignSnapshot{}, err
	}
	return snap, nil
}

// GetSnapshot loads an immutable snapshot by its short ID.
func (s *Store) GetSnapshot(id string) (model.DesignSnapshot, error) {
	id = strings.TrimSpace(id)
	if !validSnapshotIDRe.MatchString(id) {
		return model.DesignSnapshot{}, ErrNotFound
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	raw, err := os.ReadFile(s.snapshotPath(id))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return model.DesignSnapshot{}, ErrNotFound
		}
		return model.DesignSnapshot{}, fmt.Errorf("read snapshot %s: %w", id, err)
	}
	var snap model.DesignSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return model.DesignSnapshot{}, fmt.Errorf("decode snapshot %s: %w", id, err)
	}
	if snap.Nodes == nil {
		snap.Nodes = []model.BlueprintNodeSpec{}
	}
	if snap.Edges == nil {
		snap.Edges = []model.BlueprintEdgeSpec{}
	}
	return snap, nil
}

func (s *Store) readDesignsLocked() (model.SavedDesignsStore, error) {
	empty := model.SavedDesignsStore{
		Version: 1,
		Designs: make(map[string]model.SavedMissionDesign),
	}
	raw, err := os.ReadFile(s.designsPath())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return empty, nil
		}
		return model.SavedDesignsStore{}, fmt.Errorf("read designs: %w", err)
	}
	var loaded model.SavedDesignsStore
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return model.SavedDesignsStore{}, fmt.Errorf("decode designs: %w", err)
	}
	if loaded.Version == 0 {
		loaded.Version = 1
	}
	if loaded.Designs == nil {
		loaded.Designs = make(map[string]model.SavedMissionDesign)
	}
	cloned := model.SavedDesignsStore{
		Version: loaded.Version,
		Designs: make(map[string]model.SavedMissionDesign, len(loaded.Designs)),
	}
	for k, d := range loaded.Designs {
		cloned.Designs[k] = cloneDesign(d)
	}
	return cloned, nil
}

func (s *Store) generateUniqueSnapshotIDLocked() (string, error) {
	for range 8 {
		var buf [5]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return "", fmt.Errorf("generate snapshot id: %w", err)
		}
		id := hex.EncodeToString(buf[:]) // 10 URL-safe lowercase hex chars
		if _, err := os.Stat(s.snapshotPath(id)); errors.Is(err, os.ErrNotExist) {
			return id, nil
		}
	}
	return "", errors.New("unable to allocate unique snapshot id")
}

func writeJSONAtomic(targetPath string, value any) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("ensure directory %s: %w", dir, err)
	}
	encoded, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal json: %w", err)
	}
	encoded = append(encoded, '\n')

	tmp, err := os.CreateTemp(dir, ".onora-tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("atomic rename %s: %w", targetPath, err)
	}
	cleanup = false
	return nil
}

func normalizeProgress(p model.UserProgress) model.UserProgress {
	def := DefaultProgress()
	seen := make(map[string]struct{}, len(p.CompletedMissionIDs))
	completed := make([]string, 0, len(p.CompletedMissionIDs))
	for _, id := range p.CompletedMissionIDs {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; !dup {
			seen[id] = struct{}{}
			completed = append(completed, id)
		}
	}
	p.CompletedMissionIDs = completed
	if strings.TrimSpace(p.CurrentMissionID) == "" {
		p.CurrentMissionID = def.CurrentMissionID
	}
	if !model.IsValidStackProfile(p.StackProfile) {
		p.StackProfile = def.StackProfile
	}
	if p.Theme != model.ThemeLight && p.Theme != model.ThemeDark {
		p.Theme = def.Theme
	}
	p.GridCols = clampInt(p.GridCols, 14, 120, def.GridCols)
	p.GridRows = clampInt(p.GridRows, 8, 60, def.GridRows)
	return p
}

func cloneProgress(p model.UserProgress) model.UserProgress {
	cp := p
	cp.CompletedMissionIDs = append([]string{}, p.CompletedMissionIDs...)
	return cp
}

func cloneDesign(d model.SavedMissionDesign) model.SavedMissionDesign {
	cp := d
	if d.Nodes == nil {
		cp.Nodes = []model.BlueprintNodeSpec{}
	} else {
		cp.Nodes = make([]model.BlueprintNodeSpec, len(d.Nodes))
		for i, n := range d.Nodes {
			if n.Config != nil {
				cfg := *n.Config
				n.Config = &cfg
			}
			cp.Nodes[i] = n
		}
	}
	if d.Edges == nil {
		cp.Edges = []model.BlueprintEdgeSpec{}
	} else {
		cp.Edges = append([]model.BlueprintEdgeSpec{}, d.Edges...)
	}
	if d.SandboxTraffic != nil {
		t := *d.SandboxTraffic
		cp.SandboxTraffic = &t
	}
	return cp
}

func clampInt(v, lo, hi, fallback int) int {
	if v == 0 {
		return fallback
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
