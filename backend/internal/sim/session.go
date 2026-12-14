package sim

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

const (
	sessionTickInterval      = 40 * time.Millisecond  // 25 Hz fixed physics step
	sessionBroadcastInterval = 100 * time.Millisecond // 10 Hz SSE frame broadcast
	sessionTickDtSec         = 0.04
	subscriberBufferSize     = 8
	maxPendingEvents         = 64
)

type simSession struct {
	id            string
	mission       model.MissionDefinition
	state         model.SimulationState
	seq           int64
	pendingEvents []model.SimEvent
	subs          map[uint64]chan model.SimFrame
	nextSubID     uint64
	closed        bool

	mu       sync.Mutex
	stopCh   chan struct{}
	doneCh   chan struct{}
	stopOnce sync.Once
}

func (s *simSession) stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

func (s *simSession) buildFrameLocked(engine *Engine, events []model.SimEvent) model.SimFrame {
	cloned := cloneSimulationState(s.state)
	objectives := engine.EvaluateObjectives(cloned, s.mission)
	evCopy := make([]model.SimEvent, len(events))
	copy(evCopy, events)
	return model.SimFrame{
		Seq:                s.seq,
		ServerTimeMs:       time.Now().UnixMilli(),
		SessionID:          s.id,
		MissionID:          cloned.MissionID,
		StackProfile:       cloned.StackProfile,
		GridCols:           cloned.GridCols,
		GridRows:           cloned.GridRows,
		Running:            cloned.Running,
		Speed:              cloned.Speed,
		SolutionMode:       cloned.SolutionMode,
		SustainProgressSec: cloned.SustainProgressSec,
		MissionComplete:    cloned.MissionComplete,
		ChaosSurvivedCount: cloned.ChaosSurvivedCount,
		SandboxTraffic:     cloned.SandboxTraffic,
		Nodes:              cloned.Nodes,
		Edges:              cloned.Edges,
		ActiveChaos:        cloned.ActiveChaos,
		Events:             evCopy,
		Telemetry:          cloned.Telemetry,
		Objectives:         objectives,
	}
}

func (s *simSession) broadcastLocked(engine *Engine, extraEvents []model.SimEvent) {
	if len(extraEvents) > 0 {
		s.pendingEvents = append(s.pendingEvents, extraEvents...)
		if len(s.pendingEvents) > maxPendingEvents {
			s.pendingEvents = s.pendingEvents[len(s.pendingEvents)-maxPendingEvents:]
		}
	}
	if len(s.subs) == 0 {
		s.pendingEvents = s.pendingEvents[:0]
		return
	}
	s.seq++
	events := s.pendingEvents
	s.pendingEvents = nil
	frame := s.buildFrameLocked(engine, events)
	for _, ch := range s.subs {
		select {
		case ch <- frame:
		default:
			// Non-blocking drop when SSE consumer lags behind 10 Hz.
		}
	}
}

func (s *simSession) snapshotLocked(engine *Engine, warnings []string) model.SessionSnapshotResponse {
	cloned := cloneSimulationState(s.state)
	objectives := engine.EvaluateObjectives(cloned, s.mission)
	return model.SessionSnapshotResponse{
		SessionID:  s.id,
		State:      cloned,
		Objectives: objectives,
		Warnings:   warnings,
	}
}

// SessionManager manages concurrent 25 Hz server-side simulation sessions and
// broadcasts 10 Hz SimFrame snapshots to SSE subscribers with clean lifecycle
// shutdown and zero goroutine leaks.
type SessionManager struct {
	engine   *Engine
	mu       sync.RWMutex
	sessions map[string]*simSession
	closed   bool
	wg       sync.WaitGroup
}

// NewSessionManager creates a thread-safe SessionManager backed by engine.
func NewSessionManager(engine *Engine) *SessionManager {
	return &SessionManager{
		engine:   engine,
		sessions: make(map[string]*simSession),
	}
}

func generateSessionID() string {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("sim-%d", time.Now().UnixNano())
	}
	return "sim-" + hex.EncodeToString(raw[:])
}

func fitGridToNodes(cols, rows int, nodes []model.CityNode) (int, int) {
	c := clampInt(cols, minGridCols, maxGridCols)
	r := clampInt(rows, minGridRows, maxGridRows)
	for _, n := range nodes {
		if n.GridX >= c {
			c = clampInt(n.GridX+1, minGridCols, maxGridCols)
		}
		if n.GridY >= r {
			r = clampInt(n.GridY+1, minGridRows, maxGridRows)
		}
	}
	return c, r
}

