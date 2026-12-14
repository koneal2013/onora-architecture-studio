/**
 * Authoritative TypeScript contract for Onora Architecture Studio.
 * LOCKED 1-to-1 mirror of backend/internal/model/types.go.
 */

// ============================================================================
// Core Enumerations
// ============================================================================

export type ThemeMode = 'light' | 'dark';

export type StackProfileId =
  | 'onora-lightsail'
  | 'go-react-std'
  | 'aws'
  | 'gcp'
  | 'k8s-oss';

export type NodeCategory =
  | 'source'
  | 'edge'
  | 'compute'
  | 'async'
  | 'data'
  | 'reliability';

export type NodeKind =
  | 'internet'
  | 'celebrity_source'
  | 'dns'
  | 'cdn'
  | 'gateway'
  | 'load_balancer'
  | 'app_server'
  | 'ws_gateway'
  | 'chunker'
  | 'transcoder'
  | 'fanout_worker'
  | 'queue'
  | 'cache'
  | 'sql_db'
  | 'read_replica'
  | 'shard_router'
  | 'sharded_db'
  | 'object_storage'
  | 'monitor';

export type PacketKind =
  | 'read'
  | 'write'
  | 'static'
  | 'freight_truck'
  | 'chunk'
  | 'realtime'
  | 'celebrity'
  | 'payment'
  | 'attack';

export type NodeHealthStatus =
  | 'healthy'
  | 'stressed'
  | 'degraded'
  | 'down'
  | 'repairing';

export type ConsistencyPosture =
  | 'CP (Strong ACID)'
  | 'AP (Eventual)'
  | 'Hybrid (ACID + Edge)'
  | 'Degraded';

export type OverallGrade = 'S' | 'A' | 'B' | 'C' | 'D' | 'F';

export type MissionAct = 'foundations' | 'scale' | 'onora-bosses' | 'sandbox';

export type DifficultyTier = 'Beginner' | 'Mid-Level' | 'Senior' | 'Staff';

export type ChaosEventType =
  | 'node_crash'
  | 'celebrity_spike'
  | 'ddos_wave'
  | 'freight_surge'
  | 'region_brownout';

export type SimEventKind =
  | 'split'
  | 'drop'
  | 'block'
  | 'repair'
  | 'fault'
  | 'cache_hit'
  | 'complete'
  | 'mission_complete'
  | 'chaos_started';

export type IacStackId =
  | 'go-service'
  | 'react-client'
  | 'docker-caddy'
  | 'terraform'
  | 'kubernetes';

export type CodeLanguage =
  | 'go'
  | 'typescript'
  | 'yaml'
  | 'hcl'
  | 'caddy'
  | 'json';

export type ScaleWorkloadProfile = 'mixed-clinic' | 'portal-api';

export type ScaleFeedbackTone = 'info' | 'ok' | 'warn' | 'danger';

export type InterviewPracticeSkill =
  | 'requirements'
  | 'api'
  | 'schema-index'
  | 'storage-math'
  | 'retry-idempotency'
  | 'access-privacy'
  | 'observability'
  | 'failure-recovery'
  | 'staff-decision';

export type ControlAction =
  | 'play'
  | 'pause'
  | 'set_speed'
  | 'reset'
  | 'load_solution'
  | 'set_traffic'
  | 'set_stack'
  | 'switch_mission';

export type ObjectiveRuleKind =
  | 'availability_min'
  | 'p99_max'
  | 'cost_max'
  | 'cache_hit_min'
  | 'cdn_offload_min'
  | 'chunked_freight_min'
  | 'blocked_attack_pct_min'
  | 'leaked_attack_max'
  | 'durability_min'
  | 'grade_in'
  | 'pillars_min'
  | 'chaos_survived_min'
  | 'spof_max'
  | 'node_count_min'
  | 'all_kinds_present'
  | 'path_sequence'
  | 'edge_fanout_min'
  | 'edge_from_any_to'
  | 'edge_from_to_any'
  | 'wired_target_count_min'
  | 'compound_all';

// ============================================================================
// Node Configuration, Catalog & Stack Profiles
// ============================================================================

