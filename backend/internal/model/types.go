// Package model defines the authoritative JSON-serializable domain, simulation,
// curriculum, IaC codegen, Scale Lab, and HTTP/SSE API contracts for Onora
// Architecture Studio.
//
// LOCKED CONTRACT: Mirrors frontend/src/types/game.ts 1-to-1.
package model

// ============================================================================
// Core Enumerations
// ============================================================================

type ThemeMode string

const (
	ThemeLight ThemeMode = "light"
	ThemeDark  ThemeMode = "dark"
)

type StackProfileId string

const (
	StackOnoraLightsail StackProfileId = "onora-lightsail"
	StackGoReactStd     StackProfileId = "go-react-std"
	StackAWS            StackProfileId = "aws"
	StackGCP            StackProfileId = "gcp"
	StackK8sOSS         StackProfileId = "k8s-oss"
)

func AllStackProfileIDs() []StackProfileId {
	return []StackProfileId{
		StackOnoraLightsail,
		StackGoReactStd,
		StackAWS,
		StackGCP,
		StackK8sOSS,
	}
}

func IsValidStackProfile(id StackProfileId) bool {
	for _, candidate := range AllStackProfileIDs() {
		if candidate == id {
			return true
		}
	}
	return false
}

type NodeCategory string

const (
	CategorySource      NodeCategory = "source"
	CategoryEdge        NodeCategory = "edge"
	CategoryCompute     NodeCategory = "compute"
	CategoryAsync       NodeCategory = "async"
	CategoryData        NodeCategory = "data"
	CategoryReliability NodeCategory = "reliability"
)

// NodeKind identifies the 19 canonical architecture building blocks.
type NodeKind string

const (
	NodeInternet        NodeKind = "internet"
	NodeCelebritySource NodeKind = "celebrity_source"
	NodeDNS             NodeKind = "dns"
	NodeCDN             NodeKind = "cdn"
	NodeGateway         NodeKind = "gateway"
	NodeLoadBalancer    NodeKind = "load_balancer"
	NodeAppServer       NodeKind = "app_server"
	NodeWSGateway       NodeKind = "ws_gateway"
	NodeChunker         NodeKind = "chunker"
	NodeTranscoder      NodeKind = "transcoder"
	NodeFanoutWorker    NodeKind = "fanout_worker"
	NodeQueue           NodeKind = "queue"
	NodeCache           NodeKind = "cache"
	NodeSQLDB           NodeKind = "sql_db"
	NodeReadReplica     NodeKind = "read_replica"
	NodeShardRouter     NodeKind = "shard_router"
	NodeShardedDB       NodeKind = "sharded_db"
	NodeObjectStorage   NodeKind = "object_storage"
	NodeMonitor         NodeKind = "monitor"
)

func AllNodeKinds() []NodeKind {
	return []NodeKind{
		NodeInternet,
		NodeCelebritySource,
		NodeDNS,
		NodeCDN,
		NodeGateway,
		NodeLoadBalancer,
		NodeAppServer,
		NodeWSGateway,
		NodeChunker,
		NodeTranscoder,
		NodeFanoutWorker,
		NodeQueue,
		NodeCache,
		NodeSQLDB,
		NodeReadReplica,
		NodeShardRouter,
		NodeShardedDB,
		NodeObjectStorage,
		NodeMonitor,
	}
}

func IsValidNodeKind(kind NodeKind) bool {
	for _, k := range AllNodeKinds() {
		if k == kind {
			return true
		}
	}
	return false
}

// PacketKind identifies the 9 canonical Onora traffic classes.
type PacketKind string

const (
	PacketRead         PacketKind = "read"
	PacketWrite        PacketKind = "write"
	PacketStatic       PacketKind = "static"
	PacketFreightTruck PacketKind = "freight_truck"
	PacketChunk        PacketKind = "chunk"
	PacketRealtime     PacketKind = "realtime"
	PacketCelebrity    PacketKind = "celebrity"
	PacketPayment      PacketKind = "payment"
	PacketAttack       PacketKind = "attack"
)

func AllPacketKinds() []PacketKind {
	return []PacketKind{
		PacketRead,
		PacketWrite,
		PacketStatic,
		PacketFreightTruck,
		PacketChunk,
		PacketRealtime,
		PacketCelebrity,
		PacketPayment,
		PacketAttack,
	}
}

func IsValidPacketKind(kind PacketKind) bool {
	for _, k := range AllPacketKinds() {
		if k == kind {
			return true
		}
	}
	return false
}

type NodeHealthStatus string

const (
	StatusHealthy   NodeHealthStatus = "healthy"
	StatusStressed  NodeHealthStatus = "stressed"
	StatusDegraded  NodeHealthStatus = "degraded"
	StatusDown      NodeHealthStatus = "down"
	StatusRepairing NodeHealthStatus = "repairing"
)

type ConsistencyPosture string

const (
	PostureCP       ConsistencyPosture = "CP (Strong ACID)"
	PostureAP       ConsistencyPosture = "AP (Eventual)"
	PostureHybrid   ConsistencyPosture = "Hybrid (ACID + Edge)"
	PostureDegraded ConsistencyPosture = "Degraded"
)

type OverallGrade string

const (
	GradeS OverallGrade = "S"
	GradeA OverallGrade = "A"
	GradeB OverallGrade = "B"
	GradeC OverallGrade = "C"
	GradeD OverallGrade = "D"
	GradeF OverallGrade = "F"
)

type MissionAct string

const (
	ActFoundations MissionAct = "foundations"
	ActScale       MissionAct = "scale"
	ActOnoraBosses MissionAct = "onora-bosses"
	ActSandbox     MissionAct = "sandbox"
)

type DifficultyTier string

const (
	TierBeginner DifficultyTier = "Beginner"
	TierMidLevel DifficultyTier = "Mid-Level"
	TierSenior   DifficultyTier = "Senior"
	TierStaff    DifficultyTier = "Staff"
)

type ChaosEventType string

const (
	ChaosNodeCrash      ChaosEventType = "node_crash"
	ChaosCelebritySpike ChaosEventType = "celebrity_spike"
	ChaosDDoSWave       ChaosEventType = "ddos_wave"
	ChaosFreightSurge   ChaosEventType = "freight_surge"
	ChaosRegionBrownout ChaosEventType = "region_brownout"
)

