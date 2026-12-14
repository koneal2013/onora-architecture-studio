package sim

import (
	"fmt"
	"math"
	"strings"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

const (
	maxNodeIDLen      = 128
	maxNodeLabelLen   = 120
	maxTrafficChannel = 1_000_000_000.0
)

var (
	validCacheStrategies  = map[string]bool{"cache-aside": true, "write-through": true, "read-through": true}
	validStorageEngines   = map[string]bool{"b-tree": true, "lsm-tree": true}
	validReplicationModes = map[string]bool{"async": true, "sync": true}
	validLBModes          = map[string]bool{"l7-application": true, "l4-network": true}
	validQueueModes       = map[string]bool{"task-queue": true, "event-log": true}
	validShardModes       = map[string]bool{"consistent-hash": true, "key-range": true}
	validShardRouterModes = map[string]bool{"proxy-router": true, "smart-client": true}
	validGatewayModes     = map[string]bool{"token-bucket": true, "sliding-window": true}
	validComputeModes     = map[string]bool{"containers": true, "serverless": true}
	validChunkModes       = map[string]bool{"multipart-tus": true, "gop-video": true}
)

func validateTrafficMix(mix model.TrafficMix) (model.TrafficMix, error) {
	check := func(name string, v float64) error {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > maxTrafficChannel {
			return fmt.Errorf("%w: invalid traffic channel %q value %v", ErrInvalidDesign, name, v)
		}
		return nil
	}
	checks := []struct {
		name string
		val  float64
	}{
		{"read", mix.Read},
		{"write", mix.Write},
		{"static", mix.Static},
		{"freight_truck", mix.FreightTruck},
		{"realtime", mix.Realtime},
		{"celebrity", mix.Celebrity},
		{"payment", mix.Payment},
		{"attack", mix.Attack},
	}
	for _, c := range checks {
		if err := check(c.name, c.val); err != nil {
			return model.TrafficMix{}, err
		}
	}
	return mix, nil
}

func sanitizeNodeConfig(kind model.NodeKind, nodeID string, raw *model.NodeConfig) (*model.NodeConfig, []string, error) {
	if raw == nil {
		return nil, nil, nil
	}

	var warnings []string
	clean := model.NodeConfig{}
	hasAny := false

	if raw.CacheStrategy != "" {
		if !validCacheStrategies[raw.CacheStrategy] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid cacheStrategy %q", ErrInvalidDesign, nodeID, raw.CacheStrategy)
		}
		clean.CacheStrategy = raw.CacheStrategy
		hasAny = true
	}
	if raw.StorageEngine != "" {
		if !validStorageEngines[raw.StorageEngine] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid storageEngine %q", ErrInvalidDesign, nodeID, raw.StorageEngine)
		}
		clean.StorageEngine = raw.StorageEngine
		hasAny = true
	}
	if raw.ReplicationMode != "" {
		if !validReplicationModes[raw.ReplicationMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid replicationMode %q", ErrInvalidDesign, nodeID, raw.ReplicationMode)
		}
		clean.ReplicationMode = raw.ReplicationMode
		hasAny = true
	}
	if raw.LBMode != "" {
		if !validLBModes[raw.LBMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid lbMode %q", ErrInvalidDesign, nodeID, raw.LBMode)
		}
		clean.LBMode = raw.LBMode
		hasAny = true
	}
	if raw.QueueMode != "" {
		if !validQueueModes[raw.QueueMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid queueMode %q", ErrInvalidDesign, nodeID, raw.QueueMode)
		}
		clean.QueueMode = raw.QueueMode
		hasAny = true
	}
	if raw.ShardMode != "" {
		if !validShardModes[raw.ShardMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid shardMode %q", ErrInvalidDesign, nodeID, raw.ShardMode)
		}
		clean.ShardMode = raw.ShardMode
		hasAny = true
	}
	if raw.ShardRouterMode != "" {
		if !validShardRouterModes[raw.ShardRouterMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid shardRouterMode %q", ErrInvalidDesign, nodeID, raw.ShardRouterMode)
		}
		clean.ShardRouterMode = raw.ShardRouterMode
		hasAny = true
	}
	if raw.GatewayMode != "" {
		if !validGatewayModes[raw.GatewayMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid gatewayMode %q", ErrInvalidDesign, nodeID, raw.GatewayMode)
		}
		clean.GatewayMode = raw.GatewayMode
		hasAny = true
	}
	if raw.ComputeMode != "" {
		if !validComputeModes[raw.ComputeMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid computeMode %q", ErrInvalidDesign, nodeID, raw.ComputeMode)
		}
		clean.ComputeMode = raw.ComputeMode
		hasAny = true
	}
	if raw.ChunkMode != "" {
		if !validChunkModes[raw.ChunkMode] {
			return nil, nil, fmt.Errorf("%w: node %q has invalid chunkMode %q", ErrInvalidDesign, nodeID, raw.ChunkMode)
		}
		clean.ChunkMode = raw.ChunkMode
		hasAny = true
	}

	// Numeric knob clamping (Section 3.1 & 3.2)
	if raw.RateLimitRps != 0 {
		if kind == model.NodeGateway {
			clamped := clampInt(raw.RateLimitRps, 200, 2000)
			if clamped != raw.RateLimitRps {
				warnings = append(warnings, fmt.Sprintf("node %q rateLimitRps clamped from %d to %d", nodeID, raw.RateLimitRps, clamped))
			}
			clean.RateLimitRps = clamped
			hasAny = true
		} else {
			warnings = append(warnings, fmt.Sprintf("node %q (%s) ignored rateLimitRps", nodeID, kind))
		}
	}

	if raw.ShardCount != 0 {
		if kind == model.NodeShardedDB {
			clamped := clampInt(raw.ShardCount, 2, 16)
			if clamped != raw.ShardCount {
				warnings = append(warnings, fmt.Sprintf("node %q shardCount clamped from %d to %d", nodeID, raw.ShardCount, clamped))
			}
			clean.ShardCount = clamped
			hasAny = true
		} else {
			warnings = append(warnings, fmt.Sprintf("node %q (%s) ignored shardCount", nodeID, kind))
		}
	}

	if raw.ChunkFactor != 0 {
		if kind == model.NodeChunker {
			clamped := clampInt(raw.ChunkFactor, 2, 6)
			if clamped != raw.ChunkFactor {
				warnings = append(warnings, fmt.Sprintf("node %q chunkFactor clamped from %d to %d", nodeID, raw.ChunkFactor, clamped))
			}
			clean.ChunkFactor = clamped
			hasAny = true
		} else {
			warnings = append(warnings, fmt.Sprintf("node %q (%s) ignored chunkFactor", nodeID, kind))
		}
	}

	if raw.DBPoolSize != 0 {
		switch kind {
		case model.NodeAppServer:
			clamped := clampInt(raw.DBPoolSize, 1, 100)
			if clamped != raw.DBPoolSize {
				warnings = append(warnings, fmt.Sprintf("node %q dbPoolSize clamped from %d to %d", nodeID, raw.DBPoolSize, clamped))
			}
			clean.DBPoolSize = clamped
			hasAny = true
		case model.NodeSQLDB, model.NodeReadReplica, model.NodeShardedDB:
			clamped := clampInt(raw.DBPoolSize, 10, 500)
			if clamped != raw.DBPoolSize {
				warnings = append(warnings, fmt.Sprintf("node %q dbPoolSize clamped from %d to %d", nodeID, raw.DBPoolSize, clamped))
			}
			clean.DBPoolSize = clamped
			hasAny = true
		default:
			warnings = append(warnings, fmt.Sprintf("node %q (%s) ignored dbPoolSize", nodeID, kind))
		}
	}

	if !hasAny {
		return nil, warnings, nil
	}
	return &clean, warnings, nil
}