export interface NodeConfig {
  cacheStrategy?: 'cache-aside' | 'write-through' | 'read-through';
  storageEngine?: 'b-tree' | 'lsm-tree';
  rateLimitRps?: number;
  shardCount?: number;
  replicationMode?: 'async' | 'sync';
  chunkFactor?: number;
  dbPoolSize?: number;
  lbMode?: 'l7-application' | 'l4-network';
  queueMode?: 'task-queue' | 'event-log';
  shardMode?: 'consistent-hash' | 'key-range';
  shardRouterMode?: 'proxy-router' | 'smart-client';
  gatewayMode?: 'token-bucket' | 'sliding-window';
  computeMode?: 'containers' | 'serverless';
  chunkMode?: 'multipart-tus' | 'gop-video';
}

export interface NumericKnobSpec {
  field: 'rateLimitRps' | 'shardCount' | 'chunkFactor' | 'dbPoolSize';
  label: string;
  unit: string;
  min: number;
  max: number;
  step: number;
  defaultValue: number;
  help: string;
}

export interface NodeVariantOption {
  value: string;
  label: string;
  shortTag: string;
  summary: string;
  pros: string[];
  cons: string[];
  bestFor: string;
  simEffect: string;
}

export interface NodeEducationEntry {
  kind: NodeKind;
  headline: string;
  whatIsIt: string;
  whenToUse: string;
  scalingRule: string;
  maxCount: number;
  sweetSpot: string;
  capTitle: string;
  capReason: string;
  recommendedAlternative: string;
  configField?: keyof NodeConfig;
  variantGroupLabel?: string;
  defaultVariant?: string;
  variants?: NodeVariantOption[];
  numericKnobs?: NumericKnobSpec[];
}

export interface NodeCatalogEntry {
  kind: NodeKind;
  category: NodeCategory;
  name: string;
  shortName: string;
  accentToken: string;
  heightUnits: number;
  baseCapacityQps: number;
  baseLatencyMs: number;
  costPerHour: number;
  maxQueue: number;
  description: string;
  ddiaConcept: string;
  onoraAnchor: string;
  handles: PacketKind[];
  typicalDownstream: NodeKind[];
  isSource?: boolean;
}

export interface StackServiceMapping {
  serviceName: string;
  shortLabel: string;
  tagline: string;
  costMultiplier: number;
  latencyBonusMs: number;
  staffNote: string;
}

export interface StackProfile {
  id: StackProfileId;
  name: string;
  shortName: string;
  badgeToken: string;
  philosophy: string;
  strengths: string[];
  caveat: string;
  services: Record<NodeKind, StackServiceMapping>;
}

export interface PacketSpecMeta {
  kind: PacketKind;
  label: string;
  shortLabel: string;
  description: string;
  speed: number;
  payloadKb: number;
  cargoBlocks: number;
  colorToken: string;
}

// ============================================================================
// Graph Topology & Live Simulation State
// ============================================================================

export interface CityNode {
  id: string;
  kind: NodeKind;
  gridX: number;
  gridY: number;
  label?: string;
  tier: 1 | 2 | 3;
  locked?: boolean;
  health: number;
  status: NodeHealthStatus;
  loadRatio: number;
  acceptRatio: number;
  offeredQps: number;
  effectiveCapQps: number;
  effectiveLatMs: number;
  queueDepth: number;
  processedCount: number;
  droppedCount: number;
  blockedCount: number;
  cacheHits: number;
  cacheMisses: number;
  chunksCreated: number;
  repairProgress: number;
  pulseIntensity: number;
  config: NodeConfig;
}

export interface CityEdge {
  id: string;
  from: string;
  to: string;
  utilization: number;
  edgeQps: number;
  activePackets: number;
  severed?: boolean;
  dominantPacketKind?: PacketKind;
  packetBreakdown?: Partial<Record<PacketKind, number>>;
}

export interface SimEvent {
  id: string;
  kind: SimEventKind;
  nodeId?: string;
  gridX: number;
  gridY: number;
  label?: string;
  detail?: string;
  timestampMs: number;
}

export interface TrafficMix {
  read: number;
  write: number;
  static: number;
  freight_truck: number;
  realtime: number;
  celebrity: number;
  payment: number;
  attack: number;
}

export interface ActiveChaosEvent {
  id: string;
  type: ChaosEventType;
  title: string;
  description: string;
  remainingSeconds: number;
  durationSeconds: number;
  targetNodeId?: string;
  severedEdgeIds?: string[];
}