func IsValidChaosEventType(t ChaosEventType) bool {
	switch t {
	case ChaosNodeCrash, ChaosCelebritySpike, ChaosDDoSWave, ChaosFreightSurge, ChaosRegionBrownout:
		return true
	default:
		return false
	}
}

type SimEventKind string

const (
	EventSplit           SimEventKind = "split"
	EventDrop            SimEventKind = "drop"
	EventBlock           SimEventKind = "block"
	EventRepair          SimEventKind = "repair"
	EventFault           SimEventKind = "fault"
	EventCacheHit        SimEventKind = "cache_hit"
	EventComplete        SimEventKind = "complete"
	EventMissionComplete SimEventKind = "mission_complete"
	EventChaosStarted    SimEventKind = "chaos_started"
)

type IacStackId string

const (
	IacGoService   IacStackId = "go-service"
	IacReactClient IacStackId = "react-client"
	IacDockerCaddy IacStackId = "docker-caddy"
	IacTerraform   IacStackId = "terraform"
	IacKubernetes  IacStackId = "kubernetes"
)

func AllIacStackIDs() []IacStackId {
	return []IacStackId{
		IacGoService,
		IacReactClient,
		IacDockerCaddy,
		IacTerraform,
		IacKubernetes,
	}
}

func IsValidIacStack(id IacStackId) bool {
	for _, s := range AllIacStackIDs() {
		if s == id {
			return true
		}
	}
	return false
}

type CodeLanguage string

const (
	LangGo         CodeLanguage = "go"
	LangTypeScript CodeLanguage = "typescript"
	LangYAML       CodeLanguage = "yaml"
	LangHCL        CodeLanguage = "hcl"
	LangCaddy      CodeLanguage = "caddy"
	LangJSON       CodeLanguage = "json"
)

type ScaleWorkloadProfile string

const (
	ScaleMixedClinic ScaleWorkloadProfile = "mixed-clinic"
	ScalePortalAPI   ScaleWorkloadProfile = "portal-api"
)

type ScaleFeedbackTone string

const (
	ToneInfo   ScaleFeedbackTone = "info"
	ToneOK     ScaleFeedbackTone = "ok"
	ToneWarn   ScaleFeedbackTone = "warn"
	ToneDanger ScaleFeedbackTone = "danger"
)

type InterviewPracticeSkill string

const (
	SkillRequirements     InterviewPracticeSkill = "requirements"
	SkillAPI              InterviewPracticeSkill = "api"
	SkillSchemaIndex      InterviewPracticeSkill = "schema-index"
	SkillStorageMath      InterviewPracticeSkill = "storage-math"
	SkillRetryIdempotency InterviewPracticeSkill = "retry-idempotency"
	SkillAccessPrivacy    InterviewPracticeSkill = "access-privacy"
	SkillObservability    InterviewPracticeSkill = "observability"
	SkillFailureRecovery  InterviewPracticeSkill = "failure-recovery"
	SkillStaffDecision    InterviewPracticeSkill = "staff-decision"
)

type ControlAction string

const (
	ControlPlay          ControlAction = "play"
	ControlPause         ControlAction = "pause"
	ControlSetSpeed      ControlAction = "set_speed"
	ControlReset         ControlAction = "reset"
	ControlLoadSolution  ControlAction = "load_solution"
	ControlSetTraffic    ControlAction = "set_traffic"
	ControlSetStack      ControlAction = "set_stack"
	ControlSwitchMission ControlAction = "switch_mission"
)

func ScoredMissionIDs() []string {
	return []string{
		"L1", "L2", "L3", "L4", "L5",
		"L6", "L7", "L8", "L9",
		"boss-wearables", "boss-moments", "boss-ask-onora", "boss-concierge", "boss-national",
	}
}

// ============================================================================
// Node Configuration, Catalog & Stack Profiles
// ============================================================================

// NodeConfig holds per-node operating modes and exposed numeric knobs.
type NodeConfig struct {
	CacheStrategy   string `json:"cacheStrategy,omitempty"`   // cache-aside | write-through | read-through
	StorageEngine   string `json:"storageEngine,omitempty"`   // b-tree | lsm-tree
	RateLimitRps    int    `json:"rateLimitRps,omitempty"`    // gateway: 200..2000
	ShardCount      int    `json:"shardCount,omitempty"`      // sharded_db: 2..16
	ReplicationMode string `json:"replicationMode,omitempty"` // async | sync
	ChunkFactor     int    `json:"chunkFactor,omitempty"`     // chunker: 2..6
	DBPoolSize      int    `json:"dbPoolSize,omitempty"`      // app_server (1..100), sql/replica/shard (10..500)
	LBMode          string `json:"lbMode,omitempty"`          // l7-application | l4-network
	QueueMode       string `json:"queueMode,omitempty"`       // task-queue | event-log
	ShardMode       string `json:"shardMode,omitempty"`       // consistent-hash | key-range
	ShardRouterMode string `json:"shardRouterMode,omitempty"` // proxy-router | smart-client
	GatewayMode     string `json:"gatewayMode,omitempty"`     // token-bucket | sliding-window
	ComputeMode     string `json:"computeMode,omitempty"`     // containers | serverless
	ChunkMode       string `json:"chunkMode,omitempty"`       // multipart-tus | gop-video
}

type NumericKnobSpec struct {
	Field        string `json:"field"` // rateLimitRps | shardCount | chunkFactor | dbPoolSize
	Label        string `json:"label"`
	Unit         string `json:"unit"`
	Min          int    `json:"min"`
	Max          int    `json:"max"`
	Step         int    `json:"step"`
	DefaultValue int    `json:"defaultValue"`
	Help         string `json:"help"`
}

type NodeVariantOption struct {
	Value     string   `json:"value"`
	Label     string   `json:"label"`
	ShortTag  string   `json:"shortTag"`
	Summary   string   `json:"summary"`
	Pros      []string `json:"pros"`
	Cons      []string `json:"cons"`
	BestFor   string   `json:"bestFor"`
	SimEffect string   `json:"simEffect"`
}