func (m *SessionManager) lookup(id string) (*simSession, bool) {
	m.mu.RLock()
	s, ok := m.sessions[id]
	m.mu.RUnlock()
	return s, ok
}

func (m *SessionManager) runLoop(s *simSession) {
	defer func() {
		s.mu.Lock()
		s.closed = true
		for subID, ch := range s.subs {
			close(ch)
			delete(s.subs, subID)
		}
		s.mu.Unlock()
		close(s.doneCh)
		m.wg.Done()
	}()

	ticker := time.NewTicker(sessionTickInterval)
	defer ticker.Stop()

	var broadcastAccum time.Duration
	for {
		select {
		case <-s.stopCh:
			return
		case <-ticker.C:
			broadcastAccum += sessionTickInterval
			shouldBroadcast := broadcastAccum >= sessionBroadcastInterval
			if shouldBroadcast {
				broadcastAccum -= sessionBroadcastInterval
			}

			s.mu.Lock()
			if s.state.Running {
				evs := m.engine.Step(&s.state, s.mission, sessionTickDtSec)
				if len(evs) > 0 {
					s.pendingEvents = append(s.pendingEvents, evs...)
					if len(s.pendingEvents) > maxPendingEvents {
						s.pendingEvents = s.pendingEvents[len(s.pendingEvents)-maxPendingEvents:]
					}
				}
			}
			if shouldBroadcast && (s.state.Running || len(s.pendingEvents) > 0) {
				s.broadcastLocked(m.engine, nil)
			}
			s.mu.Unlock()
		}
	}
}

// Create starts a new 25 Hz live simulation session and returns its initial snapshot.
func (m *SessionManager) Create(req model.CreateSessionRequest) (model.SessionSnapshotResponse, error) {
	mission, ok := m.engine.reg.Missions[req.MissionID]
	if !ok {
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: %q", ErrMissionNotFound, req.MissionID)
	}

	stack := req.StackProfile
	if stack == "" {
		stack = model.StackOnoraLightsail
	}
	if !model.IsValidStackProfile(stack) {
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: unknown stackProfile %q", ErrInvalidDesign, stack)
	}

	cols := req.GridCols
	if cols <= 0 {
		cols = mission.GridCols
	}
	if cols <= 0 {
		cols = defaultGridCols
	}
	rows := req.GridRows
	if rows <= 0 {
		rows = mission.GridRows
	}
	if rows <= 0 {
		rows = defaultGridRows
	}

	var warnings []string
	nodeSpecs := req.Nodes
	edgeSpecs := req.Edges
	if len(nodeSpecs) > 0 {
		clean, w, err := m.engine.ValidateDesign(mission, model.SavedMissionDesign{
			MissionID:      mission.ID,
			StackProfile:   stack,
			GridCols:       cols,
			GridRows:       rows,
			Nodes:          nodeSpecs,
			Edges:          edgeSpecs,
			SandboxTraffic: req.SandboxTraffic,
		}, cols, rows)
		if err != nil {
			return model.SessionSnapshotResponse{}, err
		}
		nodeSpecs = clean.Nodes
		edgeSpecs = clean.Edges
		cols = clean.GridCols
		rows = clean.GridRows
		warnings = w
	}

	state := m.engine.BuildMissionState(mission, stack, nodeSpecs, edgeSpecs, req.SolutionMode)
	state.GridCols = clampInt(cols, minGridCols, maxGridCols)
	state.GridRows = clampInt(rows, minGridRows, maxGridRows)
	if req.SandboxTraffic != nil {
		validMix, err := validateTrafficMix(*req.SandboxTraffic)
		if err != nil {
			return model.SessionSnapshotResponse{}, err
		}
		state.SandboxTraffic = validMix
	}
	if req.Speed != 0 {
		if req.Speed != 1 && req.Speed != 2 && req.Speed != 4 {
			return model.SessionSnapshotResponse{}, fmt.Errorf("%w: speed must be 1, 2, or 4", ErrInvalidControl)
		}
		state.Speed = req.Speed
	}
	if req.Running != nil {
		state.Running = *req.Running
	}
	m.engine.RecalculateLiveMetrics(&state, mission)

	sess := &simSession{
		id:      generateSessionID(),
		mission: mission,
		state:   state,
		subs:    make(map[uint64]chan model.SimFrame),
		stopCh:  make(chan struct{}),
		doneCh:  make(chan struct{}),
	}

	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: session manager is closed", ErrSessionNotFound)
	}
	m.sessions[sess.id] = sess
	m.wg.Add(1)
	m.mu.Unlock()

	go m.runLoop(sess)

	sess.mu.Lock()
	snap := sess.snapshotLocked(m.engine, warnings)
	sess.mu.Unlock()
	return snap, nil
}