export interface TelemetryPoint {
  timeSec: number;
  qps: number;
  p99Ms: number;
  availability: number;
  errorRate: number;
}

export interface TelemetrySnapshot {
  elapsedSec: number;
  incomingQps: number;
  deliveredQps: number;
  droppedQps: number;
  blockedAttackQps: number;
  leakedAttackQps: number;
  p50LatencyMs: number;
  p99LatencyMs: number;
  errorRatePct: number;
  availabilityPct: number;
  availabilityNines: string;
  cacheHitRatePct: number;
  cdnOffloadPct: number;
  chunkedFreightPct: number;
  replicationLagMs: number;
  durabilityPct: number;
  throughputMbps: number;
  costPerHour: number;
  reliabilityScore: number;
  availabilityScore: number;
  scalabilityScore: number;
  maintainabilityScore: number;
  overallGrade: OverallGrade;
  consistencyPosture: ConsistencyPosture;
  spofNodes: string[];
  activeFaults: number;
  repairedCount: number;
  totalCompleted: number;
  totalDropped: number;
  totalPaymentsDropped: number;
  totalAttacksLeaked: number;
  totalTrucksChunked: number;
  totalTrucksJammed: number;
  bottleneckNodeId?: string;
  history: TelemetryPoint[];
}

// ============================================================================
// Declarative Mission Objectives & Curriculum Models
// ============================================================================

export interface ObjectiveRule {
  kind: ObjectiveRuleKind;
  threshold?: number;
  minCount?: number;
  nodeKind?: NodeKind;
  fromKind?: NodeKind;
  toKind?: NodeKind;
  fromAny?: NodeKind[];
  toAny?: NodeKind[];
  requiredKinds?: NodeKind[];
  pathKinds?: NodeKind[];
  allowedGrades?: OverallGrade[];
  minReliability?: number;
  minScalability?: number;
  subRules?: ObjectiveRule[];
}

export interface MissionObjective {
  id: string;
  label: string;
  detail: string;
  targetText: string;
  rule: ObjectiveRule;
}

export interface ObjectiveEvaluation {
  id: string;
  label: string;
  detail: string;
  passed: boolean;
  currentText: string;
  targetText: string;
}

export interface InterviewProbe {
  question: string;
  staffAnswer: string;
  ddiaTag: string;
}

export interface BlueprintNodeSpec {
  id: string;
  kind: NodeKind;
  gridX: number;
  gridY: number;
  tier?: 1 | 2 | 3;
  locked?: boolean;
  label?: string;
  config?: NodeConfig;
}

export interface BlueprintEdgeSpec {
  from: string;
  to: string;
}

export interface AutoChaosConfig {
  intervalSec: number;
  types: ChaosEventType[];
}

export interface ReferenceBlueprint {
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
}

export interface MissionDefinition {
  id: string;
  code: string;
  act: MissionAct;
  order: number;
  tier: DifficultyTier;
  title: string;
  subtitle: string;
  domainTag?: string;
  gridCols: number;
  gridRows: number;
  budgetPerHour: number;
  sustainSeconds: number;
  conceptTitle: string;
  conceptBrief: string;
  taylorNote: string;
  ddiaReference: string;
  interviewRule: string;
  onoraCodeAnchor: string;
  checklistTip: string;
  unlockedKinds: NodeKind[];
  traffic: TrafficMix;
  autoChaos?: AutoChaosConfig;
  starterNodes: BlueprintNodeSpec[];
  starterEdges: BlueprintEdgeSpec[];
  referenceBlueprint: ReferenceBlueprint;
  objectives: MissionObjective[];
  hints: string[];
  staffProbes: InterviewProbe[];
}

export interface SimulationState {
  missionId: string;
  stackProfile: StackProfileId;
  gridCols: number;
  gridRows: number;
  nodes: CityNode[];
  edges: CityEdge[];
  telemetry: TelemetrySnapshot;
  activeChaos: ActiveChaosEvent[];
  chaosSurvivedCount: number;
  autoChaosElapsedSec: number;
  running: boolean;
  speed: 1 | 2 | 4;
  solutionMode: boolean;
  sustainProgressSec: number;
  missionComplete: boolean;
  sandboxTraffic: TrafficMix;
}