type NodeEducationEntry struct {
	Kind                   NodeKind            `json:"kind"`
	Headline               string              `json:"headline"`
	WhatIsIt               string              `json:"whatIsIt"`
	WhenToUse              string              `json:"whenToUse"`
	ScalingRule            string              `json:"scalingRule"`
	MaxCount               int                 `json:"maxCount"`
	SweetSpot              string              `json:"sweetSpot"`
	CapTitle               string              `json:"capTitle"`
	CapReason              string              `json:"capReason"`
	RecommendedAlternative string              `json:"recommendedAlternative"`
	ConfigField            string              `json:"configField,omitempty"`
	VariantGroupLabel      string              `json:"variantGroupLabel,omitempty"`
	DefaultVariant         string              `json:"defaultVariant,omitempty"`
	Variants               []NodeVariantOption `json:"variants,omitempty"`
	NumericKnobs           []NumericKnobSpec   `json:"numericKnobs,omitempty"`
}

type NodeCatalogEntry struct {
	Kind              NodeKind     `json:"kind"`
	Category          NodeCategory `json:"category"`
	Name              string       `json:"name"`
	ShortName         string       `json:"shortName"`
	AccentToken       string       `json:"accentToken"` // Onora semantic/provider CSS token name
	HeightUnits       int          `json:"heightUnits"`
	BaseCapacityQps   float64      `json:"baseCapacityQps"`
	BaseLatencyMs     float64      `json:"baseLatencyMs"`
	CostPerHour       float64      `json:"costPerHour"`
	MaxQueue          int          `json:"maxQueue"`
	Description       string       `json:"description"`
	DDIAConcept       string       `json:"ddiaConcept"`
	OnoraAnchor       string       `json:"onoraAnchor"`
	Handles           []PacketKind `json:"handles"`
	TypicalDownstream []NodeKind   `json:"typicalDownstream"`
	IsSource          bool         `json:"isSource,omitempty"`
}

type StackServiceMapping struct {
	ServiceName    string  `json:"serviceName"`
	ShortLabel     string  `json:"shortLabel"`
	Tagline        string  `json:"tagline"`
	CostMultiplier float64 `json:"costMultiplier"`
	LatencyBonusMs float64 `json:"latencyBonusMs"`
	StaffNote      string  `json:"staffNote"`
}

type StackProfile struct {
	ID         StackProfileId                   `json:"id"`
	Name       string                           `json:"name"`
	ShortName  string                           `json:"shortName"`
	BadgeToken string                           `json:"badgeToken"`
	Philosophy string                           `json:"philosophy"`
	Strengths  []string                         `json:"strengths"`
	Caveat     string                           `json:"caveat"`
	Services   map[NodeKind]StackServiceMapping `json:"services"`
}

type PacketSpecMeta struct {
	Kind        PacketKind `json:"kind"`
	Label       string     `json:"label"`
	ShortLabel  string     `json:"shortLabel"`
	Description string     `json:"description"`
	Speed       float64    `json:"speed"`
	PayloadKb   int        `json:"payloadKb"`
	CargoBlocks int        `json:"cargoBlocks"`
	ColorToken  string     `json:"colorToken"`
}

// ============================================================================
// Graph Topology & Live Simulation State
// ============================================================================

type CityNode struct {
	ID              string           `json:"id"`
	Kind            NodeKind         `json:"kind"`
	GridX           int              `json:"gridX"`
	GridY           int              `json:"gridY"`
	Label           string           `json:"label,omitempty"`
	Tier            int              `json:"tier"` // 1, 2, or 3
	Locked          bool             `json:"locked,omitempty"`
	Health          float64          `json:"health"` // 0 - 100
	Status          NodeHealthStatus `json:"status"`
	LoadRatio       float64          `json:"loadRatio"`       // 0 - 2.0
	AcceptRatio     float64          `json:"acceptRatio"`     // 0 - 1.0 (from Pass 1 solver)
	OfferedQps      float64          `json:"offeredQps"`      // unweighted incoming QPS
	EffectiveCapQps float64          `json:"effectiveCapQps"` // current effective capacity
	EffectiveLatMs  float64          `json:"effectiveLatMs"`  // current effective hop latency
	QueueDepth      float64          `json:"queueDepth"`
	ProcessedCount  int64            `json:"processedCount"`
	DroppedCount    int64            `json:"droppedCount"`
	BlockedCount    int64            `json:"blockedCount"`
	CacheHits       int64            `json:"cacheHits"`
	CacheMisses     int64            `json:"cacheMisses"`
	ChunksCreated   int64            `json:"chunksCreated"`
	RepairProgress  float64          `json:"repairProgress"` // 0 - 1
	PulseIntensity  float64          `json:"pulseIntensity"` // 0 - 1
	Config          NodeConfig       `json:"config"`
}

type CityEdge struct {
	ID                 string                 `json:"id"`
	From               string                 `json:"from"`
	To                 string                 `json:"to"`
	Utilization        float64                `json:"utilization"` // 0 - 1+
	EdgeQps            float64                `json:"edgeQps"`     // live flow QPS along this edge
	ActivePackets      int                    `json:"activePackets"`
	Severed            bool                   `json:"severed,omitempty"`
	DominantPacketKind PacketKind             `json:"dominantPacketKind,omitempty"`
	PacketBreakdown    map[PacketKind]float64 `json:"packetBreakdown,omitempty"`
}

type SimEvent struct {
	ID          string       `json:"id"`
	Kind        SimEventKind `json:"kind"`
	NodeID      string       `json:"nodeId,omitempty"`
	GridX       int          `json:"gridX"`
	GridY       int          `json:"gridY"`
	Label       string       `json:"label,omitempty"`
	Detail      string       `json:"detail,omitempty"`
	TimestampMs int64        `json:"timestampMs"`
}

type TrafficMix struct {
	Read         float64 `json:"read"`
	Write        float64 `json:"write"`
	Static       float64 `json:"static"`
	FreightTruck float64 `json:"freight_truck"`
	Realtime     float64 `json:"realtime"`
	Celebrity    float64 `json:"celebrity"`
	Payment      float64 `json:"payment"`
	Attack       float64 `json:"attack"`
}

type ActiveChaosEvent struct {
	ID               string         `json:"id"`
	Type             ChaosEventType `json:"type"`
	Title            string         `json:"title"`
	Description      string         `json:"description"`
	RemainingSeconds float64        `json:"remainingSeconds"`
	DurationSeconds  float64        `json:"durationSeconds"`
	TargetNodeID     string         `json:"targetNodeId,omitempty"`
	SeveredEdgeIDs   []string       `json:"severedEdgeIds,omitempty"`
}