// ValidateDesign strictly validates and normalizes a SavedMissionDesign against
// the mission's grid bounds, unlocked kinds, locked starter sources, placement
// caps, edge integrity, and numeric knob bounds, stripping any transient fields.
func (e *Engine) ValidateDesign(
	mission model.MissionDefinition,
	design model.SavedMissionDesign,
	gridCols, gridRows int,
) (model.SavedMissionDesign, []string, error) {
	var warnings []string

	cols := gridCols
	if cols <= 0 {
		cols = design.GridCols
	}
	if cols <= 0 {
		cols = mission.GridCols
	}
	if cols <= 0 {
		cols = defaultGridCols
	}
	clampedCols := clampInt(cols, minGridCols, maxGridCols)
	if clampedCols != cols {
		warnings = append(warnings, fmt.Sprintf("gridCols clamped from %d to %d", cols, clampedCols))
	}
	cols = clampedCols

	rows := gridRows
	if rows <= 0 {
		rows = design.GridRows
	}
	if rows <= 0 {
		rows = mission.GridRows
	}
	if rows <= 0 {
		rows = defaultGridRows
	}
	clampedRows := clampInt(rows, minGridRows, maxGridRows)
	if clampedRows != rows {
		warnings = append(warnings, fmt.Sprintf("gridRows clamped from %d to %d", rows, clampedRows))
	}
	rows = clampedRows

	if len(design.Nodes) == 0 {
		return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: design must include at least one node", ErrInvalidDesign)
	}
	if len(design.Nodes) > cols*rows {
		return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: node count %d exceeds %dx%d grid capacity", ErrInvalidDesign, len(design.Nodes), cols, rows)
	}

	allowedKinds := make(map[model.NodeKind]bool)
	for _, k := range mission.UnlockedKinds {
		allowedKinds[k] = true
	}
	starterKindCounts := make(map[model.NodeKind]int)
	lockedStarterMap := make(map[string]model.BlueprintNodeSpec)
	for _, n := range mission.StarterNodes {
		allowedKinds[n.Kind] = true
		starterKindCounts[n.Kind]++
		if n.Locked {
			lockedStarterMap[n.ID] = n
		}
	}
	blueprintKindCounts := make(map[model.NodeKind]int)
	for _, n := range mission.ReferenceBlueprint.Nodes {
		allowedKinds[n.Kind] = true
		blueprintKindCounts[n.Kind]++
	}
	if len(allowedKinds) == 0 {
		for _, k := range model.AllNodeKinds() {
			allowedKinds[k] = true
		}
	}

	type tileKey struct{ x, y int }
	seenIDs := make(map[string]model.BlueprintNodeSpec, len(design.Nodes))
	seenCells := make(map[tileKey]struct{}, len(design.Nodes))
	kindCounts := make(map[model.NodeKind]int)
	cleanNodes := make([]model.BlueprintNodeSpec, 0, len(design.Nodes))

	for _, entry := range design.Nodes {
		id := strings.TrimSpace(entry.ID)
		if id == "" || len(id) > maxNodeIDLen {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: invalid node id %q", ErrInvalidDesign, entry.ID)
		}
		if _, dup := seenIDs[id]; dup {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: duplicate node id %q", ErrInvalidDesign, id)
		}
		if !model.IsValidNodeKind(entry.Kind) || !allowedKinds[entry.Kind] {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: node kind %q is not allowed in mission %q", ErrInvalidDesign, entry.Kind, mission.ID)
		}
		if entry.GridX < 0 || entry.GridX >= cols || entry.GridY < 0 || entry.GridY >= rows {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: node %q position (%d,%d) out of %dx%d bounds", ErrInvalidDesign, id, entry.GridX, entry.GridY, cols, rows)
		}
		cell := tileKey{entry.GridX, entry.GridY}
		if _, occupied := seenCells[cell]; occupied {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: overlapping node at tile (%d,%d)", ErrInvalidDesign, entry.GridX, entry.GridY)
		}

		tier := entry.Tier
		if tier == 0 {
			tier = 1
		}
		if tier < 1 || tier > 3 {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: node %q tier %d must be 1..3", ErrInvalidDesign, id, entry.Tier)
		}
		if e.catalogEntry(entry.Kind).IsSource && tier != 1 {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: source node %q cannot be upgraded beyond tier 1", ErrInvalidDesign, id)
		}

		if entry.Locked {
			if _, isLockedStarter := lockedStarterMap[id]; !isLockedStarter {
				return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: node %q cannot be marked locked", ErrInvalidDesign, id)
			}
		}

		if len(entry.Label) > maxNodeLabelLen {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: node %q label exceeds %d characters", ErrInvalidDesign, id, maxNodeLabelLen)
		}

		cleanCfg, cfgWarnings, err := sanitizeNodeConfig(entry.Kind, id, entry.Config)
		if err != nil {
			return model.SavedMissionDesign{}, nil, err
		}
		warnings = append(warnings, cfgWarnings...)

		nextCount := kindCounts[entry.Kind] + 1
		maxAllowed := e.guideMaxCount(entry.Kind)
		if sc := starterKindCounts[entry.Kind]; sc > maxAllowed {
			maxAllowed = sc
		}
		if bc := blueprintKindCounts[entry.Kind]; bc > maxAllowed {
			maxAllowed = bc
		}
		if nextCount > maxAllowed {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: placement cap exceeded for %q (%d > max %d)", ErrInvalidDesign, entry.Kind, nextCount, maxAllowed)
		}
		kindCounts[entry.Kind] = nextCount

		spec := model.BlueprintNodeSpec{
			ID:     id,
			Kind:   entry.Kind,
			GridX:  entry.GridX,
			GridY:  entry.GridY,
			Tier:   tier,
			Locked: entry.Locked,
			Label:  entry.Label,
			Config: cleanCfg,
		}
		seenIDs[id] = spec
		seenCells[cell] = struct{}{}
		cleanNodes = append(cleanNodes, spec)
	}

	// Ensure every locked starter source node is preserved intact.
	for id, starter := range lockedStarterMap {
		match, exists := seenIDs[id]
		if !exists || match.Kind != starter.Kind || !match.Locked {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: locked starter node %q (%s) must be preserved", ErrInvalidDesign, id, starter.Kind)
		}
	}

	// Validate edges (reject self-loops & dangling nodes; deduplicate duplicates with warning).
	seenEdges := make(map[string]struct{}, len(design.Edges))
	cleanEdges := make([]model.BlueprintEdgeSpec, 0, len(design.Edges))
	for _, edge := range design.Edges {
		if edge.From == "" || edge.To == "" {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: edge endpoints cannot be empty", ErrInvalidDesign)
		}
		if edge.From == edge.To {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: self-loop edge on node %q is not allowed", ErrInvalidDesign, edge.From)
		}
		if _, ok := seenIDs[edge.From]; !ok {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: edge references unknown source node %q", ErrInvalidDesign, edge.From)
		}
		if _, ok := seenIDs[edge.To]; !ok {
			return model.SavedMissionDesign{}, nil, fmt.Errorf("%w: edge references unknown target node %q", ErrInvalidDesign, edge.To)
		}
		key := edge.From + "__" + edge.To
		if _, dup := seenEdges[key]; dup {
			warnings = append(warnings, fmt.Sprintf("duplicate edge %s -> %s removed", edge.From, edge.To))
			continue
		}
		seenEdges[key] = struct{}{}
		cleanEdges = append(cleanEdges, model.BlueprintEdgeSpec{From: edge.From, To: edge.To})
	}

	// Validate optional SandboxTraffic.
	var cleanSandboxTraffic *model.TrafficMix
	if design.SandboxTraffic != nil {
		validMix, err := validateTrafficMix(*design.SandboxTraffic)
		if err != nil {
			return model.SavedMissionDesign{}, nil, err
		}
		if mission.Act == model.ActSandbox {
			cleanSandboxTraffic = &validMix
		} else {
			warnings = append(warnings, "sandboxTraffic ignored for non-sandbox mission")
		}
	}

	stack := design.StackProfile
	if stack != "" && !model.IsValidStackProfile(stack) {
		warnings = append(warnings, fmt.Sprintf("unknown stackProfile %q reset to %q", stack, model.StackOnoraLightsail))
		stack = model.StackOnoraLightsail
	}

	clean := model.SavedMissionDesign{
		MissionID:      mission.ID,
		StackProfile:   stack,
		GridCols:       cols,
		GridRows:       rows,
		Nodes:          cleanNodes,
		Edges:          cleanEdges,
		SandboxTraffic: cleanSandboxTraffic,
		UpdatedAt:      design.UpdatedAt,
	}
	return clean, warnings, nil
}