export interface SimFrame {
  seq: number;
  serverTimeMs: number;
  sessionId: string;
  missionId: string;
  stackProfile: StackProfileId;
  gridCols: number;
  gridRows: number;
  running: boolean;
  speed: 1 | 2 | 4;
  solutionMode: boolean;
  sustainProgressSec: number;
  missionComplete: boolean;
  chaosSurvivedCount: number;
  sandboxTraffic: TrafficMix;
  nodes: CityNode[];
  edges: CityEdge[];
  activeChaos: ActiveChaosEvent[];
  events: SimEvent[];
  telemetry: TelemetrySnapshot;
  objectives: ObjectiveEvaluation[];
}

// ============================================================================
// Pedagogical Content: Guides, Playbooks, Glossary, Predictions & Drills
// ============================================================================

export interface LessonTermCallout {
  term: string;
  plainMeaning: string;
}

export interface LessonGuideBullet {
  lead: string;
  details?: string[];
}

export interface LessonConfigNote {
  setting: string;
  consideration: string;
}

export interface LessonGuideContent {
  missionId: string;
  guideHeadline: string;
  guideIntro: string;
  guidePoints: LessonGuideBullet[];
  guideParagraphs: string[];
  guideTerms: LessonTermCallout[];
  challengeSummary: string;
  labProcedure: string[];
  configConsiderations: LessonConfigNote[];
  solutionHeadline: string;
  solutionIntro: string;
  solutionPoints: LessonGuideBullet[];
  solutionParagraphs: string[];
  calledOutTerms: LessonTermCallout[];
  whatsNextTeaser: string;
}

export interface PlaybookTradeoffRow {
  option: string;
  whenItWins: string;
  watchOut: string;
}

export interface PlaybookFailureMode {
  failure: string;
  guardrail: string;
}

export interface PlaybookInterviewQA {
  question: string;
  shortAnswer: string;
  keyPoints: string[];
}

export interface PlaybookSimulatorReality {
  boardShows: string;
  prodReality: string;
  biggestCaveat: string;
}

export interface PlaybookCodeSnippet {
  title: string;
  language: CodeLanguage;
  code: string;
}

export interface LessonPlaybook {
  missionId: string;
  code: string;
  title: string;
  subtitle: string;
  architectureFlow: string;
  topologyDiagram: string;
  realWorldSnippet: PlaybookCodeSnippet;
  simulatorVsProd: PlaybookSimulatorReality;
  straightAnswer: LessonGuideBullet[];
  operationalSteps: LessonGuideBullet[];
  tradeoffTable: PlaybookTradeoffRow[];
  capacityMath: string[];
  rulesOfThumb: string[];
  scaleBoundaries: LessonGuideBullet[];
  failureModes: PlaybookFailureMode[];
  interviewQA: PlaybookInterviewQA[];
  interviewSoundbite: string;
}

export interface GlossaryTerm {
  name: string;
  aliases: string[];
  meaning: string;
  example: string;
  onoraNote?: string;
}

export interface PredictionOption {
  id: string;
  label: string;
  feedback: string;
}

export interface MissionPrediction {
  missionId: string;
  prompt: string;
  options: PredictionOption[];
  correctOptionId: string;
}

export interface InterviewPracticeDrill {
  missionId: string;
  stepNumber?: number;
  skill: InterviewPracticeSkill;
  secondarySkills?: InterviewPracticeSkill[];
  focusLabel: string;
  productAction: string;
  prompt: string;
  thinkingPrompt: string;
  concreteSpec: string;
  workedAnswer: string;
  tradeoff: string;
}

// ============================================================================
// Unified Debrief Report
// ============================================================================

export interface DebriefSpofFinding {
  nodeId: string;
  nodeKind: NodeKind;
  nodeLabel: string;
  remediation: string;
}

export interface DebriefFinding {
  tone: ScaleFeedbackTone;
  title: string;
  summary: string;
}

export interface DebriefStackComparison {
  stackId: StackProfileId;
  stackName: string;
  costPerHour: number;
  costPerMonth: number;
  estP99Ms: number;
  deltaCostPct: number;
  keyServices: string[];
}

export interface BackOfEnvelopeMath {
  dailyRequests: number;
  annualStorageGb: number;
  headroom3xPeakQps: number;
  costPerMillionReqs: number;
  monthlyInfraCost: number;
}