type TelemetryPoint struct {
	TimeSec      float64 `json:"timeSec"`
	Qps          float64 `json:"qps"`
	P99Ms        float64 `json:"p99Ms"`
	Availability float64 `json:"availability"`
	ErrorRate    float64 `json:"errorRate"`
}

type TelemetrySnapshot struct {
	ElapsedSec           float64            `json:"elapsedSec"`
	IncomingQps          float64            `json:"incomingQps"`
	DeliveredQps         float64            `json:"deliveredQps"`
	DroppedQps           float64            `json:"droppedQps"`
	BlockedAttackQps     float64            `json:"blockedAttackQps"`
	LeakedAttackQps      float64            `json:"leakedAttackQps"`
	P50LatencyMs         float64            `json:"p50LatencyMs"`
	P99LatencyMs         float64            `json:"p99LatencyMs"`
	ErrorRatePct         float64            `json:"errorRatePct"`
	AvailabilityPct      float64            `json:"availabilityPct"`
	AvailabilityNines    string             `json:"availabilityNines"`
	CacheHitRatePct      float64            `json:"cacheHitRatePct"`
	CdnOffloadPct        float64            `json:"cdnOffloadPct"`
	ChunkedFreightPct    float64            `json:"chunkedFreightPct"`
	ReplicationLagMs     float64            `json:"replicationLagMs"`
	DurabilityPct        float64            `json:"durabilityPct"`
	ThroughputMbps       float64            `json:"throughputMbps"`
	CostPerHour          float64            `json:"costPerHour"`
	ReliabilityScore     float64            `json:"reliabilityScore"`
	AvailabilityScore    float64            `json:"availabilityScore"`
	ScalabilityScore     float64            `json:"scalabilityScore"`
	MaintainabilityScore float64            `json:"maintainabilityScore"`
	OverallGrade         OverallGrade       `json:"overallGrade"`
	ConsistencyPosture   ConsistencyPosture `json:"consistencyPosture"`
	SpofNodes            []string           `json:"spofNodes"`
	ActiveFaults         int                `json:"activeFaults"`
	RepairedCount        int                `json:"repairedCount"`
	TotalCompleted       int64              `json:"totalCompleted"`
	TotalDropped         int64              `json:"totalDropped"`
	TotalPaymentsDropped int64              `json:"totalPaymentsDropped"`
	TotalAttacksLeaked   int64              `json:"totalAttacksLeaked"`
	TotalTrucksChunked   int64              `json:"totalTrucksChunked"`
	TotalTrucksJammed    int64              `json:"totalTrucksJammed"`
	BottleneckNodeID     string             `json:"bottleneckNodeId,omitempty"`
	History              []TelemetryPoint   `json:"history"`
}

// ============================================================================
// Declarative Mission Objectives & Curriculum Models
// ============================================================================

type ObjectiveRuleKind string

const (
	RuleAvailabilityMin     ObjectiveRuleKind = "availability_min"
	RuleP99Max              ObjectiveRuleKind = "p99_max"
	RuleCostMax             ObjectiveRuleKind = "cost_max"
	RuleCacheHitMin         ObjectiveRuleKind = "cache_hit_min"
	RuleCdnOffloadMin       ObjectiveRuleKind = "cdn_offload_min"
	RuleChunkedFreightMin   ObjectiveRuleKind = "chunked_freight_min"
	RuleBlockedAttackPctMin ObjectiveRuleKind = "blocked_attack_pct_min"
	RuleLeakedAttackMax     ObjectiveRuleKind = "leaked_attack_max"
	RuleDurabilityMin       ObjectiveRuleKind = "durability_min"
	RuleGradeIn             ObjectiveRuleKind = "grade_in"
	RulePillarsMin          ObjectiveRuleKind = "pillars_min"
	RuleChaosSurvivedMin    ObjectiveRuleKind = "chaos_survived_min"
	RuleSpofMax             ObjectiveRuleKind = "spof_max"
	RuleNodeCountMin        ObjectiveRuleKind = "node_count_min"
	RuleAllKindsPresent     ObjectiveRuleKind = "all_kinds_present"
	RulePathSequence        ObjectiveRuleKind = "path_sequence"
	RuleEdgeFanoutMin       ObjectiveRuleKind = "edge_fanout_min"
	RuleEdgeFromAnyTo       ObjectiveRuleKind = "edge_from_any_to"
	RuleEdgeFromToAny       ObjectiveRuleKind = "edge_from_to_any"
	RuleWiredTargetCountMin ObjectiveRuleKind = "wired_target_count_min"
	RuleCompoundAll         ObjectiveRuleKind = "compound_all"
)

type ObjectiveRule struct {
	Kind           ObjectiveRuleKind `json:"kind"`
	Threshold      float64           `json:"threshold,omitempty"`
	MinCount       int               `json:"minCount,omitempty"`
	NodeKind       NodeKind          `json:"nodeKind,omitempty"`
	FromKind       NodeKind          `json:"fromKind,omitempty"`
	ToKind         NodeKind          `json:"toKind,omitempty"`
	FromAny        []NodeKind        `json:"fromAny,omitempty"`
	ToAny          []NodeKind        `json:"toAny,omitempty"`
	RequiredKinds  []NodeKind        `json:"requiredKinds,omitempty"`
	PathKinds      []NodeKind        `json:"pathKinds,omitempty"`
	AllowedGrades  []OverallGrade    `json:"allowedGrades,omitempty"`
	MinReliability float64           `json:"minReliability,omitempty"`
	MinScalability float64           `json:"minScalability,omitempty"`
	SubRules       []ObjectiveRule   `json:"subRules,omitempty"`
}

type MissionObjective struct {
	ID         string        `json:"id"`
	Label      string        `json:"label"`
	Detail     string        `json:"detail"`
	TargetText string        `json:"targetText"`
	Rule       ObjectiveRule `json:"rule"`
}

type ObjectiveEvaluation struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Detail      string `json:"detail"`
	Passed      bool   `json:"passed"`
	CurrentText string `json:"currentText"`
	TargetText  string `json:"targetText"`
}