// Get returns the current snapshot for session id, if it exists.
func (m *SessionManager) Get(id string) (model.SessionSnapshotResponse, bool) {
	sess, ok := m.lookup(id)
	if !ok {
		return model.SessionSnapshotResponse{}, false
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.closed {
		return model.SessionSnapshotResponse{}, false
	}
	return sess.snapshotLocked(m.engine, nil), true
}

// UpdateTopology validates and applies a topology edit to a running session,
// preserving live health/repair/counters for unchanged node IDs and severed flags
// for existing edges, recalculating live metrics immediately, and pushing a frame.
func (m *SessionManager) UpdateTopology(
	id string,
	req model.UpdateTopologyRequest,
) (model.SessionSnapshotResponse, error) {
	sess, ok := m.lookup(id)
	if !ok {
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.closed {
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	cols := req.GridCols
	if cols <= 0 {
		cols = sess.state.GridCols
	}
	rows := req.GridRows
	if rows <= 0 {
		rows = sess.state.GridRows
	}

	clean, warnings, err := m.engine.ValidateDesign(sess.mission, model.SavedMissionDesign{
		MissionID:    sess.mission.ID,
		StackProfile: sess.state.StackProfile,
		GridCols:     cols,
		GridRows:     rows,
		Nodes:        req.Nodes,
		Edges:        req.Edges,
	}, cols, rows)
	if err != nil {
		return model.SessionSnapshotResponse{}, err
	}

	prevNodes := make(map[string]model.CityNode, len(sess.state.Nodes))
	for _, n := range sess.state.Nodes {
		prevNodes[n.ID] = n
	}
	prevSevered := make(map[string]bool, len(sess.state.Edges))
	for _, edge := range sess.state.Edges {
		if edge.Severed {
			prevSevered[edge.From+"__"+edge.To] = true
		}
	}

	nextNodes := make([]model.CityNode, 0, len(clean.Nodes))
	validIDs := make(map[string]struct{}, len(clean.Nodes))
	for _, spec := range clean.Nodes {
		validIDs[spec.ID] = struct{}{}
		node := createCityNode(m.engine, spec, sess.state.StackProfile)
		if prev, exists := prevNodes[spec.ID]; exists && prev.Kind == spec.Kind {
			node.Health = prev.Health
			node.Status = prev.Status
			node.RepairProgress = prev.RepairProgress
			node.QueueDepth = prev.QueueDepth
			node.ProcessedCount = prev.ProcessedCount
			node.DroppedCount = prev.DroppedCount
			node.BlockedCount = prev.BlockedCount
			node.CacheHits = prev.CacheHits
			node.CacheMisses = prev.CacheMisses
			node.ChunksCreated = prev.ChunksCreated
			node.PulseIntensity = prev.PulseIntensity
			node.EffectiveCapQps = round1(m.engine.NodeEffectiveCapacity(node))
			node.EffectiveLatMs = round1(m.engine.NodeEffectiveLatency(node, sess.state.StackProfile))
		}
		nextNodes = append(nextNodes, node)
	}

	nextEdges := buildCityEdges(clean.Edges, validIDs)
	for i := range nextEdges {
		if prevSevered[nextEdges[i].From+"__"+nextEdges[i].To] {
			nextEdges[i].Severed = true
		}
	}

	sess.state.GridCols = clean.GridCols
	sess.state.GridRows = clean.GridRows
	sess.state.Nodes = nextNodes
	sess.state.Edges = nextEdges
	m.engine.RecalculateLiveMetrics(&sess.state, sess.mission)
	sess.broadcastLocked(m.engine, nil)

	return sess.snapshotLocked(m.engine, warnings), nil
}

// Control applies play/pause, speed, reset, load_solution, set_traffic, set_stack,
// or switch_mission mutations to an active session.
func (m *SessionManager) Control(
	id string,
	req model.SessionControlRequest,
) (model.SessionSnapshotResponse, error) {
	sess, ok := m.lookup(id)
	if !ok {
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.closed {
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	var warnings []string
	switch req.Action {
	case model.ControlPlay:
		sess.state.Running = true

	case model.ControlPause:
		sess.state.Running = false

	case model.ControlSetSpeed:
		if req.Speed != 1 && req.Speed != 2 && req.Speed != 4 {
			return model.SessionSnapshotResponse{}, fmt.Errorf("%w: speed %d must be 1, 2, or 4", ErrInvalidControl, req.Speed)
		}
		sess.state.Speed = req.Speed

	case model.ControlReset:
		prevStack := sess.state.StackProfile
		prevCols, prevRows := sess.state.GridCols, sess.state.GridRows
		prevSpeed, prevRunning := sess.state.Speed, sess.state.Running
		sess.state = m.engine.BuildMissionState(sess.mission, prevStack, nil, nil, false)
		sess.state.GridCols, sess.state.GridRows = fitGridToNodes(prevCols, prevRows, sess.state.Nodes)
		sess.state.Speed = prevSpeed
		sess.state.Running = prevRunning
		sess.state.SolutionMode = false
		m.engine.RecalculateLiveMetrics(&sess.state, sess.mission)

	case model.ControlLoadSolution:
		prevStack := sess.state.StackProfile
		prevCols, prevRows := sess.state.GridCols, sess.state.GridRows
		prevSpeed, prevRunning := sess.state.Speed, sess.state.Running
		solMode := true
		if req.SolutionMode != nil {
			solMode = *req.SolutionMode
		}
		sess.state = m.engine.BuildMissionState(sess.mission, prevStack, nil, nil, true)
		sess.state.GridCols, sess.state.GridRows = fitGridToNodes(prevCols, prevRows, sess.state.Nodes)
		sess.state.Speed = prevSpeed
		sess.state.Running = prevRunning
		sess.state.SolutionMode = solMode
		m.engine.RecalculateLiveMetrics(&sess.state, sess.mission)

	case model.ControlSetTraffic:
		if req.SandboxTraffic == nil {
			return model.SessionSnapshotResponse{}, fmt.Errorf("%w: sandboxTraffic is required", ErrInvalidControl)
		}
		validMix, err := validateTrafficMix(*req.SandboxTraffic)
		if err != nil {
			return model.SessionSnapshotResponse{}, err
		}
		sess.state.SandboxTraffic = validMix
		m.engine.RecalculateLiveMetrics(&sess.state, sess.mission)

	case model.ControlSetStack:
		if !model.IsValidStackProfile(req.StackProfile) {
			return model.SessionSnapshotResponse{}, fmt.Errorf("%w: unknown stackProfile %q", ErrInvalidControl, req.StackProfile)
		}
		sess.state.StackProfile = req.StackProfile
		m.engine.RecalculateLiveMetrics(&sess.state, sess.mission)

	case model.ControlSwitchMission:
		nextMission, exists := m.engine.reg.Missions[req.MissionID]
		if !exists {
			return model.SessionSnapshotResponse{}, fmt.Errorf("%w: %q", ErrMissionNotFound, req.MissionID)
		}
		prevStack := sess.state.StackProfile
		if req.StackProfile != "" {
			if !model.IsValidStackProfile(req.StackProfile) {
				return model.SessionSnapshotResponse{}, fmt.Errorf("%w: unknown stackProfile %q", ErrInvalidControl, req.StackProfile)
			}
			prevStack = req.StackProfile
		}
		prevCols, prevRows := sess.state.GridCols, sess.state.GridRows
		prevSpeed, prevRunning := sess.state.Speed, sess.state.Running

		solMode := false
		if req.SolutionMode != nil {
			solMode = *req.SolutionMode
		}

		nodeSpecs := req.Nodes
		edgeSpecs := req.Edges
		if len(nodeSpecs) > 0 {
			clean, w, err := m.engine.ValidateDesign(nextMission, model.SavedMissionDesign{
				MissionID:      nextMission.ID,
				StackProfile:   prevStack,
				GridCols:       prevCols,
				GridRows:       prevRows,
				Nodes:          nodeSpecs,
				Edges:          edgeSpecs,
				SandboxTraffic: req.SandboxTraffic,
			}, prevCols, prevRows)
			if err != nil {
				return model.SessionSnapshotResponse{}, err
			}
			nodeSpecs = clean.Nodes
			edgeSpecs = clean.Edges
			warnings = w
		}

		sess.mission = nextMission
		sess.state = m.engine.BuildMissionState(nextMission, prevStack, nodeSpecs, edgeSpecs, solMode)
		sess.state.GridCols, sess.state.GridRows = fitGridToNodes(prevCols, prevRows, sess.state.Nodes)
		sess.state.Speed = prevSpeed
		sess.state.Running = prevRunning
		if req.SandboxTraffic != nil {
			validMix, err := validateTrafficMix(*req.SandboxTraffic)
			if err != nil {
				return model.SessionSnapshotResponse{}, err
			}
			sess.state.SandboxTraffic = validMix
		}
		m.engine.RecalculateLiveMetrics(&sess.state, sess.mission)

	default:
		return model.SessionSnapshotResponse{}, fmt.Errorf("%w: unknown control action %q", ErrInvalidControl, req.Action)
	}

	sess.broadcastLocked(m.engine, nil)
	return sess.snapshotLocked(m.engine, warnings), nil
}

// TriggerChaos injects a chaos fault event into session id and immediately
// broadcasts the resulting frame to SSE subscribers.
func (m *SessionManager) TriggerChaos(id string, kind model.ChaosEventType) (model.ChaosResponse, error) {
	if !model.IsValidChaosEventType(kind) {
		return model.ChaosResponse{}, fmt.Errorf("%w: %q", ErrInvalidChaosType, kind)
	}
	sess, ok := m.lookup(id)
	if !ok {
		return model.ChaosResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.closed {
		return model.ChaosResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	ev, simEvents := m.engine.TriggerChaos(&sess.state, sess.mission, kind)
	sess.broadcastLocked(m.engine, simEvents)

	cloned := cloneSimulationState(sess.state)
	objectives := m.engine.EvaluateObjectives(cloned, sess.mission)
	return model.ChaosResponse{
		Event:      ev,
		State:      cloned,
		Objectives: objectives,
	}, nil
}

// RepairNode accelerates or completes manual repair on nodeID in session id
// and immediately broadcasts the resulting frame to SSE subscribers.
func (m *SessionManager) RepairNode(id string, nodeID string) (model.RepairResponse, error) {
	sess, ok := m.lookup(id)
	if !ok {
		return model.RepairResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.closed {
		return model.RepairResponse{}, fmt.Errorf("%w: %q", ErrSessionNotFound, id)
	}

	found := false
	for _, n := range sess.state.Nodes {
		if n.ID == nodeID {
			found = true
			break
		}
	}
	if !found {
		return model.RepairResponse{}, fmt.Errorf("%w: %q", ErrNodeNotFound, nodeID)
	}

	repaired, nodePtr, simEvents := m.engine.RepairNode(&sess.state, sess.mission, nodeID)
	if repaired || len(simEvents) > 0 {
		sess.broadcastLocked(m.engine, simEvents)
	}

	cloned := cloneSimulationState(sess.state)
	objectives := m.engine.EvaluateObjectives(cloned, sess.mission)
	return model.RepairResponse{
		Repaired:   repaired,
		Node:       nodePtr,
		State:      cloned,
		Objectives: objectives,
	}, nil
}

// Subscribe attaches a non-blocking SSE subscriber channel to session id,
// returning an initial SimFrame, the live frame channel, an idempotent
// unsubscribe function, and ok=true if the session exists and is active.
func (m *SessionManager) Subscribe(id string) (initial model.SimFrame, ch <-chan model.SimFrame, unsubscribe func(), ok bool) {
	sess, exists := m.lookup(id)
	if !exists {
		return model.SimFrame{}, nil, func() {}, false
	}

	sess.mu.Lock()
	defer sess.mu.Unlock()
	if sess.closed {
		return model.SimFrame{}, nil, func() {}, false
	}

	sess.nextSubID++
	subID := sess.nextSubID
	subCh := make(chan model.SimFrame, subscriberBufferSize)
	sess.subs[subID] = subCh
	initialFrame := sess.buildFrameLocked(m.engine, nil)

	unsub := func() {
		sess.mu.Lock()
		if existing, present := sess.subs[subID]; present && !sess.closed {
			delete(sess.subs, subID)
			close(existing)
		}
		sess.mu.Unlock()
	}

	return initialFrame, subCh, unsub, true
}

// Delete stops and removes session id, waiting until its background goroutine exits.
func (m *SessionManager) Delete(id string) bool {
	m.mu.Lock()
	sess, ok := m.sessions[id]
	if ok {
		delete(m.sessions, id)
	}
	m.mu.Unlock()
	if !ok {
		return false
	}
	sess.stop()
	<-sess.doneCh
	return true
}

// ActiveCount returns the number of currently active simulation sessions.
func (m *SessionManager) ActiveCount() int {
	m.mu.RLock()
	n := len(m.sessions)
	m.mu.RUnlock()
	return n
}

// CloseAll terminates every active simulation session and blocks until all
// background ticker goroutines have cleanly exited.
func (m *SessionManager) CloseAll() {
	m.mu.Lock()
	m.closed = true
	active := make([]*simSession, 0, len(m.sessions))
	for id, sess := range m.sessions {
		active = append(active, sess)
		delete(m.sessions, id)
	}
	m.mu.Unlock()

	for _, sess := range active {
		sess.stop()
	}
	m.wg.Wait()
}