export interface DebriefReport {
  missionId: string;
  stackProfile: StackProfileId;
  overallGrade: OverallGrade;
  verdict: string;
  posture: ConsistencyPosture;
  postureSummary: string;
  spofFindings: DebriefSpofFinding[];
  keyFindings: DebriefFinding[];
  capacityMath: BackOfEnvelopeMath;
  stackComparisons: DebriefStackComparison[];
  markdownSummary: string;
}

// ============================================================================
// Multi-Stack Codegen
// ============================================================================

export interface IacStackOption {
  id: IacStackId;
  label: string;
  shortLabel: string;
  tagline: string;
  whatIsStack: string;
  stackNotes: string;
  filename: string;
  language: CodeLanguage;
  deployCommand: string;
}

export interface IacProviderSummary {
  stackProfile: StackProfileId;
  stackName: string;
  providerLabel: string;
  whatIsProvider: string;
  providerPackage: string;
}

export interface GeneratedIacResult {
  stack: IacStackOption;
  provider: IacProviderSummary;
  resourceCount: number;
  connectionCount: number;
  code: string;
}

// ============================================================================
// Onora Clinic Scale Lab
// ============================================================================

export interface ScaleEstimateInput {
  dailyUsers: number;
  requestsPerUserPerDay: number;
  peakMultiplier: number;
  readPercent: number;
  profile: ScaleWorkloadProfile;
}

export interface ScaleEstimateResult {
  input: ScaleEstimateInput;
  requestsPerDay: number;
  averageQps: number;
  averageReadQps: number;
  averageWriteQps: number;
  peakQpsExact: number;
  peakQps: number;
  peakReadQps: number;
  peakWriteQps: number;
  averageQpsRounded: number;
  averageReadQpsRounded: number;
  averageWriteQpsRounded: number;
  peakTrafficMix: TrafficMix;
  averageTrafficMix: TrafficMix;
}

export interface ScalePreset {
  id: string;
  label: string;
  description: string;
  input: ScaleEstimateInput;
}

export interface ScaleBaselineSnapshot {
  label: string;
  peakQps: number;
  deliveredQps: number;
  p99LatencyMs: number;
  availabilityPct: number;
  costPerHour: number;
  grade: string;
}

export interface ScaleBaselineDelta {
  deliveredQpsDelta: number;
  p99LatencyMsDelta: number;
  availabilityPctDelta: number;
  costPerHourDelta: number;
  summary: string;
}

export interface ScaleLiveFeedback {
  tone: ScaleFeedbackTone;
  headline: string;
  action: string;
  bottleneckLabel?: string;
  bottleneckLoadPct?: number;
}

// ============================================================================
// Persistence & Shareable Snapshots
// ============================================================================

export interface SavedMissionDesign {
  missionId: string;
  stackProfile?: StackProfileId;
  gridCols?: number;
  gridRows?: number;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  sandboxTraffic?: TrafficMix;
  updatedAt?: string;
}

export interface SavedDesignsStore {
  version: number;
  designs: Record<string, SavedMissionDesign>;
}

export interface UserProgress {
  completedMissionIds: string[];
  currentMissionId: string;
  stackProfile: StackProfileId;
  theme: ThemeMode;
  soundEnabled: boolean;
  gridCols: number;
  gridRows: number;
}

export interface DesignSnapshot {
  id: string;
  title: string;
  missionId: string;
  stackProfile: StackProfileId;
  gridCols: number;
  gridRows: number;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  sandboxTraffic?: TrafficMix;
  createdAt: string;
}

// ============================================================================
// HTTP Request & Response Envelopes
// ============================================================================

export interface APIError {
  code: string;
  message: string;
}

export interface ErrorResponse {
  error: APIError;
}

export interface HealthResponse {
  status: string;
  version: string;
  activeSessions: number;
  uptimeSec: number;
}

export interface CurriculumResponse {
  missions: MissionDefinition[];
  scoredMissionIds: string[];
  nodeCatalog: Record<NodeKind, NodeCatalogEntry>;
  componentGuides: Record<NodeKind, NodeEducationEntry>;
  stackProfiles: Record<StackProfileId, StackProfile>;
  packetSpecs: Record<PacketKind, PacketSpecMeta>;
  lessonGuides: Record<string, LessonGuideContent>;
  glossary: GlossaryTerm[];
  predictions: Record<string, MissionPrediction>;
  drills: Record<string, InterviewPracticeDrill>;
  scalePresets: ScalePreset[];
}