type InterviewProbe struct {
	Question    string `json:"question"`
	StaffAnswer string `json:"staffAnswer"`
	DDIATag     string `json:"ddiaTag"`
}

type BlueprintNodeSpec struct {
	ID     string      `json:"id"`
	Kind   NodeKind    `json:"kind"`
	GridX  int         `json:"gridX"`
	GridY  int         `json:"gridY"`
	Tier   int         `json:"tier,omitempty"`
	Locked bool        `json:"locked,omitempty"`
	Label  string      `json:"label,omitempty"`
	Config *NodeConfig `json:"config,omitempty"`
}

type BlueprintEdgeSpec struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type AutoChaosConfig struct {
	IntervalSec float64          `json:"intervalSec"`
	Types       []ChaosEventType `json:"types"`
}

type ReferenceBlueprint struct {
	Nodes []BlueprintNodeSpec `json:"nodes"`
	Edges []BlueprintEdgeSpec `json:"edges"`
}

type MissionDefinition struct {
	ID                 string              `json:"id"`
	Code               string              `json:"code"`
	Act                MissionAct          `json:"act"`
	Order              int                 `json:"order"`
	Tier               DifficultyTier      `json:"tier"`
	Title              string              `json:"title"`
	Subtitle           string              `json:"subtitle"`
	DomainTag          string              `json:"domainTag,omitempty"`
	GridCols           int                 `json:"gridCols"`
	GridRows           int                 `json:"gridRows"`
	BudgetPerHour      float64             `json:"budgetPerHour"`
	SustainSeconds     float64             `json:"sustainSeconds"`
	ConceptTitle       string              `json:"conceptTitle"`
	ConceptBrief       string              `json:"conceptBrief"`
	TaylorNote         string              `json:"taylorNote"` // Rendered in Lora italic + gold left rule
	DDIAReference      string              `json:"ddiaReference"`
	InterviewRule      string              `json:"interviewRule"`
	OnoraCodeAnchor    string              `json:"onoraCodeAnchor"`
	ChecklistTip       string              `json:"checklistTip"`
	UnlockedKinds      []NodeKind          `json:"unlockedKinds"`
	Traffic            TrafficMix          `json:"traffic"`
	AutoChaos          *AutoChaosConfig    `json:"autoChaos,omitempty"`
	StarterNodes       []BlueprintNodeSpec `json:"starterNodes"`
	StarterEdges       []BlueprintEdgeSpec `json:"starterEdges"`
	ReferenceBlueprint ReferenceBlueprint  `json:"referenceBlueprint"`
	Objectives         []MissionObjective  `json:"objectives"`
	Hints              []string            `json:"hints"`
	StaffProbes        []InterviewProbe    `json:"staffProbes"`
}

type SimulationState struct {
	MissionID          string             `json:"missionId"`
	StackProfile       StackProfileId     `json:"stackProfile"`
	GridCols           int                `json:"gridCols"`
	GridRows           int                `json:"gridRows"`
	Nodes              []CityNode         `json:"nodes"`
	Edges              []CityEdge         `json:"edges"`
	Telemetry          TelemetrySnapshot  `json:"telemetry"`
	ActiveChaos        []ActiveChaosEvent `json:"activeChaos"`
	ChaosSurvivedCount int                `json:"chaosSurvivedCount"`
	AutoChaosElapsed   float64            `json:"autoChaosElapsedSec"`
	Running            bool               `json:"running"`
	Speed              int                `json:"speed"` // 1, 2, or 4
	SolutionMode       bool               `json:"solutionMode"`
	SustainProgressSec float64            `json:"sustainProgressSec"`
	MissionComplete    bool               `json:"missionComplete"`
	SandboxTraffic     TrafficMix         `json:"sandboxTraffic"`
}

// SimFrame is broadcast over SSE at 10 Hz and on every topology/control mutation.
type SimFrame struct {
	Seq                int64                 `json:"seq"`
	ServerTimeMs       int64                 `json:"serverTimeMs"`
	SessionID          string                `json:"sessionId"`
	MissionID          string                `json:"missionId"`
	StackProfile       StackProfileId        `json:"stackProfile"`
	GridCols           int                   `json:"gridCols"`
	GridRows           int                   `json:"gridRows"`
	Running            bool                  `json:"running"`
	Speed              int                   `json:"speed"`
	SolutionMode       bool                  `json:"solutionMode"`
	SustainProgressSec float64               `json:"sustainProgressSec"`
	MissionComplete    bool                  `json:"missionComplete"`
	ChaosSurvivedCount int                   `json:"chaosSurvivedCount"`
	SandboxTraffic     TrafficMix            `json:"sandboxTraffic"`
	Nodes              []CityNode            `json:"nodes"`
	Edges              []CityEdge            `json:"edges"`
	ActiveChaos        []ActiveChaosEvent    `json:"activeChaos"`
	Events             []SimEvent            `json:"events"`
	Telemetry          TelemetrySnapshot     `json:"telemetry"`
	Objectives         []ObjectiveEvaluation `json:"objectives"`
}

// ============================================================================
// Pedagogical Content: Guides, Playbooks, Glossary, Predictions & Drills
// ============================================================================

type LessonTermCallout struct {
	Term         string `json:"term"`
	PlainMeaning string `json:"plainMeaning"`
}

type LessonGuideBullet struct {
	Lead    string   `json:"lead"`
	Details []string `json:"details,omitempty"`
}

type LessonConfigNote struct {
	Setting       string `json:"setting"`
	Consideration string `json:"consideration"`
}

type LessonGuideContent struct {
	MissionID            string              `json:"missionId"`
	GuideHeadline        string              `json:"guideHeadline"`
	GuideIntro           string              `json:"guideIntro"`
	GuidePoints          []LessonGuideBullet `json:"guidePoints"`
	GuideParagraphs      []string            `json:"guideParagraphs"`
	GuideTerms           []LessonTermCallout `json:"guideTerms"`
	ChallengeSummary     string              `json:"challengeSummary"`
	LabProcedure         []string            `json:"labProcedure"`
	ConfigConsiderations []LessonConfigNote  `json:"configConsiderations"`
	SolutionHeadline     string              `json:"solutionHeadline"`
	SolutionIntro        string              `json:"solutionIntro"`
	SolutionPoints       []LessonGuideBullet `json:"solutionPoints"`
	SolutionParagraphs   []string            `json:"solutionParagraphs"`
	CalledOutTerms       []LessonTermCallout `json:"calledOutTerms"`
	WhatsNextTeaser      string              `json:"whatsNextTeaser"`
}

