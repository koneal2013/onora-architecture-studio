// Package sim implements the authoritative Go simulation engine for Onora
// Architecture Studio: two-pass analytical steady-state traffic solver,
// reverse-BFS smart L7 router, 5 chaos fault types, manual & monitor healing,
// SPOF detection, DDIA 4-pillar grading, objective evaluation, unified debrief
// reporting, strict design validation, and thread-safe 25 Hz SSE sessions.
package sim

import (
	"errors"
	"fmt"
	"math"
	"sync/atomic"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

// Sentinel errors returned by Engine and SessionManager for clean HTTP mapping.
var (
	ErrSessionNotFound  = errors.New("simulation session not found")
	ErrMissionNotFound  = errors.New("mission not found")
	ErrInvalidDesign    = errors.New("invalid architecture design")
	ErrInvalidControl   = errors.New("invalid session control action")
	ErrInvalidChaosType = errors.New("invalid chaos event type")
	ErrNodeNotFound     = errors.New("node not found")
)

// Canonical simulation constants matching Flowy physics and architecture_spec.md.
const (
	maxHops          = 10
	maxHistoryPoints = 40

	defaultGridCols = 50
	defaultGridRows = 20
	minGridCols     = 14
	maxGridCols     = 120
	minGridRows     = 8
	maxGridRows     = 60

	sqlLSMWriteCapMult   = 1.35
	sqlLSMReadLatMult    = 1.15
	sqlLSMWriteLatMult   = 0.75
	sqlSyncWriteLatAddMs = 12.0

	shardLSMWriteCapMult        = 1.25
	shardLSMReadLatMult         = 1.15
	shardLSMWriteLatMult        = 0.80
	shardKeyRangeWriteCapMult   = 0.90
	shardKeyRangeReadLatDeltaMs = -3.0
)

var (
	tierCapacityMult = [4]float64{1.0, 1.0, 1.75, 2.6}
	tierCostMult     = [4]float64{1.0, 1.0, 1.6, 2.3}
	tierLatencyMult  = [4]float64{1.0, 1.0, 0.9, 0.8}

	packetPayloadKb = map[model.PacketKind]float64{
		model.PacketRead:         24,
		model.PacketWrite:        48,
		model.PacketStatic:       180,
		model.PacketFreightTruck: 4096,
		model.PacketChunk:        1024,
		model.PacketRealtime:     12,
		model.PacketCelebrity:    32,
		model.PacketPayment:      16,
		model.PacketAttack:       64,
	}

	allTrafficMixKinds = []model.PacketKind{
		model.PacketRead,
		model.PacketWrite,
		model.PacketStatic,
		model.PacketFreightTruck,
		model.PacketRealtime,
		model.PacketCelebrity,
		model.PacketPayment,
		model.PacketAttack,
	}
)

// fallbackCatalog provides Section 3.1 defaults if a test passes a partial Registry.
var fallbackCatalog = map[model.NodeKind]model.NodeCatalogEntry{
	model.NodeInternet:        {Kind: model.NodeInternet, Category: model.CategorySource, Name: "Members & Care Portal", ShortName: "CLIENTS", BaseCapacityQps: 9999, BaseLatencyMs: 0, CostPerHour: 0, MaxQueue: 500, IsSource: true},
	model.NodeCelebritySource: {Kind: model.NodeCelebritySource, Category: model.CategorySource, Name: "6 AM Moments Burst", ShortName: "BURST", BaseCapacityQps: 9999, BaseLatencyMs: 0, CostPerHour: 0, MaxQueue: 500, IsSource: true},
	model.NodeDNS:             {Kind: model.NodeDNS, Category: model.CategoryEdge, Name: "Clinic DNS", ShortName: "DNS", BaseCapacityQps: 2000, BaseLatencyMs: 8, CostPerHour: 2, MaxQueue: 250},
	model.NodeCDN:             {Kind: model.NodeCDN, Category: model.CategoryEdge, Name: "Edge CDN (SPA & PDFs)", ShortName: "CDN", BaseCapacityQps: 1800, BaseLatencyMs: 12, CostPerHour: 6, MaxQueue: 220},
	model.NodeGateway:         {Kind: model.NodeGateway, Category: model.CategoryEdge, Name: "Auth Gateway & PHI Shield", ShortName: "GW", BaseCapacityQps: 900, BaseLatencyMs: 10, CostPerHour: 8, MaxQueue: 180},
	model.NodeLoadBalancer:    {Kind: model.NodeLoadBalancer, Category: model.CategoryEdge, Name: "Reverse Proxy & LB", ShortName: "LB", BaseCapacityQps: 1000, BaseLatencyMs: 6, CostPerHour: 7, MaxQueue: 200},
	model.NodeAppServer:       {Kind: model.NodeAppServer, Category: model.CategoryCompute, Name: "Go API Service", ShortName: "GO-API", BaseCapacityQps: 140, BaseLatencyMs: 28, CostPerHour: 12, MaxQueue: 60},
	model.NodeWSGateway:       {Kind: model.NodeWSGateway, Category: model.CategoryCompute, Name: "Ask Onora SSE & Guardrails", ShortName: "AI-SSE", BaseCapacityQps: 450, BaseLatencyMs: 10, CostPerHour: 14, MaxQueue: 140},
	model.NodeChunker:         {Kind: model.NodeChunker, Category: model.CategoryCompute, Name: "Ingestion Splitter", ShortName: "SPLIT", BaseCapacityQps: 180, BaseLatencyMs: 20, CostPerHour: 14, MaxQueue: 80},
	model.NodeTranscoder:      {Kind: model.NodeTranscoder, Category: model.CategoryCompute, Name: "Vitality & Lab Worker", ShortName: "VITAL", BaseCapacityQps: 220, BaseLatencyMs: 35, CostPerHour: 18, MaxQueue: 110},
	model.NodeFanoutWorker:    {Kind: model.NodeFanoutWorker, Category: model.CategoryCompute, Name: "HITL & Moments Worker", ShortName: "HITL", BaseCapacityQps: 320, BaseLatencyMs: 18, CostPerHour: 16, MaxQueue: 140},
	model.NodeQueue:           {Kind: model.NodeQueue, Category: model.CategoryAsync, Name: "Durable Job Queue", ShortName: "QUEUE", BaseCapacityQps: 800, BaseLatencyMs: 8, CostPerHour: 9, MaxQueue: 400},
	model.NodeCache:           {Kind: model.NodeCache, Category: model.CategoryData, Name: "Valkey / Redis Cache", ShortName: "CACHE", BaseCapacityQps: 750, BaseLatencyMs: 4, CostPerHour: 11, MaxQueue: 180},
	model.NodeSQLDB:           {Kind: model.NodeSQLDB, Category: model.CategoryData, Name: "PostgreSQL 16 (RLS)", ShortName: "PG-16", BaseCapacityQps: 130, BaseLatencyMs: 32, CostPerHour: 18, MaxQueue: 55},
	model.NodeReadReplica:     {Kind: model.NodeReadReplica, Category: model.CategoryData, Name: "Postgres Read Replica", ShortName: "REPL", BaseCapacityQps: 260, BaseLatencyMs: 18, CostPerHour: 13, MaxQueue: 90},
	model.NodeShardRouter:     {Kind: model.NodeShardRouter, Category: model.CategoryData, Name: "Shard Proxy / Citus", ShortName: "ROUTE", BaseCapacityQps: 1200, BaseLatencyMs: 3, CostPerHour: 12, MaxQueue: 160},
	model.NodeShardedDB:       {Kind: model.NodeShardedDB, Category: model.CategoryData, Name: "Partitioned Telemetry DB", ShortName: "SHARD", BaseCapacityQps: 650, BaseLatencyMs: 14, CostPerHour: 26, MaxQueue: 180},
	model.NodeObjectStorage:   {Kind: model.NodeObjectStorage, Category: model.CategoryData, Name: "Object Store (PDFs & Labs)", ShortName: "BLOB", BaseCapacityQps: 900, BaseLatencyMs: 22, CostPerHour: 7, MaxQueue: 260},
	model.NodeMonitor:         {Kind: model.NodeMonitor, Category: model.CategoryReliability, Name: "Watchdog & Telemetry", ShortName: "WATCH", BaseCapacityQps: 500, BaseLatencyMs: 0, CostPerHour: 10, MaxQueue: 120},
}

var fallbackMaxCounts = map[model.NodeKind]int{
	model.NodeInternet:        2,
	model.NodeCelebritySource: 2,
	model.NodeDNS:             2,
	model.NodeCDN:             2,
	model.NodeGateway:         3,
	model.NodeLoadBalancer:    3,
	model.NodeAppServer:       8,
	model.NodeWSGateway:       4,
	model.NodeChunker:         4,
	model.NodeTranscoder:      4,
	model.NodeFanoutWorker:    4,
	model.NodeQueue:           4,
	model.NodeCache:           4,
	model.NodeSQLDB:           2,
	model.NodeReadReplica:     8,
	model.NodeShardRouter:     3,
	model.NodeShardedDB:       4,
	model.NodeObjectStorage:   3,
	model.NodeMonitor:         2,
}

// Registry provides the immutable curriculum metadata required by the engine.
type Registry struct {
	Catalog  map[model.NodeKind]model.NodeCatalogEntry
	Guides   map[model.NodeKind]model.NodeEducationEntry
	Stacks   map[model.StackProfileId]model.StackProfile
	Missions map[string]model.MissionDefinition
}

// Engine executes authoritative simulation math, validation, chaos, grading,
// objective checks, and debrief reporting. It is safe for concurrent read use
// once constructed.
type Engine struct {
	reg       Registry
	entitySeq atomic.Int64
}

// NewEngine constructs a simulation engine backed by the supplied curriculum registry.
func NewEngine(reg Registry) *Engine {
	return &Engine{reg: reg}
}

// Registry returns a shallow copy of the engine's registry references.
func (e *Engine) Registry() Registry {
	return e.reg
}

func (e *Engine) nextID(prefix string) string {
	n := e.entitySeq.Add(1)
	return fmt.Sprintf("%s-%d", prefix, n)
}

func (e *Engine) catalogEntry(kind model.NodeKind) model.NodeCatalogEntry {
	if e.reg.Catalog != nil {
		if entry, ok := e.reg.Catalog[kind]; ok {
			return entry
		}
	}
	if entry, ok := fallbackCatalog[kind]; ok {
		return entry
	}
	return model.NodeCatalogEntry{
		Kind:            kind,
		Name:            string(kind),
		ShortName:       string(kind),
		BaseCapacityQps: 100,
		BaseLatencyMs:   10,
		CostPerHour:     10,
		MaxQueue:        60,
	}
}

func (e *Engine) guideMaxCount(kind model.NodeKind) int {
	if e.reg.Guides != nil {
		if g, ok := e.reg.Guides[kind]; ok && g.MaxCount > 0 {
			return g.MaxCount
		}
	}
	if c, ok := fallbackMaxCounts[kind]; ok {
		return c
	}
	return 8
}

func (e *Engine) stackService(stack model.StackProfileId, kind model.NodeKind) (model.StackServiceMapping, bool) {
	if e.reg.Stacks == nil {
		return model.StackServiceMapping{}, false
	}
	profile, ok := e.reg.Stacks[stack]
	if !ok || profile.Services == nil {
		return model.StackServiceMapping{}, false
	}
	svc, ok := profile.Services[kind]
	return svc, ok
}

func clampFloat(v, minVal, maxVal float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return minVal
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func clampInt(v, minVal, maxVal int) int {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func clampTier(tier int) int {
	if tier < 1 {
		return 1
	}
	if tier > 3 {
		return 3
	}
	return tier
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}

// defaultNodeConfig returns canonical default operating modes per NodeKind.
func defaultNodeConfig(kind model.NodeKind) model.NodeConfig {
	switch kind {
	case model.NodeSQLDB:
		return model.NodeConfig{
			StorageEngine:   "b-tree",
			ReplicationMode: "async",
		}
	case model.NodeShardRouter:
		return model.NodeConfig{
			ShardRouterMode: "proxy-router",
		}
	case model.NodeShardedDB:
		return model.NodeConfig{
			StorageEngine:   "lsm-tree",
			ShardCount:      4,
			ReplicationMode: "async",
			ShardMode:       "consistent-hash",
		}
	case model.NodeCache:
		return model.NodeConfig{
			CacheStrategy: "cache-aside",
		}
	case model.NodeChunker:
		return model.NodeConfig{
			ChunkFactor: 4,
			ChunkMode:   "multipart-tus",
		}
	case model.NodeLoadBalancer:
		return model.NodeConfig{
			LBMode: "l7-application",
		}
	case model.NodeQueue:
		return model.NodeConfig{
			QueueMode: "task-queue",
		}
	case model.NodeGateway:
		return model.NodeConfig{
			GatewayMode: "token-bucket",
		}
	case model.NodeAppServer:
		return model.NodeConfig{
			ComputeMode: "containers",
		}
	default:
		return model.NodeConfig{}
	}
}

func mergeNodeConfig(kind model.NodeKind, override *model.NodeConfig) model.NodeConfig {
	cfg := defaultNodeConfig(kind)
	if override == nil {
		return cfg
	}
	if override.CacheStrategy != "" {
		cfg.CacheStrategy = override.CacheStrategy
	}
	if override.StorageEngine != "" {
		cfg.StorageEngine = override.StorageEngine
	}
	if override.RateLimitRps != 0 {
		cfg.RateLimitRps = override.RateLimitRps
	}
	if override.ShardCount != 0 {
		cfg.ShardCount = override.ShardCount
	}
	if override.ReplicationMode != "" {
		cfg.ReplicationMode = override.ReplicationMode
	}
	if override.ChunkFactor != 0 {
		cfg.ChunkFactor = override.ChunkFactor
	}
	if override.DBPoolSize != 0 {
		cfg.DBPoolSize = override.DBPoolSize
	}
	if override.LBMode != "" {
		cfg.LBMode = override.LBMode
	}
	if override.QueueMode != "" {
		cfg.QueueMode = override.QueueMode
	}
	if override.ShardMode != "" {
		cfg.ShardMode = override.ShardMode
	}
	if override.ShardRouterMode != "" {
		cfg.ShardRouterMode = override.ShardRouterMode
	}
	if override.GatewayMode != "" {
		cfg.GatewayMode = override.GatewayMode
	}
	if override.ComputeMode != "" {
		cfg.ComputeMode = override.ComputeMode
	}
	if override.ChunkMode != "" {
		cfg.ChunkMode = override.ChunkMode
	}
	return cfg
}

// dbPoolEffects implements architecture_spec.md Section 3.2 Go sql.DB / pgxpool physics.
func dbPoolEffects(kind model.NodeKind, poolSize int) (capMult float64, latAddMs float64) {
	if poolSize <= 0 {
		return 1.0, 0
	}
	switch kind {
	case model.NodeAppServer:
		pool := clampInt(poolSize, 1, 100)
		switch {
		case pool == 1:
			return 0.35, 60.0
		case pool <= 14:
			return 0.72 + (float64(pool)/15.0)*0.28, float64(15-pool) * 2.0
		case pool <= 50:
			if pool >= 20 && pool <= 40 {
				return 1.05, 0
			}
			return 1.0, 0
		default:
			over := float64(pool - 50)
			return math.Max(0.82, 1.0-over*0.003), over * 0.45
		}
	case model.NodeSQLDB, model.NodeReadReplica, model.NodeShardedDB:
		pool := clampInt(poolSize, 10, 500)
		switch {
		case pool < 30:
			return 0.75, 18.0
		case pool <= 200:
			if pool >= 80 && pool <= 160 {
				return 1.04, 0
			}
			return 1.0, 0
		default:
			return 0.95, float64(pool-200) * 0.08
		}
	default:
		return 1.0, 0
	}
}

// NodeHourlyCost is the SINGLE authoritative cost function used for live
// telemetry AND all 5 stack comparisons in BuildDebrief (zero cost drift).
func (e *Engine) NodeHourlyCost(node model.CityNode, stack model.StackProfileId) float64 {
	cat := e.catalogEntry(node.Kind)
	if cat.IsSource || cat.CostPerHour <= 0 {
		return 0
	}

	stackMult := 1.0
	if svc, ok := e.stackService(stack, node.Kind); ok && svc.CostMultiplier > 0 {
		stackMult = svc.CostMultiplier
	}

	shardMult := 1.0
	if node.Kind == model.NodeShardedDB && node.Config.ShardCount > 4 {
		shardMult = 1.0 + math.Min(0.6, float64(node.Config.ShardCount-4)*0.04)
	}

	variantCostMult := 1.0
	switch {
	case node.Kind == model.NodeLoadBalancer && node.Config.LBMode == "l4-network":
		variantCostMult = 0.9
	case node.Kind == model.NodeAppServer && node.Config.ComputeMode == "serverless":
		variantCostMult = 0.9
	case node.Kind == model.NodeShardRouter && node.Config.ShardRouterMode == "smart-client":
		variantCostMult = 0.85
	}

	tier := clampTier(node.Tier)
	return cat.CostPerHour * tierCostMult[tier] * stackMult * shardMult * variantCostMult
}

// NodeEffectiveCapacity computes a node's live capacity in req/s factoring tier,
// operating mode, shard count, dbPoolSize, gateway rate limit, and health status.
func (e *Engine) NodeEffectiveCapacity(node model.CityNode) float64 {
	cat := e.catalogEntry(node.Kind)
	if cat.IsSource {
		return cat.BaseCapacityQps
	}
	if node.Status == model.StatusDown {
		return 0
	}

	tier := clampTier(node.Tier)
	capQps := cat.BaseCapacityQps * tierCapacityMult[tier]

	switch {
	case node.Kind == model.NodeLoadBalancer && node.Config.LBMode == "l4-network":
		capQps *= 1.55
	case node.Kind == model.NodeQueue && node.Config.QueueMode == "event-log":
		capQps *= 1.30
	case node.Kind == model.NodeAppServer && node.Config.ComputeMode == "serverless":
		capQps *= 1.12
	case node.Kind == model.NodeChunker && node.Config.ChunkMode == "gop-video":
		capQps *= 1.20
	case node.Kind == model.NodeShardRouter && node.Config.ShardRouterMode == "smart-client":
		capQps *= 1.10
	}

	if node.Kind == model.NodeShardedDB && node.Config.ShardCount > 0 {
		shards := clampFloat(float64(node.Config.ShardCount), 2, 16)
		capQps *= 1.0 + (shards-4.0)*0.075
	}

	poolCapMult, _ := dbPoolEffects(node.Kind, node.Config.DBPoolSize)
	capQps *= poolCapMult

	if node.Kind == model.NodeGateway && node.Config.RateLimitRps > 0 {
		limit := math.Max(float64(node.Config.RateLimitRps), 200)
		capQps = math.Min(capQps, limit)
	}

	switch node.Status {
	case model.StatusDegraded:
		capQps *= 0.50
	case model.StatusRepairing:
		if node.Health >= 40 {
			capQps *= 0.45
		} else {
			capQps *= 0.20
		}
	}

	return math.Max(0, capQps)
}

// NodeEffectiveLatency computes a node's baseline hop latency in ms factoring
// tier, stack profile bonus, operating mode, and dbPoolSize contention.
func (e *Engine) NodeEffectiveLatency(node model.CityNode, stack model.StackProfileId) float64 {
	cat := e.catalogEntry(node.Kind)
	if cat.IsSource || node.Kind == model.NodeMonitor {
		return 0
	}

	bonus := 0.0
	if svc, ok := e.stackService(stack, node.Kind); ok {
		bonus = svc.LatencyBonusMs
	}

	tier := clampTier(node.Tier)
	raw := cat.BaseLatencyMs*tierLatencyMult[tier] + bonus

	switch {
	case node.Kind == model.NodeLoadBalancer && node.Config.LBMode == "l4-network":
		raw -= 3
	case node.Kind == model.NodeQueue && node.Config.QueueMode == "event-log":
		raw += 2
	case node.Kind == model.NodeGateway && node.Config.GatewayMode == "sliding-window":
		raw += 2
	case node.Kind == model.NodeShardRouter && node.Config.ShardRouterMode == "smart-client":
		raw -= 2
	}

	_, poolLatAdd := dbPoolEffects(node.Kind, node.Config.DBPoolSize)
	raw += poolLatAdd

	return math.Max(1, raw)
}

func (e *Engine) nodeMaxQueue(node model.CityNode) float64 {
	baseMax := float64(e.catalogEntry(node.Kind).MaxQueue)
	if node.Kind == model.NodeQueue && node.Config.QueueMode == "event-log" {
		return math.Round(baseMax * 1.4)
	}
	return baseMax
}

func getCacheHitRate(node model.CityNode, loadRatio float64) float64 {
	baseByTier := [4]float64{0.76, 0.76, 0.81, 0.85}
	hit := baseByTier[clampTier(node.Tier)]
	if node.Config.CacheStrategy == "read-through" {
		hit += 0.015
	}
	if node.Config.CacheStrategy == "write-through" {
		hit += 0.01
	}
	if loadRatio > 1.0 {
		hit -= math.Min(0.28, (loadRatio-1.0)*0.22)
	}
	return clampFloat(hit, 0.35, 0.90)
}

func getCdnHitRate(node model.CityNode, loadRatio float64) float64 {
	baseByTier := [4]float64{0.86, 0.86, 0.89, 0.92}
	hit := baseByTier[clampTier(node.Tier)]
	if loadRatio > 1.0 {
		hit -= math.Min(0.20, (loadRatio-1.0)*0.16)
	}
	return clampFloat(hit, 0.50, 0.94)
}

func getChunkFactor(node model.CityNode) int {
	if node.Config.ChunkFactor <= 0 {
		return 4
	}
	return clampInt(node.Config.ChunkFactor, 2, 6)
}

// EffectiveTrafficMix applies active chaos multipliers and surges to mission or sandbox traffic.
func (e *Engine) EffectiveTrafficMix(state model.SimulationState, mission model.MissionDefinition) model.TrafficMix {
	base := mission.Traffic
	if mission.Act == model.ActSandbox {
		base = state.SandboxTraffic
	}
	mix := model.TrafficMix{
		Read:         math.Max(0, base.Read),
		Write:        math.Max(0, base.Write),
		Static:       math.Max(0, base.Static),
		FreightTruck: math.Max(0, base.FreightTruck),
		Realtime:     math.Max(0, base.Realtime),
		Celebrity:    math.Max(0, base.Celebrity),
		Payment:      math.Max(0, base.Payment),
		Attack:       math.Max(0, base.Attack),
	}

	for _, chaos := range state.ActiveChaos {
		if chaos.RemainingSeconds <= 0 {
			continue
		}
		switch chaos.Type {
		case model.ChaosCelebritySpike:
			// Exact 2.2x multiplier matching "Morning Burst Spike (2.2x)".
			mix.Celebrity *= 2.2
			mix.Read *= 2.2
		case model.ChaosDDoSWave:
			mix.Attack += 180
		case model.ChaosFreightSurge:
			mix.FreightTruck += 70
		case model.ChaosNodeCrash, model.ChaosRegionBrownout:
			// Structural/health chaos — no direct traffic boost.
		}
	}
	return mix
}

func trafficMixValue(mix model.TrafficMix, kind model.PacketKind) float64 {
	switch kind {
	case model.PacketRead:
		return mix.Read
	case model.PacketWrite:
		return mix.Write
	case model.PacketStatic:
		return mix.Static
	case model.PacketFreightTruck:
		return mix.FreightTruck
	case model.PacketRealtime:
		return mix.Realtime
	case model.PacketCelebrity:
		return mix.Celebrity
	case model.PacketPayment:
		return mix.Payment
	case model.PacketAttack:
		return mix.Attack
	default:
		return 0
	}
}

func formatAvailabilityNines(availabilityPct float64) string {
	pct := clampFloat(availabilityPct, 0, 100)
	switch {
	case pct >= 99.99:
		return "99.99%"
	case pct >= 99.9:
		return "99.9%"
	case pct >= 99.5:
		return "99.5%"
	case pct >= 99.0:
		return "99.0%"
	default:
		return fmt.Sprintf("%.1f%%", pct)
	}
}

func createCityNode(e *Engine, spec model.BlueprintNodeSpec, stack model.StackProfileId) model.CityNode {
	tier := clampTier(spec.Tier)
	if e.catalogEntry(spec.Kind).IsSource {
		tier = 1
	}
	n := model.CityNode{
		ID:          spec.ID,
		Kind:        spec.Kind,
		GridX:       spec.GridX,
		GridY:       spec.GridY,
		Label:       spec.Label,
		Tier:        tier,
		Locked:      spec.Locked,
		Health:      100,
		Status:      model.StatusHealthy,
		LoadRatio:   0,
		AcceptRatio: 1,
		Config:      mergeNodeConfig(spec.Kind, spec.Config),
	}
	n.EffectiveCapQps = round1(e.NodeEffectiveCapacity(n))
	n.EffectiveLatMs = round1(e.NodeEffectiveLatency(n, stack))
	return n
}

func buildCityEdges(specs []model.BlueprintEdgeSpec, validIDs map[string]struct{}) []model.CityEdge {
	seen := make(map[string]struct{}, len(specs))
	edges := make([]model.CityEdge, 0, len(specs))
	for _, spec := range specs {
		if spec.From == "" || spec.To == "" || spec.From == spec.To {
			continue
		}
		if _, ok := validIDs[spec.From]; !ok {
			continue
		}
		if _, ok := validIDs[spec.To]; !ok {
			continue
		}
		key := spec.From + "__" + spec.To
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		edges = append(edges, model.CityEdge{
			ID:   "edge-" + key,
			From: spec.From,
			To:   spec.To,
		})
	}
	return edges
}

func inferConsistencyPosture(nodes []model.CityNode, activeFaults int, availabilityPct float64) model.ConsistencyPosture {
	if activeFaults > 0 || availabilityPct < 90 {
		return model.PostureDegraded
	}
	hasSQL := false
	hasSyncSQL := false
	hasEdgeOrEventual := false
	hasAPStore := false

	for _, n := range nodes {
		if n.Status == model.StatusDown {
			continue
		}
		switch n.Kind {
		case model.NodeSQLDB:
			hasSQL = true
			if n.Config.ReplicationMode == "sync" {
				hasSyncSQL = true
			}
		case model.NodeCache, model.NodeCDN, model.NodeShardedDB:
			hasEdgeOrEventual = true
			hasAPStore = true
		case model.NodeReadReplica, model.NodeQueue:
			hasEdgeOrEventual = true
		case model.NodeObjectStorage:
			hasAPStore = true
		}
	}

	if hasSyncSQL && hasEdgeOrEventual {
		return model.PostureHybrid
	}
	if hasSQL && hasEdgeOrEventual {
		return model.PostureHybrid
	}
	if hasSQL {
		return model.PostureCP
	}
	if hasAPStore {
		return model.PostureAP
	}
	return model.PostureDegraded
}

func (e *Engine) freshTelemetry(nodes []model.CityNode, stack model.StackProfileId) model.TelemetrySnapshot {
	cost := 0.0
	for _, n := range nodes {
		cost += e.NodeHourlyCost(n, stack)
	}
	return model.TelemetrySnapshot{
		AvailabilityPct:      100,
		AvailabilityNines:    "99.99%",
		DurabilityPct:        99.0,
		CostPerHour:          round2(cost),
		ReliabilityScore:     80,
		AvailabilityScore:    80,
		ScalabilityScore:     80,
		MaintainabilityScore: 80,
		OverallGrade:         model.GradeB,
		ConsistencyPosture:   inferConsistencyPosture(nodes, 0, 100),
		SpofNodes:            []string{},
		History:              []model.TelemetryPoint{},
	}
}

// BuildMissionState initializes a SimulationState for the given mission, stack,
// and optional blueprint override (falling back to starter or reference blueprint),
// and computes immediate steady-state telemetry.
func (e *Engine) BuildMissionState(
	mission model.MissionDefinition,
	stack model.StackProfileId,
	nodes []model.BlueprintNodeSpec,
	edges []model.BlueprintEdgeSpec,
	solutionMode bool,
) model.SimulationState {
	if !model.IsValidStackProfile(stack) {
		stack = model.StackOnoraLightsail
	}
	nodeSpecs := nodes
	edgeSpecs := edges
	if len(nodeSpecs) == 0 {
		if solutionMode && len(mission.ReferenceBlueprint.Nodes) > 0 {
			nodeSpecs = mission.ReferenceBlueprint.Nodes
			edgeSpecs = mission.ReferenceBlueprint.Edges
		} else {
			nodeSpecs = mission.StarterNodes
			edgeSpecs = mission.StarterEdges
		}
	}

	cityNodes := make([]model.CityNode, 0, len(nodeSpecs))
	validIDs := make(map[string]struct{}, len(nodeSpecs))
	for _, spec := range nodeSpecs {
		if spec.ID == "" {
			continue
		}
		if _, dup := validIDs[spec.ID]; dup {
			continue
		}
		validIDs[spec.ID] = struct{}{}
		cityNodes = append(cityNodes, createCityNode(e, spec, stack))
	}
	cityEdges := buildCityEdges(edgeSpecs, validIDs)

	cols := mission.GridCols
	if cols <= 0 {
		cols = defaultGridCols
	}
	rows := mission.GridRows
	if rows <= 0 {
		rows = defaultGridRows
	}

	state := model.SimulationState{
		MissionID:      mission.ID,
		StackProfile:   stack,
		GridCols:       clampInt(cols, minGridCols, maxGridCols),
		GridRows:       clampInt(rows, minGridRows, maxGridRows),
		Nodes:          cityNodes,
		Edges:          cityEdges,
		Telemetry:      e.freshTelemetry(cityNodes, stack),
		ActiveChaos:    []model.ActiveChaosEvent{},
		Running:        true,
		Speed:          1,
		SolutionMode:   solutionMode,
		SandboxTraffic: mission.Traffic,
	}

	e.RecalculateLiveMetrics(&state, mission)
	return state
}

// Evaluate performs a stateless steady-state flow solve, objective evaluation,
// SPOF analysis, DDIA grading, and full DebriefReport generation.
func (e *Engine) Evaluate(req model.EvaluateRequest) (model.EvaluateResponse, error) {
	mission, ok := e.reg.Missions[req.MissionID]
	if !ok {
		return model.EvaluateResponse{}, fmt.Errorf("%w: %q", ErrMissionNotFound, req.MissionID)
	}

	stack := req.StackProfile
	if stack == "" {
		stack = model.StackOnoraLightsail
	}
	if !model.IsValidStackProfile(stack) {
		return model.EvaluateResponse{}, fmt.Errorf("%w: unknown stack profile %q", ErrInvalidDesign, stack)
	}

	var warnings []string
	nodeSpecs := req.Nodes
	edgeSpecs := req.Edges
	if len(nodeSpecs) > 0 {
		cols := mission.GridCols
		if cols <= 0 {
			cols = defaultGridCols
		}
		rows := mission.GridRows
		if rows <= 0 {
			rows = defaultGridRows
		}
		// Allow designs built on larger user-resized boards up to maxGridCols/maxGridRows.
		for _, n := range nodeSpecs {
			if n.GridX >= cols {
				cols = clampInt(n.GridX+1, minGridCols, maxGridCols)
			}
			if n.GridY >= rows {
				rows = clampInt(n.GridY+1, minGridRows, maxGridRows)
			}
		}
		clean, w, err := e.ValidateDesign(mission, model.SavedMissionDesign{
			MissionID:      mission.ID,
			StackProfile:   stack,
			GridCols:       cols,
			GridRows:       rows,
			Nodes:          nodeSpecs,
			Edges:          edgeSpecs,
			SandboxTraffic: req.SandboxTraffic,
		}, cols, rows)
		if err != nil {
			return model.EvaluateResponse{}, err
		}
		nodeSpecs = clean.Nodes
		edgeSpecs = clean.Edges
		warnings = w
	}

	state := e.BuildMissionState(mission, stack, nodeSpecs, edgeSpecs, false)
	if req.SandboxTraffic != nil {
		state.SandboxTraffic = *req.SandboxTraffic
	}
	state.ChaosSurvivedCount = req.ChaosSurvivedCount
	if len(req.ActiveChaos) > 0 {
		state.ActiveChaos = cloneActiveChaos(req.ActiveChaos)
		// Apply any target node crash or brownout edge severance represented in activeChaos.
		for _, ev := range state.ActiveChaos {
			if ev.RemainingSeconds <= 0 {
				continue
			}
			if ev.Type == model.ChaosNodeCrash && ev.TargetNodeID != "" {
				for i := range state.Nodes {
					if state.Nodes[i].ID == ev.TargetNodeID {
						state.Nodes[i].Status = model.StatusDown
						state.Nodes[i].Health = 0
					}
				}
			}
			if ev.Type == model.ChaosRegionBrownout {
				if len(ev.SeveredEdgeIDs) > 0 {
					severSet := make(map[string]struct{}, len(ev.SeveredEdgeIDs))
					for _, id := range ev.SeveredEdgeIDs {
						severSet[id] = struct{}{}
					}
					for i := range state.Edges {
						if _, match := severSet[state.Edges[i].ID]; match {
							state.Edges[i].Severed = true
						}
					}
				}
				if ev.TargetNodeID != "" {
					for i := range state.Nodes {
						if state.Nodes[i].ID == ev.TargetNodeID {
							state.Nodes[i].Health = 45
							state.Nodes[i].Status = model.StatusStressed
						}
					}
				}
			}
		}
	}

	e.RecalculateLiveMetrics(&state, mission)
	objectives := e.EvaluateObjectives(state, mission)
	debrief := e.BuildDebrief(state, mission)

	return model.EvaluateResponse{
		State:      state,
		Objectives: objectives,
		Debrief:    debrief,
		Warnings:   warnings,
	}, nil
}

// cloneSimulationState returns a deep copy safe to serialize or broadcast across goroutines.
func cloneSimulationState(src model.SimulationState) model.SimulationState {
	out := src

	out.Nodes = make([]model.CityNode, len(src.Nodes))
	copy(out.Nodes, src.Nodes)

	out.Edges = make([]model.CityEdge, len(src.Edges))
	for i, edge := range src.Edges {
		edgeCopy := edge
		if len(edge.PacketBreakdown) > 0 {
			bd := make(map[model.PacketKind]float64, len(edge.PacketBreakdown))
			for k, v := range edge.PacketBreakdown {
				bd[k] = v
			}
			edgeCopy.PacketBreakdown = bd
		} else {
			edgeCopy.PacketBreakdown = nil
		}
		out.Edges[i] = edgeCopy
	}

	out.ActiveChaos = cloneActiveChaos(src.ActiveChaos)

	out.Telemetry.SpofNodes = make([]string, len(src.Telemetry.SpofNodes))
	copy(out.Telemetry.SpofNodes, src.Telemetry.SpofNodes)

	out.Telemetry.History = make([]model.TelemetryPoint, len(src.Telemetry.History))
	copy(out.Telemetry.History, src.Telemetry.History)

	return out
}

func cloneActiveChaos(src []model.ActiveChaosEvent) []model.ActiveChaosEvent {
	out := make([]model.ActiveChaosEvent, len(src))
	for i, c := range src {
		copyEv := c
		if len(c.SeveredEdgeIDs) > 0 {
			copyEv.SeveredEdgeIDs = make([]string, len(c.SeveredEdgeIDs))
			copy(copyEv.SeveredEdgeIDs, c.SeveredEdgeIDs)
		}
		out[i] = copyEv
	}
	return out
}