export interface EvaluateRequest {
  missionId: string;
  stackProfile: StackProfileId;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  sandboxTraffic?: TrafficMix;
  chaosSurvivedCount?: number;
  activeChaos?: ActiveChaosEvent[];
}

export interface EvaluateResponse {
  state: SimulationState;
  objectives: ObjectiveEvaluation[];
  debrief: DebriefReport;
  warnings?: string[];
}

export interface CreateSessionRequest {
  missionId: string;
  stackProfile?: StackProfileId;
  gridCols?: number;
  gridRows?: number;
  nodes?: BlueprintNodeSpec[];
  edges?: BlueprintEdgeSpec[];
  sandboxTraffic?: TrafficMix;
  speed?: 1 | 2 | 4;
  running?: boolean;
  solutionMode?: boolean;
}

export interface UpdateTopologyRequest {
  gridCols?: number;
  gridRows?: number;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
}

export interface SessionControlRequest {
  action: ControlAction;
  speed?: 1 | 2 | 4;
  sandboxTraffic?: TrafficMix;
  stackProfile?: StackProfileId;
  missionId?: string;
  nodes?: BlueprintNodeSpec[];
  edges?: BlueprintEdgeSpec[];
  solutionMode?: boolean;
}

export interface SessionSnapshotResponse {
  sessionId: string;
  state: SimulationState;
  objectives: ObjectiveEvaluation[];
  warnings?: string[];
}

export interface ChaosRequest {
  type: ChaosEventType;
}

export interface ChaosResponse {
  event: ActiveChaosEvent;
  state: SimulationState;
  objectives: ObjectiveEvaluation[];
}

export interface RepairRequest {
  nodeId: string;
}

export interface RepairResponse {
  repaired: boolean;
  node?: CityNode;
  state: SimulationState;
  objectives: ObjectiveEvaluation[];
}

export interface IacGenerateRequest {
  stack: IacStackId;
  stackProfile: StackProfileId;
  missionId: string;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
}

export interface IacGenerateResponse {
  result: GeneratedIacResult;
  allStacks: IacStackOption[];
}

export interface ScaleEstimateRequest {
  input: ScaleEstimateInput;
  nodes?: CityNode[];
  edges?: CityEdge[];
  telemetry?: TelemetrySnapshot;
  baseline?: ScaleBaselineSnapshot;
}

export interface ScaleEstimateResponse {
  isValid: boolean;
  errors?: Record<string, string>;
  firstError?: string;
  result?: ScaleEstimateResult;
  feedback?: ScaleLiveFeedback;
  delta?: ScaleBaselineDelta;
}

export interface SaveDesignResponse {
  saved: boolean;
  design: SavedMissionDesign;
  warnings?: string[];
}

export interface DeleteResponse {
  deleted: boolean;
}

export interface CreateSnapshotRequest {
  title?: string;
  missionId: string;
  stackProfile: StackProfileId;
  gridCols?: number;
  gridRows?: number;
  nodes: BlueprintNodeSpec[];
  edges: BlueprintEdgeSpec[];
  sandboxTraffic?: TrafficMix;
}

export interface CreateSnapshotResponse {
  id: string;
  sharePath: string;
  createdAt: string;
  snapshot: DesignSnapshot;
}

// ============================================================================
// Frontend-Only Canvas & Editor Interaction Types
// ============================================================================

export type EditorTool =
  | { mode: 'select' }
  | { mode: 'place'; kind: NodeKind }
  | { mode: 'connect'; fromNodeId: string | null }
  | { mode: 'delete' };

export interface DockDragState {
  kind: NodeKind;
  clientX: number;
  clientY: number;
}

export interface VisualPacket {
  id: string;
  kind: PacketKind;
  edgeId: string;
  fromNodeId: string;
  toNodeId: string;
  progress: number;
  speed: number;
  cargoBlocks: number;
}

export interface VisualBurst {
  id: string;
  gridX: number;
  gridY: number;
  kind: SimEventKind;
  color: string;
  age: number;
  maxAge: number;
  label?: string;
}

export type HighlightTokenKind =
  | 'plain'
  | 'keyword'
  | 'string'
  | 'comment'
  | 'number'
  | 'type'
  | 'key'
  | 'punctuation';

export interface HighlightToken {
  kind: HighlightTokenKind;
  text: string;
}