type PlaybookTradeoffRow struct {
	Option     string `json:"option"`
	WhenItWins string `json:"whenItWins"`
	WatchOut   string `json:"watchOut"`
}

type PlaybookFailureMode struct {
	Failure   string `json:"failure"`
	Guardrail string `json:"guardrail"`
}

type PlaybookInterviewQA struct {
	Question    string   `json:"question"`
	ShortAnswer string   `json:"shortAnswer"`
	KeyPoints   []string `json:"keyPoints"`
}

type PlaybookSimulatorReality struct {
	BoardShows    string `json:"boardShows"`
	ProdReality   string `json:"prodReality"`
	BiggestCaveat string `json:"biggestCaveat"`
}

type PlaybookCodeSnippet struct {
	Title    string       `json:"title"`
	Language CodeLanguage `json:"language"`
	Code     string       `json:"code"`
}

type LessonPlaybook struct {
	MissionID          string                   `json:"missionId"`
	Code               string                   `json:"code"`
	Title              string                   `json:"title"`
	Subtitle           string                   `json:"subtitle"`
	ArchitectureFlow   string                   `json:"architectureFlow"`
	TopologyDiagram    string                   `json:"topologyDiagram"`
	RealWorldSnippet   PlaybookCodeSnippet      `json:"realWorldSnippet"`
	SimulatorVsProd    PlaybookSimulatorReality `json:"simulatorVsProd"`
	StraightAnswer     []LessonGuideBullet      `json:"straightAnswer"`
	OperationalSteps   []LessonGuideBullet      `json:"operationalSteps"`
	TradeoffTable      []PlaybookTradeoffRow    `json:"tradeoffTable"`
	CapacityMath       []string                 `json:"capacityMath"`
	RulesOfThumb       []string                 `json:"rulesOfThumb"`
	ScaleBoundaries    []LessonGuideBullet      `json:"scaleBoundaries"`
	FailureModes       []PlaybookFailureMode    `json:"failureModes"`
	InterviewQA        []PlaybookInterviewQA    `json:"interviewQA"`
	InterviewSoundbite string                   `json:"interviewSoundbite"`
}

type GlossaryTerm struct {
	Name      string   `json:"name"`
	Aliases   []string `json:"aliases"`
	Meaning   string   `json:"meaning"`
	Example   string   `json:"example"`
	OnoraNote string   `json:"onoraNote,omitempty"`
}

type PredictionOption struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Feedback string `json:"feedback"`
}

type MissionPrediction struct {
	MissionID       string             `json:"missionId"`
	Prompt          string             `json:"prompt"`
	Options         []PredictionOption `json:"options"`
	CorrectOptionID string             `json:"correctOptionId"`
}

type InterviewPracticeDrill struct {
	MissionID       string                   `json:"missionId"`
	StepNumber      int                      `json:"stepNumber,omitempty"`
	Skill           InterviewPracticeSkill   `json:"skill"`
	SecondarySkills []InterviewPracticeSkill `json:"secondarySkills,omitempty"`
	FocusLabel      string                   `json:"focusLabel"`
	ProductAction   string                   `json:"productAction"`
	Prompt          string                   `json:"prompt"`
	ThinkingPrompt  string                   `json:"thinkingPrompt"`
	ConcreteSpec    string                   `json:"concreteSpec"`
	WorkedAnswer    string                   `json:"workedAnswer"`
	Tradeoff        string                   `json:"tradeoff"`
}

// ============================================================================
// Unified Debrief Report (Single Source of Truth — Zero Cost Drift)
// ============================================================================

type DebriefSpofFinding struct {
	NodeID      string   `json:"nodeId"`
	NodeKind    NodeKind `json:"nodeKind"`
	NodeLabel   string   `json:"nodeLabel"`
	Remediation string   `json:"remediation"`
}

type DebriefFinding struct {
	Tone    ScaleFeedbackTone `json:"tone"`
	Title   string            `json:"title"`
	Summary string            `json:"summary"`
}

type DebriefStackComparison struct {
	StackID      StackProfileId `json:"stackId"`
	StackName    string         `json:"stackName"`
	CostPerHour  float64        `json:"costPerHour"`
	CostPerMonth float64        `json:"costPerMonth"`
	EstP99Ms     float64        `json:"estP99Ms"`
	DeltaCostPct float64        `json:"deltaCostPct"`
	KeyServices  []string       `json:"keyServices"`
}

type BackOfEnvelopeMath struct {
	DailyRequests      float64 `json:"dailyRequests"`
	AnnualStorageGB    float64 `json:"annualStorageGb"`
	Headroom3xPeakQps  float64 `json:"headroom3xPeakQps"`
	CostPerMillionReqs float64 `json:"costPerMillionReqs"`
	MonthlyInfraCost   float64 `json:"monthlyInfraCost"`
}

type DebriefReport struct {
	MissionID        string                   `json:"missionId"`
	StackProfile     StackProfileId           `json:"stackProfile"`
	OverallGrade     OverallGrade             `json:"overallGrade"`
	Verdict          string                   `json:"verdict"`
	Posture          ConsistencyPosture       `json:"posture"`
	PostureSummary   string                   `json:"postureSummary"`
	SpofFindings     []DebriefSpofFinding     `json:"spofFindings"`
	KeyFindings      []DebriefFinding         `json:"keyFindings"`
	CapacityMath     BackOfEnvelopeMath       `json:"capacityMath"`
	StackComparisons []DebriefStackComparison `json:"stackComparisons"`
	MarkdownSummary  string                   `json:"markdownSummary"`
}

// ============================================================================
// Multi-Stack Codegen (Go + React + Docker/Caddy + Terraform + Kubernetes)
// ============================================================================

type IacStackOption struct {
	ID            IacStackId   `json:"id"`
	Label         string       `json:"label"`
	ShortLabel    string       `json:"shortLabel"`
	Tagline       string       `json:"tagline"`
	WhatIsStack   string       `json:"whatIsStack"`
	StackNotes    string       `json:"stackNotes"`
	Filename      string       `json:"filename"`
	Language      CodeLanguage `json:"language"`
	DeployCommand string       `json:"deployCommand"`
}

type IacProviderSummary struct {
	StackProfile    StackProfileId `json:"stackProfile"`
	StackName       string         `json:"stackName"`
	ProviderLabel   string         `json:"providerLabel"`
	WhatIsProvider  string         `json:"whatIsProvider"`
	ProviderPackage string         `json:"providerPackage"`
}

type GeneratedIacResult struct {
	Stack           IacStackOption     `json:"stack"`
	Provider        IacProviderSummary `json:"provider"`
	ResourceCount   int                `json:"resourceCount"`
	ConnectionCount int                `json:"connectionCount"`
	Code            string             `json:"code"`
}

// ============================================================================
// Onora Clinic Scale Lab Models
// ============================================================================

type ScaleEstimateInput struct {
	DailyUsers            float64              `json:"dailyUsers"`
	RequestsPerUserPerDay float64              `json:"requestsPerUserPerDay"`
	PeakMultiplier        float64              `json:"peakMultiplier"`
	ReadPercent           float64              `json:"readPercent"`
	Profile               ScaleWorkloadProfile `json:"profile"`
}

type ScaleEstimateResult struct {
	Input                  ScaleEstimateInput `json:"input"`
	RequestsPerDay         float64            `json:"requestsPerDay"`
	AverageQps             float64            `json:"averageQps"`
	AverageReadQps         float64            `json:"averageReadQps"`
	AverageWriteQps        float64            `json:"averageWriteQps"`
	PeakQpsExact           float64            `json:"peakQpsExact"`
	PeakQps                float64            `json:"peakQps"`
	PeakReadQps            float64            `json:"peakReadQps"`
	PeakWriteQps           float64            `json:"peakWriteQps"`
	AverageQpsRounded      int                `json:"averageQpsRounded"`
	AverageReadQpsRounded  int                `json:"averageReadQpsRounded"`
	AverageWriteQpsRounded int                `json:"averageWriteQpsRounded"`
	PeakTrafficMix         TrafficMix         `json:"peakTrafficMix"`
	AverageTrafficMix      TrafficMix         `json:"averageTrafficMix"`
}

type ScalePreset struct {
	ID          string             `json:"id"`
	Label       string             `json:"label"`
	Description string             `json:"description"`
	Input       ScaleEstimateInput `json:"input"`
}

type ScaleBaselineSnapshot struct {
	Label           string  `json:"label"`
	PeakQps         float64 `json:"peakQps"`
	DeliveredQps    float64 `json:"deliveredQps"`
	P99LatencyMs    float64 `json:"p99LatencyMs"`
	AvailabilityPct float64 `json:"availabilityPct"`
	CostPerHour     float64 `json:"costPerHour"`
	Grade           string  `json:"grade"`
}

type ScaleBaselineDelta struct {
	DeliveredQpsDelta    float64 `json:"deliveredQpsDelta"`
	P99LatencyMsDelta    float64 `json:"p99LatencyMsDelta"`
	AvailabilityPctDelta float64 `json:"availabilityPctDelta"`
	CostPerHourDelta     float64 `json:"costPerHourDelta"`
	Summary              string  `json:"summary"`
}

type ScaleLiveFeedback struct {
	Tone              ScaleFeedbackTone `json:"tone"`
	Headline          string            `json:"headline"`
	Action            string            `json:"action"`
	BottleneckLabel   string            `json:"bottleneckLabel,omitempty"`
	BottleneckLoadPct float64           `json:"bottleneckLoadPct,omitempty"`
}

// ============================================================================
// Persistence & Shareable Snapshots
// ============================================================================

type SavedMissionDesign struct {
	MissionID      string              `json:"missionId"`
	StackProfile   StackProfileId      `json:"stackProfile,omitempty"`
	GridCols       int                 `json:"gridCols,omitempty"`
	GridRows       int                 `json:"gridRows,omitempty"`
	Nodes          []BlueprintNodeSpec `json:"nodes"`
	Edges          []BlueprintEdgeSpec `json:"edges"`
	SandboxTraffic *TrafficMix         `json:"sandboxTraffic,omitempty"`
	UpdatedAt      string              `json:"updatedAt,omitempty"`
}

type SavedDesignsStore struct {
	Version int                           `json:"version"`
	Designs map[string]SavedMissionDesign `json:"designs"`
}

type UserProgress struct {
	CompletedMissionIDs []string       `json:"completedMissionIds"`
	CurrentMissionID    string         `json:"currentMissionId"`
	StackProfile        StackProfileId `json:"stackProfile"`
	Theme               ThemeMode      `json:"theme"`
	SoundEnabled        bool           `json:"soundEnabled"`
	GridCols            int            `json:"gridCols"`
	GridRows            int            `json:"gridRows"`
}

type DesignSnapshot struct {
	ID             string              `json:"id"`
	Title          string              `json:"title"`
	MissionID      string              `json:"missionId"`
	StackProfile   StackProfileId      `json:"stackProfile"`
	GridCols       int                 `json:"gridCols"`
	GridRows       int                 `json:"gridRows"`
	Nodes          []BlueprintNodeSpec `json:"nodes"`
	Edges          []BlueprintEdgeSpec `json:"edges"`
	SandboxTraffic *TrafficMix         `json:"sandboxTraffic,omitempty"`
	CreatedAt      string              `json:"createdAt"`
}

// ============================================================================
// HTTP Request & Response Envelopes
// ============================================================================

type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Error APIError `json:"error"`
}

type HealthResponse struct {
	Status         string  `json:"status"`
	Version        string  `json:"version"`
	ActiveSessions int     `json:"activeSessions"`
	UptimeSec      float64 `json:"uptimeSec"`
}

type CurriculumResponse struct {
	Missions        []MissionDefinition             `json:"missions"`
	ScoredIDs       []string                        `json:"scoredMissionIds"`
	NodeCatalog     map[NodeKind]NodeCatalogEntry   `json:"nodeCatalog"`
	ComponentGuides map[NodeKind]NodeEducationEntry `json:"componentGuides"`
	StackProfiles   map[StackProfileId]StackProfile `json:"stackProfiles"`
	PacketSpecs     map[PacketKind]PacketSpecMeta   `json:"packetSpecs"`
	LessonGuides    map[string]LessonGuideContent   `json:"lessonGuides"`
	Glossary        []GlossaryTerm                  `json:"glossary"`
	Predictions     map[string]MissionPrediction    `json:"predictions"`
	Drills          map[string]InterviewPracticeDrill `json:"drills"`
	ScalePresets    []ScalePreset                   `json:"scalePresets"`
}

type EvaluateRequest struct {
	MissionID          string              `json:"missionId"`
	StackProfile       StackProfileId      `json:"stackProfile"`
	Nodes              []BlueprintNodeSpec `json:"nodes"`
	Edges              []BlueprintEdgeSpec `json:"edges"`
	SandboxTraffic     *TrafficMix         `json:"sandboxTraffic,omitempty"`
	ChaosSurvivedCount int                 `json:"chaosSurvivedCount,omitempty"`
	ActiveChaos        []ActiveChaosEvent  `json:"activeChaos,omitempty"`
}

type EvaluateResponse struct {
	State      SimulationState       `json:"state"`
	Objectives []ObjectiveEvaluation `json:"objectives"`
	Debrief    DebriefReport         `json:"debrief"`
	Warnings   []string              `json:"warnings,omitempty"`
}

type CreateSessionRequest struct {
	MissionID      string              `json:"missionId"`
	StackProfile   StackProfileId      `json:"stackProfile,omitempty"`
	GridCols       int                 `json:"gridCols,omitempty"`
	GridRows       int                 `json:"gridRows,omitempty"`
	Nodes          []BlueprintNodeSpec `json:"nodes,omitempty"`
	Edges          []BlueprintEdgeSpec `json:"edges,omitempty"`
	SandboxTraffic *TrafficMix         `json:"sandboxTraffic,omitempty"`
	Speed          int                 `json:"speed,omitempty"`
	Running        *bool               `json:"running,omitempty"`
	SolutionMode   bool                `json:"solutionMode,omitempty"`
}

type UpdateTopologyRequest struct {
	GridCols int                 `json:"gridCols,omitempty"`
	GridRows int                 `json:"gridRows,omitempty"`
	Nodes    []BlueprintNodeSpec `json:"nodes"`
	Edges    []BlueprintEdgeSpec `json:"edges"`
}

type SessionControlRequest struct {
	Action         ControlAction       `json:"action"`
	Speed          int                 `json:"speed,omitempty"`
	SandboxTraffic *TrafficMix         `json:"sandboxTraffic,omitempty"`
	StackProfile   StackProfileId      `json:"stackProfile,omitempty"`
	MissionID      string              `json:"missionId,omitempty"`
	Nodes          []BlueprintNodeSpec `json:"nodes,omitempty"`
	Edges          []BlueprintEdgeSpec `json:"edges,omitempty"`
	SolutionMode   *bool               `json:"solutionMode,omitempty"`
}

type SessionSnapshotResponse struct {
	SessionID  string                `json:"sessionId"`
	State      SimulationState       `json:"state"`
	Objectives []ObjectiveEvaluation `json:"objectives"`
	Warnings   []string              `json:"warnings,omitempty"`
}

type ChaosRequest struct {
	Type ChaosEventType `json:"type"`
}

type ChaosResponse struct {
	Event      ActiveChaosEvent      `json:"event"`
	State      SimulationState       `json:"state"`
	Objectives []ObjectiveEvaluation `json:"objectives"`
}

type RepairRequest struct {
	NodeID string `json:"nodeId"`
}

type RepairResponse struct {
	Repaired   bool                  `json:"repaired"`
	Node       *CityNode             `json:"node,omitempty"`
	State      SimulationState       `json:"state"`
	Objectives []ObjectiveEvaluation `json:"objectives"`
}

type IacGenerateRequest struct {
	Stack        IacStackId          `json:"stack"`
	StackProfile StackProfileId      `json:"stackProfile"`
	MissionID    string              `json:"missionId"`
	Nodes        []BlueprintNodeSpec `json:"nodes"`
	Edges        []BlueprintEdgeSpec `json:"edges"`
}

type IacGenerateResponse struct {
	Result    GeneratedIacResult `json:"result"`
	AllStacks []IacStackOption   `json:"allStacks"`
}

type ScaleEstimateRequest struct {
	Input     ScaleEstimateInput     `json:"input"`
	Nodes     []CityNode             `json:"nodes,omitempty"`
	Edges     []CityEdge             `json:"edges,omitempty"`
	Telemetry *TelemetrySnapshot     `json:"telemetry,omitempty"`
	Baseline  *ScaleBaselineSnapshot `json:"baseline,omitempty"`
}

type ScaleEstimateResponse struct {
	IsValid    bool                   `json:"isValid"`
	Errors     map[string]string      `json:"errors,omitempty"`
	FirstError string                 `json:"firstError,omitempty"`
	Result     *ScaleEstimateResult   `json:"result,omitempty"`
	Feedback   *ScaleLiveFeedback     `json:"feedback,omitempty"`
	Delta      *ScaleBaselineDelta    `json:"delta,omitempty"`
}

type SaveDesignResponse struct {
	Saved    bool               `json:"saved"`
	Design   SavedMissionDesign `json:"design"`
	Warnings []string           `json:"warnings,omitempty"`
}

type DeleteResponse struct {
	Deleted bool `json:"deleted"`
}

type CreateSnapshotRequest struct {
	Title          string              `json:"title,omitempty"`
	MissionID      string              `json:"missionId"`
	StackProfile   StackProfileId      `json:"stackProfile"`
	GridCols       int                 `json:"gridCols,omitempty"`
	GridRows       int                 `json:"gridRows,omitempty"`
	Nodes          []BlueprintNodeSpec `json:"nodes"`
	Edges          []BlueprintEdgeSpec `json:"edges"`
	SandboxTraffic *TrafficMix         `json:"sandboxTraffic,omitempty"`
}

type CreateSnapshotResponse struct {
	ID        string         `json:"id"`
	SharePath string         `json:"sharePath"`
	CreatedAt string         `json:"createdAt"`
	Snapshot  DesignSnapshot `json:"snapshot"`
}
