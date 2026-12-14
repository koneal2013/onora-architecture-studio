package sim

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

type flowBundle struct {
	nodeID                     string
	packetKind                 model.PacketKind
	qps                        float64
	latencyMs                  float64
	tailPenaltyMs              float64
	maxPathLoad                float64
	payloadKb                  float64
	passedGateway              bool
	passedSlidingWindowGateway bool
	mitigatedHotKey            bool
	passedWsGateway            bool
	fromChunker                bool
	gopChunked                 bool
	transcoded                 bool
	isCacheAsideHit            bool
	isCdnParallelHit           bool
	prevNodeID                 string
	hops                       int
}

type latencyBucket struct {
	weight    float64
	latencyMs float64
}

type nodeFlowStats struct {
	offeredQps         float64
	weightedDemandQps  float64
	loadRatio          float64
	acceptRatio        float64
	effectiveCapQps    float64
	effectiveLatencyMs float64
	processedQps       float64
	droppedQps         float64
	blockedQps         float64
	cacheHitQps        float64
	cacheMissQps       float64
	chunksCreatedQps   float64
	writeLoadRatio     float64
	nextQueueDepth     float64
}

type flowSolveResult struct {
	nodeStats                        map[string]*nodeFlowStats
	edgeQps                          map[string]float64
	edgeBreakdown                    map[string]map[model.PacketKind]float64
	legitIncomingQps                 float64
	attackIncomingQps                float64
	deliveredQps                     float64
	legitDroppedQps                  float64
	blockedAttackQps                 float64
	leakedAttackQps                  float64
	paymentsIncomingQps              float64
	paymentsDroppedQps               float64
	paymentsPassedGatewayQps         float64
	paymentsPassedSlidingGatewayQps  float64
	writesIncomingQps                float64
	writesDroppedQps                 float64
	totalCacheHitQps                 float64
	totalCacheMissQps                float64
	totalReadAndCelebQps             float64
	cdnEdgeServedStaticQps           float64
	staticIncomingQps                float64
	chunkedTruckQps                  float64
	jammedTruckQps                   float64
	freightIncomingQps               float64
	throughputMbps                   float64
	p50LatencyMs                     float64
	p99LatencyMs                     float64
}

func getCapacityWeightForPacket(node model.CityNode, bundle flowBundle, ctx *graphContext) float64 {
	pk := bundle.packetKind

	switch node.Kind {
	case model.NodeGateway:
		if pk == model.PacketAttack {
			if node.Config.GatewayMode == "sliding-window" {
				return 0.42 / 1.15
			}
			return 0.42
		}
		if pk == model.PacketFreightTruck {
			return 0.9
		}
		return 1.0

	case model.NodeCDN:
		if pk == model.PacketStatic {
			return 1.0
		}
		if pk == model.PacketChunk {
			return 0.5
		}
		return 0.18

	case model.NodeDNS:
		return 0.85

	case model.NodeLoadBalancer:
		if pk == model.PacketAttack {
			return 1.5
		}
		if pk == model.PacketFreightTruck {
			return 1.05
		}
		if pk == model.PacketRealtime && node.Config.LBMode == "l4-network" {
			return 0.8
		}
		return 1.0

	case model.NodeAppServer:
		if pk == model.PacketFreightTruck {
			return 4.0 // Severe unchunked batch upload jam
		}
		if pk == model.PacketRealtime && !bundle.passedWsGateway {
			return 2.0 // HTTP polling overhead without SSE/WS gateway
		}
		if pk == model.PacketAttack {
			return 1.5
		}

		// Little's Law thread-hold efficiency discounts.
		w := 1.0
		if bundle.passedGateway {
			w = 0.8
		}
		hasCache := ctx.hasDirectTargetKind(node.ID, model.NodeCache)
		hasReplica := ctx.hasDirectTargetKind(node.ID, model.NodeReadReplica)
		hasQueue := ctx.hasDirectTargetKind(node.ID, model.NodeQueue)
		hasShard := ctx.hasDirectTargetKind(node.ID, model.NodeShardedDB) ||
			ctx.hasDirectTargetKind(node.ID, model.NodeShardRouter)

		switch pk {
		case model.PacketRead, model.PacketCelebrity:
			if hasCache {
				w *= 0.46
			} else if hasReplica {
				w *= 0.58
			} else if hasShard {
				w *= 0.72
			}
		case model.PacketWrite:
			if hasQueue {
				w *= 0.56
			} else if hasShard {
				w *= 0.65
			}
		case model.PacketPayment:
			if hasQueue {
				w *= 0.76
			}
		}
		return w

	case model.NodeSQLDB:
		if pk == model.PacketFreightTruck {
			return 4.0
		}
		if pk == model.PacketAttack {
			return 1.5
		}
		if pk == model.PacketCelebrity && !bundle.mitigatedHotKey {
			return 3.0 // Hot-key skew
		}
		if pk == model.PacketStatic {
			return 1.6
		}
		w := 1.0
		if pk == model.PacketWrite || pk == model.PacketPayment {
			if node.Config.StorageEngine == "lsm-tree" {
				w *= 1.0 / sqlLSMWriteCapMult
			}
			if pk == model.PacketPayment && bundle.passedGateway {
				if bundle.passedSlidingWindowGateway {
					w *= 0.82 / 1.15
				} else {
					w *= 0.82
				}
			}
		}
		return w

	case model.NodeShardRouter:
		if pk == model.PacketFreightTruck {
			return 2.5
		}
		if pk == model.PacketAttack {
			return 1.4
		}
		return 1.0

	case model.NodeShardedDB:
		if pk == model.PacketFreightTruck {
			return 3.5
		}
		if pk == model.PacketAttack {
			return 1.5
		}
		if pk == model.PacketCelebrity && !bundle.mitigatedHotKey {
			return 3.0 // Hot-partition skew
		}
		w := 1.0
		if (pk == model.PacketWrite || pk == model.PacketPayment) && node.Config.StorageEngine == "lsm-tree" {
			w *= 1.0 / shardLSMWriteCapMult
		}
		if (pk == model.PacketWrite || pk == model.PacketPayment) && node.Config.ShardMode == "key-range" {
			w *= 1.0 / shardKeyRangeWriteCapMult
		}
		return w

	case model.NodeReadReplica:
		if pk == model.PacketFreightTruck {
			return 4.0
		}
		if pk == model.PacketCelebrity && !bundle.mitigatedHotKey {
			return 2.4
		}
		if pk == model.PacketAttack {
			return 1.5
		}
		return 1.0

	case model.NodeCache:
		if pk == model.PacketFreightTruck {
			return 3.5
		}
		if pk == model.PacketAttack {
			return 1.4
		}
		return 1.0

	case model.NodeTranscoder:
		if pk == model.PacketChunk {
			if bundle.gopChunked {
				return 0.92
			}
			return 1.15
		}
		return 1.0

	case model.NodeQueue:
		if pk == model.PacketChunk {
			return 0.85
		}
		return 0.95

	case model.NodeObjectStorage:
		if pk == model.PacketFreightTruck {
			return 2.4
		}
		if pk == model.PacketChunk {
			return 0.8
		}
		return 1.0

	case model.NodeWSGateway:
		if pk == model.PacketRealtime {
			return 1.0
		}
		if pk == model.PacketAttack {
			return 1.5
		}
		return 1.1

	default:
		return 1.0
	}
}

func (e *Engine) getNodeHopLatencyMs(
	node model.CityNode,
	bundle flowBundle,
	stack model.StackProfileId,
	loadRatio float64,
	hasRegionBrownout bool,
) (hopLatencyMs float64, extraTailPenaltyMs float64) {
	base := e.NodeEffectiveLatency(node, stack)
	hop := base
	tail := 0.0

	if node.Kind == model.NodeCDN && bundle.packetKind != model.PacketStatic && bundle.packetKind != model.PacketChunk {
		hop = math.Max(2, base*0.35)
	}

	if node.Kind == model.NodeSQLDB {
		if node.Config.StorageEngine == "lsm-tree" {
			if bundle.packetKind == model.PacketRead || bundle.packetKind == model.PacketCelebrity {
				hop *= sqlLSMReadLatMult
			} else if bundle.packetKind == model.PacketWrite || bundle.packetKind == model.PacketPayment {
				hop = math.Max(1, hop*sqlLSMWriteLatMult)
			}
		}
		if node.Config.ReplicationMode == "sync" &&
			(bundle.packetKind == model.PacketWrite || bundle.packetKind == model.PacketPayment) {
			hop += sqlSyncWriteLatAddMs
		}
	}

	if node.Kind == model.NodeShardedDB {
		if node.Config.StorageEngine == "lsm-tree" {
			if bundle.packetKind == model.PacketRead || bundle.packetKind == model.PacketCelebrity {
				hop *= shardLSMReadLatMult
			} else if bundle.packetKind == model.PacketWrite || bundle.packetKind == model.PacketPayment {
				hop = math.Max(1, hop*shardLSMWriteLatMult)
			}
		}
		if node.Config.ShardMode == "key-range" &&
			(bundle.packetKind == model.PacketRead || bundle.packetKind == model.PacketCelebrity) {
			hop = math.Max(1, hop+shardKeyRangeReadLatDeltaMs)
		}
	}

	if node.Kind == model.NodeAppServer && node.Config.ComputeMode == "serverless" {
		tail += 5
	}

	if node.Kind == model.NodeTranscoder && bundle.packetKind == model.PacketChunk && bundle.gopChunked {
		hop = math.Max(1, hop*0.85)
	}

	if node.Kind == model.NodeCache && node.Config.CacheStrategy == "write-through" {
		hop += 3
	}

	if bundle.passedWsGateway && bundle.packetKind == model.PacketRealtime {
		if node.Kind == model.NodeQueue || node.Kind == model.NodeShardedDB {
			hop = math.Max(3, hop*0.65)
		}
	}

	// Architectural anti-pattern penalties.
	if bundle.packetKind == model.PacketFreightTruck {
		switch node.Kind {
		case model.NodeAppServer, model.NodeSQLDB, model.NodeShardedDB, model.NodeCache, model.NodeReadReplica:
			hop += 45
			tail += 260
		case model.NodeObjectStorage:
			hop += 30
			tail += 150
		}
	}

	if bundle.packetKind == model.PacketCelebrity && !bundle.mitigatedHotKey &&
		(node.Kind == model.NodeSQLDB || node.Kind == model.NodeShardedDB) {
		hop += 35
		tail += 140
	}

	if bundle.packetKind == model.PacketRealtime && !bundle.passedWsGateway && node.Kind == model.NodeAppServer {
		hop += 85
		tail += 65
	}

	// Queuing delay curve: flat <= 0.85, quadratic near saturation, steep above 1.0.
	if loadRatio > 0.85 {
		excess := math.Min(2.0, loadRatio-0.85)
		overOne := math.Max(0, loadRatio-1.0)
		hop += base*excess*excess*2.4 + overOne*28
		tail += excess*42 + overOne*115
	}

	// Health & brownout penalties.
	if node.Status == model.StatusDegraded || node.Status == model.StatusRepairing {
		hop += 35
		tail += 80
	} else if hasRegionBrownout && node.Health <= 50 {
		hop += 28
		tail += 55
	}

	return hop, tail
}

func (e *Engine) buildSourceBundles(nodes []model.CityNode, mix model.TrafficMix) []flowBundle {
	var internetSources, celebSources, allSources []model.CityNode
	for _, n := range nodes {
		if n.Kind == model.NodeInternet {
			internetSources = append(internetSources, n)
		}
		if n.Kind == model.NodeCelebritySource {
			celebSources = append(celebSources, n)
		}
		if e.catalogEntry(n.Kind).IsSource {
			allSources = append(allSources, n)
		}
	}
	if len(allSources) == 0 {
		return nil
	}

	bundles := make([]flowBundle, 0, len(allTrafficMixKinds)*2)
	for _, kind := range allTrafficMixKinds {
		totalQps := trafficMixValue(mix, kind)
		if totalQps <= 0 {
			continue
		}

		var emitters []model.CityNode
		if kind == model.PacketCelebrity && len(celebSources) > 0 {
			emitters = celebSources
		} else if len(internetSources) > 0 {
			emitters = internetSources
		} else {
			emitters = allSources
		}

		perEmitter := totalQps / float64(len(emitters))
		payload := packetPayloadKb[kind]
		for _, src := range emitters {
			bundles = append(bundles, flowBundle{
				nodeID:     src.ID,
				packetKind: kind,
				qps:        perEmitter,
				payloadKb:  payload,
			})
		}
	}
	return bundles
}

func computeWeightedPercentiles(buckets []latencyBucket) (p50 float64, p99 float64) {
	if len(buckets) == 0 {
		return 0, 0
	}
	sorted := make([]latencyBucket, len(buckets))
	copy(sorted, buckets)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].latencyMs < sorted[j].latencyMs
	})

	totalWeight := 0.0
	for _, b := range sorted {
		totalWeight += b.weight
	}
	if totalWeight <= 0 {
		return 0, 0
	}

	target50 := totalWeight * 0.50
	target99 := totalWeight * 0.99

	p50 = sorted[0].latencyMs
	p99 = sorted[len(sorted)-1].latencyMs
	found50 := false
	acc := 0.0
	for _, b := range sorted {
		acc += b.weight
		if !found50 && acc >= target50 {
			p50 = b.latencyMs
			found50 = true
		}
		if acc >= target99 {
			p99 = b.latencyMs
			break
		}
	}
	if p99 < p50 {
		p99 = p50
	}
	return p50, p99
}

func (e *Engine) solveTrafficFlow(
	nodes []model.CityNode,
	edges []model.CityEdge,
	ctx *graphContext,
	mix model.TrafficMix,
	stack model.StackProfileId,
	hasRegionBrownout bool,
	dt float64,
) *flowSolveResult {
	nodeStats := make(map[string]*nodeFlowStats, len(nodes))
	edgeQps := make(map[string]float64, len(edges))
	edgeBreakdown := make(map[string]map[model.PacketKind]float64, len(edges))

	for _, n := range nodes {
		accept := 1.0
		if n.Status == model.StatusDown {
			accept = 0.0
		}
		nodeStats[n.ID] = &nodeFlowStats{
			acceptRatio:        accept,
			effectiveCapQps:    e.NodeEffectiveCapacity(n),
			effectiveLatencyMs: e.NodeEffectiveLatency(n, stack),
			nextQueueDepth:     n.QueueDepth,
		}
	}
	for _, edge := range edges {
		edgeQps[edge.ID] = 0
		edgeBreakdown[edge.ID] = make(map[model.PacketKind]float64)
	}

	recordEdgeFlow := func(edgeID string, pk model.PacketKind, amount float64) {
		if amount <= 1e-6 {
			return
		}
		edgeQps[edgeID] += amount
		if bd, ok := edgeBreakdown[edgeID]; ok {
			bd[pk] += amount
		}
	}

	initialBundles := e.buildSourceBundles(nodes, mix)
	demandWriteQps := make(map[string]float64, len(nodes))

	type passTotals struct {
		deliveredQps                    float64
		legitDroppedQps                 float64
		blockedAttackQps                float64
		leakedAttackQps                 float64
		paymentsDroppedQps              float64
		paymentsPassedGatewayQps        float64
		paymentsPassedSlidingGatewayQps float64
		writesDroppedQps                float64
		totalCacheHitQps                float64
		totalCacheMissQps               float64
		cdnEdgeServedStaticQps          float64
		chunkedTruckQps                 float64
		jammedTruckQps                  float64
		throughputMbps                  float64
		latencyBuckets                  []latencyBucket
	}

	propagate := func(isActual bool, loadHints map[string]float64) passTotals {
		var totals passTotals
		totals.latencyBuckets = make([]latencyBucket, 0, 64)

		recordComplete := func(
			qps, latencyMs, tailPenaltyMs, maxPathLoad, payloadKb float64,
			pk model.PacketKind,
			passedGateway, passedSlidingWindowGateway bool,
		) {
			if !isActual || qps <= 0 {
				return
			}
			totals.deliveredQps += qps
			totals.throughputMbps += (qps * payloadKb * 8.0) / 1000.0
			if pk == model.PacketPayment && passedGateway {
				totals.paymentsPassedGatewayQps += qps
				if passedSlidingWindowGateway {
					totals.paymentsPassedSlidingGatewayQps += qps
				}
			}
			tailMult := 1.12 + math.Max(0, maxPathLoad-0.65)*0.9
			totals.latencyBuckets = append(totals.latencyBuckets,
				latencyBucket{weight: qps * 0.85, latencyMs: latencyMs},
				latencyBucket{weight: qps * 0.15, latencyMs: latencyMs*tailMult + tailPenaltyMs},
			)
		}

		recordDrop := func(node model.CityNode, qps float64, pk model.PacketKind, currentLatencyMs float64, isMildLoadShed bool) {
			if !isActual || qps <= 0 {
				return
			}
			if st, ok := nodeStats[node.ID]; ok {
				st.droppedQps += qps
			}
			if pk == model.PacketAttack {
				totals.leakedAttackQps += qps
				return
			}
			totals.legitDroppedQps += qps
			if pk == model.PacketPayment {
				totals.paymentsDroppedQps += qps
			}
			if pk == model.PacketWrite {
				totals.writesDroppedQps += qps
			}
			dropLat := math.Max(450, currentLatencyMs+350)
			if isMildLoadShed {
				dropLat = currentLatencyMs + 95
			}
			totals.latencyBuckets = append(totals.latencyBuckets, latencyBucket{
				weight:    qps,
				latencyMs: dropLat,
			})
		}

		queue := make([]flowBundle, len(initialBundles), len(initialBundles)*4+16)
		copy(queue, initialBundles)

		for head := 0; head < len(queue); head++ {
			b := queue[head]
			if b.qps <= 1e-6 {
				continue
			}

			node, ok := ctx.nodeMap[b.nodeID]
			if !ok {
				continue
			}
			st, ok := nodeStats[node.ID]
			if !ok {
				continue
			}

			isSource := e.catalogEntry(node.Kind).IsSource
			if b.hops > maxHops {
				recordDrop(node, b.qps, b.packetKind, b.latencyMs, false)
				continue
			}

			if isSource {
				srcFlags := routeFlags{prevNodeID: node.ID}
				routes := selectOutgoingRoutes(e, node, b.packetKind, ctx, srcFlags, loadHints)
				if len(routes) == 0 {
					recordDrop(node, b.qps, b.packetKind, 0, false)
					continue
				}
				if isActual {
					st.processedQps += b.qps
				}
				totalW := sumRouteWeights(routes)
				for _, r := range routes {
					part := b.qps * (r.weight / totalW)
					if isActual {
						recordEdgeFlow(r.edge.ID, b.packetKind, part)
					}
					nextB := b
					nextB.isCacheAsideHit = r.isCacheAsideHit
					nextB.isCdnParallelHit = r.isCdnParallelHit
					nextB.prevNodeID = node.ID
					nextB.nodeID = r.target.ID
					nextB.qps = part
					nextB.hops = b.hops + 1
					queue = append(queue, nextB)
				}
				continue
			}

			capWeight := getCapacityWeightForPacket(node, b, ctx)
			if !isActual {
				st.offeredQps += b.qps
				st.weightedDemandQps += b.qps * capWeight
				if b.packetKind == model.PacketWrite || b.packetKind == model.PacketPayment {
					demandWriteQps[node.ID] += b.qps * capWeight
				}
			}

			survivingQps := b.qps
			if isActual {
				if node.Status == model.StatusDown {
					recordDrop(node, b.qps, b.packetKind, b.latencyMs, false)
					continue
				}
				accepted := b.qps * st.acceptRatio
				overloadDropped := b.qps - accepted
				if overloadDropped > 1e-6 {
					isMild := st.loadRatio <= 1.25 && b.packetKind != model.PacketFreightTruck
					recordDrop(node, overloadDropped, b.packetKind, b.latencyMs+60, isMild)
				}
				survivingQps = accepted
				if survivingQps <= 1e-6 {
					continue
				}
				st.processedQps += survivingQps
			}

			nodeLoad := st.loadRatio
			if loadHints != nil {
				if l, exists := loadHints[node.ID]; exists {
					nodeLoad = l
				}
			}

			hopLat, extraTail := e.getNodeHopLatencyMs(node, b, stack, nodeLoad, hasRegionBrownout)
			nextLat := b.latencyMs + hopLat
			nextTail := b.tailPenaltyMs + extraTail
			nextMaxLoad := math.Max(b.maxPathLoad, nodeLoad)

			nextFlags := routeFlags{
				passedGateway:              b.passedGateway || node.Kind == model.NodeGateway,
				passedSlidingWindowGateway: b.passedSlidingWindowGateway || (node.Kind == model.NodeGateway && node.Config.GatewayMode == "sliding-window"),
				mitigatedHotKey:            b.mitigatedHotKey || node.Kind == model.NodeFanoutWorker || node.Kind == model.NodeCache,
				passedWsGateway:            b.passedWsGateway || node.Kind == model.NodeWSGateway,
				fromChunker:                b.fromChunker || node.Kind == model.NodeChunker,
				gopChunked:                 b.gopChunked || (node.Kind == model.NodeChunker && node.Config.ChunkMode == "gop-video"),
				transcoded:                 b.transcoded || node.Kind == model.NodeTranscoder,
				prevNodeID:                 node.ID,
			}

			pushChild := func(targetID string, pk model.PacketKind, part, lat float64, cacheAsideHit, cdnParallelHit bool) {
				child := b
				child.packetKind = pk
				child.nodeID = targetID
				child.qps = part
				child.latencyMs = lat
				child.tailPenaltyMs = nextTail
				child.maxPathLoad = nextMaxLoad
				child.passedGateway = nextFlags.passedGateway
				child.passedSlidingWindowGateway = nextFlags.passedSlidingWindowGateway
				child.mitigatedHotKey = nextFlags.mitigatedHotKey
				child.passedWsGateway = nextFlags.passedWsGateway
				child.fromChunker = nextFlags.fromChunker
				child.gopChunked = nextFlags.gopChunked
				child.transcoded = nextFlags.transcoded
				child.prevNodeID = nextFlags.prevNodeID
				child.isCacheAsideHit = cacheAsideHit
				child.isCdnParallelHit = cdnParallelHit
				child.hops = b.hops + 1
				queue = append(queue, child)
			}

			// 1. ATTACK handling
			if b.packetKind == model.PacketAttack {
				if node.Kind == model.NodeGateway {
					if isActual {
						st.blockedQps += survivingQps
						totals.blockedAttackQps += survivingQps
					}
					continue
				}
				switch node.Kind {
				case model.NodeLoadBalancer, model.NodeAppServer, model.NodeSQLDB, model.NodeShardedDB,
					model.NodeCache, model.NodeReadReplica, model.NodeObjectStorage:
					routes := selectOutgoingRoutes(e, node, model.PacketAttack, ctx, nextFlags, loadHints)
					if len(routes) == 0 ||
						node.Kind == model.NodeSQLDB ||
						node.Kind == model.NodeShardedDB ||
						node.Kind == model.NodeCache ||
						node.Kind == model.NodeReadReplica ||
						node.Kind == model.NodeObjectStorage {
						if isActual {
							totals.leakedAttackQps += survivingQps
							st.droppedQps += survivingQps
						}
						continue
					}
					totalW := sumRouteWeights(routes)
					for _, r := range routes {
						part := survivingQps * (r.weight / totalW)
						if isActual {
							recordEdgeFlow(r.edge.ID, model.PacketAttack, part)
						}
						pushChild(r.target.ID, model.PacketAttack, part, nextLat, false, false)
					}
					continue
				}
			}

			// 2. FREIGHT TRUCK handling (split at chunker, jam at compute/DB)
			if b.packetKind == model.PacketFreightTruck {
				if node.Kind == model.NodeChunker {
					factor := float64(getChunkFactor(node))
					if isActual {
						totals.chunkedTruckQps += survivingQps
						st.chunksCreatedQps += survivingQps * factor
					}
					chunkRoutes := selectOutgoingRoutes(e, node, model.PacketChunk, ctx, nextFlags, loadHints)
					if len(chunkRoutes) == 0 {
						recordDrop(node, survivingQps, model.PacketChunk, nextLat, false)
						continue
					}
					totalW := sumRouteWeights(chunkRoutes)
					for _, r := range chunkRoutes {
						part := survivingQps * (r.weight / totalW)
						if isActual {
							recordEdgeFlow(r.edge.ID, model.PacketChunk, part*1.4)
						}
						pushChild(r.target.ID, model.PacketChunk, part, nextLat, false, false)
					}
					continue
				}

				switch node.Kind {
				case model.NodeAppServer, model.NodeSQLDB, model.NodeShardedDB, model.NodeCache, model.NodeReadReplica:
					if isActual {
						totals.jammedTruckQps += survivingQps
					}
					if node.Kind == model.NodeCache || node.Kind == model.NodeReadReplica {
						recordDrop(node, survivingQps, model.PacketFreightTruck, nextLat, false)
						continue
					}
					if node.Kind == model.NodeSQLDB || node.Kind == model.NodeShardedDB {
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketFreightTruck, nextFlags.passedGateway, false)
						continue
					}
					// App server: forward downstream if possible, else jam & drop 60%.
					routes := selectOutgoingRoutes(e, node, model.PacketFreightTruck, ctx, nextFlags, loadHints)
					if len(routes) == 0 {
						recordDrop(node, survivingQps*0.6, model.PacketFreightTruck, nextLat, false)
						recordComplete(survivingQps*0.4, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketFreightTruck, nextFlags.passedGateway, false)
						continue
					}
					totalW := sumRouteWeights(routes)
					for _, r := range routes {
						part := survivingQps * (r.weight / totalW)
						if isActual {
							recordEdgeFlow(r.edge.ID, model.PacketFreightTruck, part*2.0)
						}
						pushChild(r.target.ID, model.PacketFreightTruck, part, nextLat, false, false)
					}
					continue

				case model.NodeObjectStorage:
					if isActual {
						totals.jammedTruckQps += survivingQps * 0.5
					}
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketFreightTruck, nextFlags.passedGateway, false)
					continue
				}
			}

			// 3. CHUNK handling (chunker -> queue -> transcoder -> object_storage + S3 trigger)
			if b.packetKind == model.PacketChunk {
				if node.Kind == model.NodeObjectStorage {
					if !b.transcoded {
						pipeRoutes := selectOutgoingRoutes(e, node, model.PacketChunk, ctx, nextFlags, loadHints)
						if len(pipeRoutes) > 0 {
							totalW := sumRouteWeights(pipeRoutes)
							for _, r := range pipeRoutes {
								part := survivingQps * (r.weight / totalW)
								if isActual {
									recordEdgeFlow(r.edge.ID, model.PacketChunk, part)
								}
								pushChild(r.target.ID, model.PacketChunk, part, nextLat, false, false)
							}
							continue
						}
					}
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketChunk, nextFlags.passedGateway, false)
					if isActual {
						for _, ch := range ctx.directTargets[node.ID] {
							if ch.target.Kind == model.NodeCDN {
								recordEdgeFlow(ch.edge.ID, model.PacketChunk, survivingQps*0.6)
							}
						}
					}
					continue
				}

				if node.Kind == model.NodeCDN || node.Kind == model.NodeShardedDB || node.Kind == model.NodeSQLDB {
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketChunk, nextFlags.passedGateway, false)
					continue
				}

				if node.Kind == model.NodeTranscoder {
					routes := selectOutgoingRoutes(e, node, model.PacketChunk, ctx, nextFlags, loadHints)
					if len(routes) == 0 {
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketChunk, nextFlags.passedGateway, false)
						continue
					}
					totalW := sumRouteWeights(routes)
					for _, r := range routes {
						part := survivingQps * (r.weight / totalW)
						if isActual {
							recordEdgeFlow(r.edge.ID, model.PacketChunk, part)
						}
						pushChild(r.target.ID, model.PacketChunk, part, nextLat, false, false)
					}
					continue
				}
			}

			// 4. STATIC handling (CDN edge hit vs origin)
			if b.packetKind == model.PacketStatic {
				if node.Kind == model.NodeCDN {
					if b.isCdnParallelHit {
						if isActual {
							st.cacheHitQps += survivingQps
							totals.cdnEdgeServedStaticQps += survivingQps
						}
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketStatic, nextFlags.passedGateway, false)
						continue
					}

					hitRate := getCdnHitRate(node, nodeLoad)
					hitQps := survivingQps * hitRate
					missQps := survivingQps - hitQps

					if isActual {
						st.cacheHitQps += hitQps
						st.cacheMissQps += missQps
						totals.cdnEdgeServedStaticQps += hitQps
					}
					recordComplete(hitQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketStatic, nextFlags.passedGateway, false)

					if missQps > 1e-6 {
						origRoutes := selectOutgoingRoutes(e, node, model.PacketStatic, ctx, nextFlags, loadHints)
						if len(origRoutes) == 0 {
							recordDrop(node, missQps, model.PacketStatic, nextLat+80, false)
						} else {
							totalW := sumRouteWeights(origRoutes)
							for _, r := range origRoutes {
								part := missQps * (r.weight / totalW)
								if isActual {
									recordEdgeFlow(r.edge.ID, model.PacketStatic, part)
								}
								pushChild(r.target.ID, model.PacketStatic, part, nextLat, false, false)
							}
						}
					}
					continue
				}

				if node.Kind == model.NodeObjectStorage || node.Kind == model.NodeSQLDB || node.Kind == model.NodeShardedDB {
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketStatic, nextFlags.passedGateway, false)
					continue
				}

				if node.Kind == model.NodeAppServer {
					routes := selectOutgoingRoutes(e, node, model.PacketStatic, ctx, nextFlags, loadHints)
					if len(routes) == 0 {
						recordComplete(survivingQps, nextLat+12, nextTail, nextMaxLoad, b.payloadKb, model.PacketStatic, nextFlags.passedGateway, false)
						continue
					}
				}
			}

			// 5. CACHE handling (read & celebrity hits; writes/payments pass through)
			if node.Kind == model.NodeCache {
				if b.packetKind == model.PacketRead || b.packetKind == model.PacketCelebrity {
					if b.isCacheAsideHit {
						if isActual {
							st.cacheHitQps += survivingQps
							totals.totalCacheHitQps += survivingQps
						}
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, b.packetKind, nextFlags.passedGateway, false)
						continue
					}

					hitRate := getCacheHitRate(node, nodeLoad)
					if b.packetKind == model.PacketCelebrity {
						hitRate = math.Min(0.88, hitRate+0.04)
					}
					hitQps := survivingQps * hitRate
					missQps := survivingQps - hitQps

					if isActual {
						st.cacheHitQps += hitQps
						st.cacheMissQps += missQps
						totals.totalCacheHitQps += hitQps
						totals.totalCacheMissQps += missQps
					}
					recordComplete(hitQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, b.packetKind, nextFlags.passedGateway, false)

					if missQps > 1e-6 {
						dbRoutes := selectOutgoingRoutes(e, node, b.packetKind, ctx, nextFlags, loadHints)
						if len(dbRoutes) == 0 {
							recordDrop(node, missQps, b.packetKind, nextLat+60, false)
						} else {
							totalW := sumRouteWeights(dbRoutes)
							for _, r := range dbRoutes {
								part := missQps * (r.weight / totalW)
								if isActual {
									recordEdgeFlow(r.edge.ID, b.packetKind, part)
								}
								pushChild(r.target.ID, b.packetKind, part, nextLat, false, false)
							}
						}
					}
					continue
				}

				if b.packetKind == model.PacketRealtime {
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketRealtime, nextFlags.passedGateway, false)
					continue
				}

				passRoutes := selectOutgoingRoutes(e, node, b.packetKind, ctx, nextFlags, loadHints)
				if len(passRoutes) == 0 {
					recordDrop(node, survivingQps, b.packetKind, nextLat, false)
					continue
				}
				totalW := sumRouteWeights(passRoutes)
				for _, r := range passRoutes {
					part := survivingQps * (r.weight / totalW)
					if isActual {
						recordEdgeFlow(r.edge.ID, b.packetKind, part)
					}
					pushChild(r.target.ID, b.packetKind, part, nextLat+4, false, false)
				}
				continue
			}

			// 6. FAN-OUT WORKER handling (celebrity mitigation & pre-materialized feed cache)
			if node.Kind == model.NodeFanoutWorker && b.packetKind == model.PacketCelebrity {
				routes := selectOutgoingRoutes(e, node, model.PacketCelebrity, ctx, nextFlags, loadHints)
				if len(routes) == 0 {
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketCelebrity, nextFlags.passedGateway, false)
					continue
				}
				var cacheRoutes []weightedRoute
				for _, r := range routes {
					if r.target.Kind == model.NodeCache {
						cacheRoutes = append(cacheRoutes, r)
					}
				}
				hasDownstreamCache := len(cacheRoutes) > 0
				absorbShare := 0.72
				activeRoutes := routes
				if hasDownstreamCache {
					absorbShare = 0.38
					activeRoutes = cacheRoutes
				}
				absorbed := survivingQps * absorbShare
				forwarded := survivingQps - absorbed
				recordComplete(absorbed, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketCelebrity, nextFlags.passedGateway, false)

				totalW := sumRouteWeights(activeRoutes)
				for _, r := range activeRoutes {
					part := forwarded * (r.weight / totalW)
					if isActual {
						recordEdgeFlow(r.edge.ID, model.PacketCelebrity, part)
					}
					pushChild(r.target.ID, model.PacketCelebrity, part, nextLat, false, false)
				}
				continue
			}

			// 7. READ REPLICA handling (read/celebrity ok; write/payment dropped!)
			if node.Kind == model.NodeReadReplica {
				if b.packetKind == model.PacketWrite || b.packetKind == model.PacketPayment {
					recordDrop(node, survivingQps, b.packetKind, nextLat, false)
					continue
				}
				recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, b.packetKind, nextFlags.passedGateway, false)
				continue
			}

			// 8. SQL_DB & SHARDED_DB handling (primary durable terminals + 70% read offload + WAL/CDC)
			if node.Kind == model.NodeSQLDB || node.Kind == model.NodeShardedDB {
				if node.Kind == model.NodeSQLDB &&
					(b.packetKind == model.PacketRead || b.packetKind == model.PacketCelebrity) {
					var replicas []directTarget
					for _, ch := range ctx.directTargets[node.ID] {
						if ch.target.Kind == model.NodeReadReplica {
							replicas = append(replicas, ch)
						}
					}
					if len(replicas) > 0 {
						healthyReplicas := filterHealthyFailover(replicas)
						offload := survivingQps * 0.70
						local := survivingQps - offload
						recordComplete(local, nextLat, nextTail, nextMaxLoad, b.payloadKb, b.packetKind, nextFlags.passedGateway, false)

						repRoutes := weightByCapacity(e, healthyReplicas, nil)
						repW := sumRouteWeights(repRoutes)
						for _, r := range repRoutes {
							part := offload * (r.weight / repW)
							if isActual {
								recordEdgeFlow(r.edge.ID, b.packetKind, part)
							}
							pushChild(r.target.ID, b.packetKind, part, nextLat, false, false)
						}
						continue
					}
				}

				recordComplete(
					survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb,
					b.packetKind, nextFlags.passedGateway, nextFlags.passedSlidingWindowGateway,
				)

				if isActual && (b.packetKind == model.PacketWrite || b.packetKind == model.PacketPayment) {
					for _, ch := range ctx.directTargets[node.ID] {
						if ch.target.Kind == model.NodeReadReplica || ch.target.Kind == model.NodeQueue {
							recordEdgeFlow(ch.edge.ID, b.packetKind, survivingQps*0.6)
						}
					}
				}
				continue
			}

			// 9. WS_GATEWAY, QUEUE, FANOUT_WORKER realtime leaf completion
			if b.packetKind == model.PacketRealtime {
				switch node.Kind {
				case model.NodeWSGateway:
					if routes := selectOutgoingRoutes(e, node, model.PacketRealtime, ctx, nextFlags, loadHints); len(routes) == 0 {
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketRealtime, nextFlags.passedGateway, false)
						continue
					}
				case model.NodeQueue:
					if routes := selectOutgoingRoutes(e, node, model.PacketRealtime, ctx, nextFlags, loadHints); len(routes) == 0 && nextFlags.passedWsGateway {
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketRealtime, nextFlags.passedGateway, false)
						continue
					}
				case model.NodeFanoutWorker:
					if routes := selectOutgoingRoutes(e, node, model.PacketRealtime, ctx, nextFlags, loadHints); len(routes) == 0 {
						recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, model.PacketRealtime, nextFlags.passedGateway, false)
						continue
					}
				}
			}

			// 10. OBJECT_STORAGE terminal completion (rejects payment)
			if node.Kind == model.NodeObjectStorage {
				if b.packetKind == model.PacketPayment {
					recordDrop(node, survivingQps, model.PacketPayment, nextLat, false)
				} else {
					recordComplete(survivingQps, nextLat, nextTail, nextMaxLoad, b.payloadKb, b.packetKind, nextFlags.passedGateway, false)
				}
				continue
			}

			// 11. Generic smart forwarding
			routes := selectOutgoingRoutes(e, node, b.packetKind, ctx, nextFlags, loadHints)
			if len(routes) == 0 {
				recordDrop(node, survivingQps, b.packetKind, nextLat, false)
				continue
			}

			// Side-branch Transactional Outbox queues on app_server
			if isActual && node.Kind == model.NodeAppServer &&
				(b.packetKind == model.PacketPayment || b.packetKind == model.PacketWrite) {
				for _, ch := range ctx.directTargets[node.ID] {
					if ch.target.Kind == model.NodeQueue && ctx.isLeafForKinds(ch.target.ID, writeDBKinds) {
						recordEdgeFlow(ch.edge.ID, b.packetKind, survivingQps*0.45)
					}
				}
			}

			// Side-branch event bus queue on ws_gateway
			if isActual && node.Kind == model.NodeWSGateway && b.packetKind == model.PacketRealtime {
				for _, ch := range ctx.directTargets[node.ID] {
					if ch.target.Kind == model.NodeQueue {
						alreadyRouted := false
						for _, r := range routes {
							if r.edge.ID == ch.edge.ID {
								alreadyRouted = true
								break
							}
						}
						if !alreadyRouted {
							recordEdgeFlow(ch.edge.ID, model.PacketRealtime, survivingQps*0.4)
						}
					}
				}
			}

			totalW := sumRouteWeights(routes)
			for _, r := range routes {
				part := survivingQps * (r.weight / totalW)
				if isActual {
					recordEdgeFlow(r.edge.ID, b.packetKind, part)
					if r.isCacheAsideMiss && r.cacheAsideCacheNodeID != "" {
						if cacheSt, exists := nodeStats[r.cacheAsideCacheNodeID]; exists {
							cacheSt.cacheMissQps += part
						}
						totals.totalCacheMissQps += part
					}
				}
				pushChild(r.target.ID, b.packetKind, part, nextLat, r.isCacheAsideHit, r.isCdnParallelHit)
			}
		}

		return totals
	}

	// Pass 1: Demand propagation
	propagate(false, nil)

	// Compute loadRatio, queue burst absorption, and acceptRatio for every node
	loadHints := make(map[string]float64, len(nodes))
	for _, n := range nodes {
		st := nodeStats[n.ID]
		cat := e.catalogEntry(n.Kind)

		if cat.IsSource {
			st.loadRatio = 0
			st.acceptRatio = 1
			st.nextQueueDepth = 0
			loadHints[n.ID] = 0
			continue
		}

		if n.Kind == model.NodeMonitor {
			monitoredRatio := clampFloat(float64(len(nodes))/24.0, 0.08, 0.65)
			if n.Status == model.StatusDown {
				st.loadRatio = 0
				st.acceptRatio = 0
			} else {
				st.loadRatio = monitoredRatio
				st.acceptRatio = 1
			}
			st.nextQueueDepth = 0
			loadHints[n.ID] = st.loadRatio
			continue
		}

		effCap := st.effectiveCapQps
		if effCap <= 0 {
			if st.weightedDemandQps > 0 {
				st.loadRatio = 2.0
			} else {
				st.loadRatio = 0
			}
			st.acceptRatio = 0
			st.nextQueueDepth = 0
			loadHints[n.ID] = st.loadRatio
			continue
		}

		rawLoad := st.weightedDemandQps / effCap
		st.loadRatio = clampFloat(rawLoad, 0, 2.0)
		st.writeLoadRatio = clampFloat(demandWriteQps[n.ID]/effCap, 0, 2.0)
		loadHints[n.ID] = st.loadRatio

		maxQueue := e.nodeMaxQueue(n)
		if rawLoad <= 1.0 {
			st.acceptRatio = 1.0
			drainRate := math.Max(15, (effCap-st.weightedDemandQps)*0.8)
			st.nextQueueDepth = math.Max(0, n.QueueDepth-drainRate*dt)
		} else if n.Kind == model.NodeQueue && n.QueueDepth < maxQueue {
			// Durable Job Queue absorbs bursts: 35% (task-queue) vs 45% (event-log).
			overflowQps := st.weightedDemandQps - effCap
			room := math.Max(0, maxQueue-n.QueueDepth)
			absorbMult := 0.35
			if n.Config.QueueMode == "event-log" {
				absorbMult = 0.45
			}
			dtSafe := math.Max(dt, 0.016)
			absorbedQps := math.Min(overflowQps, math.Min(effCap*absorbMult, room/dtSafe))
			st.nextQueueDepth = math.Min(maxQueue, n.QueueDepth+absorbedQps*dt)
			st.acceptRatio = clampFloat((effCap+absorbedQps)/st.weightedDemandQps, 0.05, 1.0)
		} else {
			overflowQps := st.weightedDemandQps - effCap
			st.nextQueueDepth = math.Min(maxQueue, n.QueueDepth+overflowQps*dt*0.45)
			st.acceptRatio = clampFloat(1.0/rawLoad, 0.02, 1.0)
		}
	}

	// Pass 2: Actual flow, latency buckets, drops, and edge breakdowns
	actual := propagate(true, loadHints)

	// Gently illuminate decorative telemetry links into active monitor nodes.
	for _, edge := range edges {
		if edge.Severed {
			continue
		}
		toNode, okTo := ctx.nodeMap[edge.To]
		fromNode, okFrom := ctx.nodeMap[edge.From]
		if okTo && okFrom && toNode.Kind == model.NodeMonitor &&
			toNode.Status != model.StatusDown && fromNode.Status != model.StatusDown {
			if edgeQps[edge.ID] < 25 {
				delta := 25 - edgeQps[edge.ID]
				recordEdgeFlow(edge.ID, model.PacketRead, delta)
			}
		}
	}

	legitIncoming := mix.Read + mix.Write + mix.Static + mix.FreightTruck + mix.Realtime + mix.Celebrity + mix.Payment
	p50, p99 := computeWeightedPercentiles(actual.latencyBuckets)

	return &flowSolveResult{
		nodeStats:                       nodeStats,
		edgeQps:                         edgeQps,
		edgeBreakdown:                   edgeBreakdown,
		legitIncomingQps:                legitIncoming,
		attackIncomingQps:               mix.Attack,
		deliveredQps:                    actual.deliveredQps,
		legitDroppedQps:                 actual.legitDroppedQps,
		blockedAttackQps:                actual.blockedAttackQps,
		leakedAttackQps:                 actual.leakedAttackQps,
		paymentsIncomingQps:             mix.Payment,
		paymentsDroppedQps:              actual.paymentsDroppedQps,
		paymentsPassedGatewayQps:        actual.paymentsPassedGatewayQps,
		paymentsPassedSlidingGatewayQps: actual.paymentsPassedSlidingGatewayQps,
		writesIncomingQps:               mix.Write,
		writesDroppedQps:                actual.writesDroppedQps,
		totalCacheHitQps:                actual.totalCacheHitQps,
		totalCacheMissQps:               actual.totalCacheMissQps,
		totalReadAndCelebQps:            mix.Read + mix.Celebrity,
		cdnEdgeServedStaticQps:          actual.cdnEdgeServedStaticQps,
		staticIncomingQps:               mix.Static,
		chunkedTruckQps:                 actual.chunkedTruckQps,
		jammedTruckQps:                  actual.jammedTruckQps,
		freightIncomingQps:              mix.FreightTruck,
		throughputMbps:                  actual.throughputMbps,
		p50LatencyMs:                    p50,
		p99LatencyMs:                    p99,
	}
}

// fractionalCarry converts a continuous per-tick rate increment (qps*dt) into an
// unbiased int64 delta using a deterministic golden-ratio Weyl sequence, so small
// rates never silently truncate to 0 at 25 Hz.
func fractionalCarry(inc float64, tickSeed int64, salt uint64) int64 {
	if inc <= 0 {
		return 0
	}
	whole := int64(math.Floor(inc))
	frac := inc - float64(whole)
	if frac <= 1e-9 {
		return whole
	}
	const phi = 0.6180339887498949
	offset := math.Mod(float64(salt%997)/997.0, 1.0)
	u := math.Mod(float64(tickSeed+1)*phi+offset, 1.0)
	if u < frac {
		return whole + 1
	}
	return whole
}

func stringSalt(s string, channel uint64) uint64 {
	var h uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
	}
	return h ^ (channel * 2654435761)
}

func (e *Engine) applyEdgeTelemetry(edges []model.CityEdge, ctx *graphContext, flow *flowSolveResult) {
	allKinds := model.AllPacketKinds()
	for i := range edges {
		edge := &edges[i]
		if edge.Severed {
			edge.EdgeQps = 0
			edge.Utilization = 0
			edge.ActivePackets = 0
			edge.DominantPacketKind = ""
			edge.PacketBreakdown = nil
			continue
		}

		qps := flow.edgeQps[edge.ID]
		toNode, hasTo := ctx.nodeMap[edge.To]
		nominalEdgeCap := 180.0
		if hasTo {
			nominalEdgeCap = math.Max(80, e.NodeEffectiveCapacity(toNode)*0.9)
		}

		edge.EdgeQps = round1(qps)
		edge.Utilization = round3(clampFloat(qps/nominalEdgeCap, 0, 1))
		if qps > 0.1 {
			edge.ActivePackets = clampInt(int(math.Round(math.Pow(qps, 0.5)*0.6)), 1, 24)
		} else {
			edge.ActivePackets = 0
		}

		rawBD := flow.edgeBreakdown[edge.ID]
		var cleanBD map[model.PacketKind]float64
		var dominant model.PacketKind
		maxKindQps := 0.0
		for _, pk := range allKinds {
			v := rawBD[pk]
			if v <= 0.05 {
				continue
			}
			if cleanBD == nil {
				cleanBD = make(map[model.PacketKind]float64)
			}
			cleanBD[pk] = round1(v)
			if v > maxKindQps {
				maxKindQps = v
				dominant = pk
			}
		}
		edge.PacketBreakdown = cleanBD
		edge.DominantPacketKind = dominant
	}
}

func (e *Engine) stepNodeHealthAndCounters(
	nodes []model.CityNode,
	flow *flowSolveResult,
	stack model.StackProfileId,
	hasHealthyMonitor bool,
	healthyMonitorCount int,
	dt float64,
	prevElapsed float64,
) (newlyRepaired int, events []model.SimEvent) {
	nowMs := time.Now().UnixMilli()
	tickSeed := int64(math.Round(prevElapsed / math.Max(dt, 0.01)))
	emitPeriodic := int(math.Floor((prevElapsed+dt)/0.8)) > int(math.Floor(prevElapsed/0.8))

	for i := range nodes {
		node := &nodes[i]
		st := flow.nodeStats[node.ID]
		cat := e.catalogEntry(node.Kind)

		node.PulseIntensity = math.Max(0, node.PulseIntensity-dt*2.6)

		if st != nil {
			node.LoadRatio = round3(st.loadRatio)
			node.AcceptRatio = round3(st.acceptRatio)
			node.OfferedQps = round1(st.offeredQps)
			node.EffectiveCapQps = round1(st.effectiveCapQps)
			node.EffectiveLatMs = round1(st.effectiveLatencyMs)
			node.QueueDepth = math.Round(st.nextQueueDepth)
			node.ProcessedCount += fractionalCarry(st.processedQps*dt, tickSeed, stringSalt(node.ID, 1))
			node.DroppedCount += fractionalCarry(st.droppedQps*dt, tickSeed, stringSalt(node.ID, 2))
			node.BlockedCount += fractionalCarry(st.blockedQps*dt, tickSeed, stringSalt(node.ID, 3))
			node.CacheHits += fractionalCarry(st.cacheHitQps*dt, tickSeed, stringSalt(node.ID, 4))
			node.CacheMisses += fractionalCarry(st.cacheMissQps*dt, tickSeed, stringSalt(node.ID, 5))
			node.ChunksCreated += fractionalCarry(st.chunksCreatedQps*dt, tickSeed, stringSalt(node.ID, 6))

			if emitPeriodic && !cat.IsSource {
				if st.chunksCreatedQps > 1 {
					events = append(events, model.SimEvent{
						ID:          e.nextID("ev"),
						Kind:        model.EventSplit,
						NodeID:      node.ID,
						GridX:       node.GridX,
						GridY:       node.GridY,
						Label:       fmt.Sprintf("%dx SPLIT", getChunkFactor(*node)),
						TimestampMs: nowMs,
					})
				}
				if st.blockedQps > 1 {
					events = append(events, model.SimEvent{
						ID:          e.nextID("ev"),
						Kind:        model.EventBlock,
						NodeID:      node.ID,
						GridX:       node.GridX,
						GridY:       node.GridY,
						Label:       "BLOCKED",
						TimestampMs: nowMs,
					})
				}
				if st.droppedQps > 2 && node.Status != model.StatusDown {
					events = append(events, model.SimEvent{
						ID:          e.nextID("ev"),
						Kind:        model.EventDrop,
						NodeID:      node.ID,
						GridX:       node.GridX,
						GridY:       node.GridY,
						Label:       "DROP",
						TimestampMs: nowMs,
					})
				}
				if st.cacheHitQps > 5 {
					hitLabel := "HIT"
					if node.Kind == model.NodeCDN {
						hitLabel = "EDGE HIT"
					}
					events = append(events, model.SimEvent{
						ID:          e.nextID("ev"),
						Kind:        model.EventCacheHit,
						NodeID:      node.ID,
						GridX:       node.GridX,
						GridY:       node.GridY,
						Label:       hitLabel,
						TimestampMs: nowMs,
					})
				}
			}
		}

		if cat.IsSource {
			node.Health = 100
			node.Status = model.StatusHealthy
			node.RepairProgress = 0
			continue
		}

		// 1. Currently repairing (auto-reboot or monitor auto-heal).
		if node.Status == model.StatusRepairing {
			rate := 0.15
			if hasHealthyMonitor {
				rate = 0.28 + math.Min(0.12, float64(healthyMonitorCount-1)*0.06)
			}
			node.RepairProgress = math.Min(1.0, node.RepairProgress+rate*dt)
			node.Health = math.Max(node.Health, math.Round(node.RepairProgress*100))

			if node.RepairProgress >= 1.0 {
				node.Status = model.StatusHealthy
				node.Health = 100
				node.RepairProgress = 0
				node.PulseIntensity = 1.0
				newlyRepaired++
				events = append(events, model.SimEvent{
					ID:          e.nextID("ev"),
					Kind:        model.EventRepair,
					NodeID:      node.ID,
					GridX:       node.GridX,
					GridY:       node.GridY,
					Label:       "ONLINE",
					Detail:      fmt.Sprintf("%s recovered to healthy", nodeDisplayName(e, *node)),
					TimestampMs: nowMs,
				})
			}
			node.EffectiveCapQps = round1(e.NodeEffectiveCapacity(*node))
			node.EffectiveLatMs = round1(e.NodeEffectiveLatency(*node, stack))
			continue
		}

		// 2. Currently down -> transition into automatic recovery.
		if node.Status == model.StatusDown || node.Health <= 0 {
			node.Health = 0
			node.LoadRatio = 0
			node.Status = model.StatusRepairing
			if hasHealthyMonitor && node.Kind != model.NodeMonitor {
				node.RepairProgress = 0.05
				node.PulseIntensity = 0.85
				events = append(events, model.SimEvent{
					ID:          e.nextID("ev"),
					Kind:        model.EventRepair,
					NodeID:      node.ID,
					GridX:       node.GridX,
					GridY:       node.GridY,
					Label:       "AUTO-HEAL",
					Detail:      fmt.Sprintf("Watchdog initiated auto-heal for %s", nodeDisplayName(e, *node)),
					TimestampMs: nowMs,
				})
			} else {
				node.RepairProgress = 0.02
				node.PulseIntensity = 0.65
				events = append(events, model.SimEvent{
					ID:          e.nextID("ev"),
					Kind:        model.EventRepair,
					NodeID:      node.ID,
					GridX:       node.GridX,
					GridY:       node.GridY,
					Label:       "REBOOTING",
					Detail:      fmt.Sprintf("%s rebooting after crash", nodeDisplayName(e, *node)),
					TimestampMs: nowMs,
				})
			}
			node.EffectiveCapQps = round1(e.NodeEffectiveCapacity(*node))
			node.EffectiveLatMs = round1(e.NodeEffectiveLatency(*node, stack))
			continue
		}

		// 3. Active node: overload heat drain down to 40% floor, cools when <= 1.0 load.
		load := node.LoadRatio
		if load > 1.15 {
			excess := math.Min(1.5, load-1.15)
			heatShield := 1.0
			if hasHealthyMonitor {
				heatShield = 0.58
			}
			damagePerSec := (4.2 + excess*10.5) * heatShield
			node.Health = math.Max(40, node.Health-damagePerSec*dt)
		} else if load <= 1.0 && node.Health < 100 {
			coolRate := 8.5
			if hasHealthyMonitor {
				coolRate = 14.0
			}
			node.Health = math.Min(100, node.Health+coolRate*dt)
		}

		if load > 1.15 {
			node.Status = model.StatusStressed
		} else if node.Health < 35 {
			node.Status = model.StatusDegraded
		} else {
			node.Status = model.StatusHealthy
		}
		node.EffectiveCapQps = round1(e.NodeEffectiveCapacity(*node))
		node.EffectiveLatMs = round1(e.NodeEffectiveLatency(*node, stack))
	}

	return newlyRepaired, events
}

// detectSpofNodes flags any sole non-down app_server, load_balancer, or un-replicated
// sql_db carrying >30% of legitimate incoming QPS.
func detectSpofNodes(nodes []model.CityNode, flow *flowSolveResult) []string {
	spofs := make([]string, 0, 3)
	if flow.legitIncomingQps <= 0 {
		return spofs
	}
	threshold := flow.legitIncomingQps * 0.30

	var appServers, loadBalancers, sqlDBs []model.CityNode
	hasReplicaOrShard := false
	for _, n := range nodes {
		if n.Status == model.StatusDown {
			continue
		}
		switch n.Kind {
		case model.NodeAppServer:
			appServers = append(appServers, n)
		case model.NodeLoadBalancer:
			loadBalancers = append(loadBalancers, n)
		case model.NodeSQLDB:
			sqlDBs = append(sqlDBs, n)
		case model.NodeReadReplica, model.NodeShardedDB:
			hasReplicaOrShard = true
		}
	}

	offered := func(id string) float64 {
		if st, ok := flow.nodeStats[id]; ok {
			return st.offeredQps
		}
		return 0
	}

	if len(appServers) == 1 && offered(appServers[0].ID) > threshold {
		spofs = append(spofs, appServers[0].ID)
	}
	if len(loadBalancers) == 1 && offered(loadBalancers[0].ID) > threshold {
		spofs = append(spofs, loadBalancers[0].ID)
	}
	if len(sqlDBs) == 1 && !hasReplicaOrShard && offered(sqlDBs[0].ID) > threshold {
		spofs = append(spofs, sqlDBs[0].ID)
	}
	return spofs
}

func (e *Engine) findBottleneckNodeID(nodes []model.CityNode) string {
	var worstID string
	worstScore := 0.0
	for _, n := range nodes {
		if e.catalogEntry(n.Kind).IsSource || n.Kind == model.NodeMonitor {
			continue
		}
		score := n.LoadRatio
		switch n.Status {
		case model.StatusDown:
			score = 5.0
		case model.StatusDegraded:
			score = math.Max(score, 3.0)
		case model.StatusRepairing:
			score = math.Max(score, 2.2)
		}
		if score > worstScore && score >= 0.78 {
			worstScore = score
			worstID = n.ID
		}
	}
	return worstID
}

func (e *Engine) computeTelemetrySnapshot(
	prev model.TelemetrySnapshot,
	nodes []model.CityNode,
	flow *flowSolveResult,
	mission model.MissionDefinition,
	stack model.StackProfileId,
	hasHealthyMonitor bool,
	newlyRepaired int,
	dt float64,
	snapImmediate bool,
) model.TelemetrySnapshot {
	isFirstTick := prev.ElapsedSec <= 0
	elapsedSec := prev.ElapsedSec + dt
	instant := isFirstTick || snapImmediate
	smoothAlpha := 1.0
	if !instant {
		smoothAlpha = 1.0 - math.Exp(-dt*6.0)
	}
	blend := func(prevVal, nextVal float64) float64 {
		if instant {
			return nextVal
		}
		return prevVal + (nextVal-prevVal)*smoothAlpha
	}

	incomingQps := flow.legitIncomingQps + flow.attackIncomingQps
	deliveredQps := flow.deliveredQps
	droppedQps := flow.legitDroppedQps + flow.leakedAttackQps*0.5
	blockedAttackQps := flow.blockedAttackQps
	rawSmoothedLeaked := blend(prev.LeakedAttackQps, flow.leakedAttackQps)
	leakedAttackQps := round3(rawSmoothedLeaked)
	if flow.leakedAttackQps == 0 && rawSmoothedLeaked < 0.02 {
		leakedAttackQps = 0
	}

	// Error & Availability %
	rawErrorRatePct := 0.0
	if flow.legitIncomingQps > 0 || flow.attackIncomingQps > 0 {
		denom := math.Max(flow.legitIncomingQps, 0.001)
		legitDropRatio := flow.legitDroppedQps / denom
		attackLeakPenalty := 0.0
		if flow.leakedAttackQps > 0 {
			attackLeakPenalty = math.Min(0.45, (flow.leakedAttackQps/(denom+flow.leakedAttackQps))*0.85)
		}
		rawErrorRatePct = clampFloat((legitDropRatio+attackLeakPenalty)*100.0, 0, 100)
	}
	rawAvailPct := clampFloat(100.0-rawErrorRatePct, 0, 100)

	errorRatePct := round2(blend(prev.ErrorRatePct, rawErrorRatePct))
	availabilityPct := round2(clampFloat(blend(prev.AvailabilityPct, rawAvailPct), 0, 100))

	p50LatencyMs := round1(blend(prev.P50LatencyMs, flow.p50LatencyMs))
	p99LatencyMs := round1(blend(prev.P99LatencyMs, flow.p99LatencyMs))

	// Specialized architecture ratios
	rawCacheHitPct := 0.0
	if flow.totalReadAndCelebQps > 0 {
		denom := math.Max(flow.totalReadAndCelebQps, math.Max(flow.totalCacheHitQps+flow.totalCacheMissQps, 0.001))
		rawCacheHitPct = clampFloat((flow.totalCacheHitQps/denom)*100.0, 0, 100)
	}
	cacheHitRatePct := round1(blend(prev.CacheHitRatePct, rawCacheHitPct))

	rawCdnOffloadPct := 0.0
	if flow.staticIncomingQps > 0 {
		rawCdnOffloadPct = clampFloat((flow.cdnEdgeServedStaticQps/flow.staticIncomingQps)*100.0, 0, 100)
	}
	cdnOffloadPct := round1(blend(prev.CdnOffloadPct, rawCdnOffloadPct))

	rawChunkedFreightPct := 0.0
	if flow.freightIncomingQps > 0 {
		rawChunkedFreightPct = clampFloat((flow.chunkedTruckQps/flow.freightIncomingQps)*100.0, 0, 100)
	}
	chunkedFreightPct := round1(blend(prev.ChunkedFreightPct, rawChunkedFreightPct))

	// Replication lag (async sql_db + read_replica => 25-65ms; sync => 0ms)
	var activeSQLDBs, activeReplicas []model.CityNode
	activeDataCount := 0
	downedDataCount := 0
	hasSyncSQL := false
	hasShardedActive := false
	hasQueue := false
	hasSlidingGW := false
	hasGateway := false
	hasLB := false
	activeFaults := 0
	stressedCount := 0
	maxLoadRatio := 0.0
	totalCost := 0.0

	for _, n := range nodes {
		totalCost += e.NodeHourlyCost(n, stack)
		if n.Status == model.StatusDown || n.Status == model.StatusDegraded {
			activeFaults++
		}
		if n.Status == model.StatusStressed {
			stressedCount++
		}
		if !e.catalogEntry(n.Kind).IsSource && n.Kind != model.NodeMonitor {
			if n.LoadRatio > maxLoadRatio {
				maxLoadRatio = n.LoadRatio
			}
		}

		isDown := n.Status == model.StatusDown
		switch n.Kind {
		case model.NodeSQLDB:
			if isDown {
				downedDataCount++
			} else {
				activeDataCount++
				activeSQLDBs = append(activeSQLDBs, n)
				if n.Config.ReplicationMode == "sync" {
					hasSyncSQL = true
				}
			}
		case model.NodeShardedDB:
			if isDown {
				downedDataCount++
			} else {
				activeDataCount++
				hasShardedActive = true
			}
		case model.NodeObjectStorage:
			if isDown {
				downedDataCount++
			} else {
				activeDataCount++
			}
		case model.NodeReadReplica:
			if !isDown {
				activeReplicas = append(activeReplicas, n)
			}
		case model.NodeQueue:
			if !isDown {
				hasQueue = true
			}
		case model.NodeGateway:
			if !isDown {
				hasGateway = true
				if n.Config.GatewayMode == "sliding-window" {
					hasSlidingGW = true
				}
			}
		case model.NodeLoadBalancer:
			if !isDown {
				hasLB = true
			}
		}
	}

	rawRepLag := 0.0
	if len(activeReplicas) > 0 && len(activeSQLDBs) > 0 {
		allSync := true
		maxWriteLoad := 0.0
		for _, db := range activeSQLDBs {
			if db.Config.ReplicationMode != "sync" {
				allSync = false
			}
			if st, ok := flow.nodeStats[db.ID]; ok && st.writeLoadRatio > maxWriteLoad {
				maxWriteLoad = st.writeLoadRatio
			}
		}
		if !allSync {
			rawRepLag = 25.0 + math.Min(40.0, maxWriteLoad*35.0)
		}
	}
	replicationLagMs := round1(blend(prev.ReplicationLagMs, rawRepLag))

	// Durability %
	rawDurability := 55.0
	if activeDataCount > 0 {
		rawDurability = 98.2
	}
	if hasSyncSQL {
		rawDurability += 1.5
	}
	if len(activeReplicas) > 0 || hasShardedActive {
		rawDurability += 0.5
	}
	if hasQueue {
		rawDurability += 0.25
	}
	if hasSlidingGW {
		rawDurability += 0.15
	}
	if flow.paymentsIncomingQps > 0 && flow.paymentsPassedGatewayQps > 0 {
		idempRatio := clampFloat(flow.paymentsPassedGatewayQps/flow.paymentsIncomingQps, 0, 1)
		slidingRatio := clampFloat(flow.paymentsPassedSlidingGatewayQps/flow.paymentsIncomingQps, 0, 1)
		rawDurability += idempRatio * 0.45 * (1.0 + 0.15*slidingRatio)
	}
	if flow.writesIncomingQps > 0 {
		rawDurability -= (flow.writesDroppedQps / flow.writesIncomingQps) * 20.0
	}
	if flow.paymentsIncomingQps > 0 {
		rawDurability -= (flow.paymentsDroppedQps / flow.paymentsIncomingQps) * 35.0
	}
	rawDurability -= float64(downedDataCount) * 3.0
	rawDurability = clampFloat(rawDurability, 0, 99.99)
	durabilityPct := round2(blend(prev.DurabilityPct, rawDurability))

	costPerHour := round2(totalCost)
	throughputMbps := round1(blend(prev.ThroughputMbps, flow.throughputMbps))

	spofNodes := detectSpofNodes(nodes, flow)
	bottleneckID := e.findBottleneckNodeID(nodes)

	// DDIA 4-Pillar Scores (0 - 100)
	// 1. Availability Score
	availBase := 100.0
	if availabilityPct >= 99.5 {
		availBase = 92.0 + ((availabilityPct-99.5)/0.5)*8.0
	} else if availabilityPct >= 95.0 {
		availBase = 68.0 + ((availabilityPct-95.0)/4.5)*24.0
	} else {
		availBase = (availabilityPct / 95.0) * 68.0
	}
	monAvailBonus := 0.0
	if hasHealthyMonitor {
		monAvailBonus = 5.0
	}
	availabilityScore := math.Round(clampFloat(
		availBase-float64(activeFaults)*12.0-math.Min(20, float64(len(spofNodes))*7.0)+monAvailBonus,
		0, 100,
	))

	// 2. Reliability Score
	attackLeakRatio := 0.0
	if flow.attackIncomingQps > 0 {
		attackLeakRatio = flow.leakedAttackQps / flow.attackIncomingQps
	}
	paymentDropRatio := 0.0
	if flow.paymentsIncomingQps > 0 {
		paymentDropRatio = flow.paymentsDroppedQps / flow.paymentsIncomingQps
	}
	monRelBonus := 0.0
	if hasHealthyMonitor {
		monRelBonus = 6.0
	}
	reliabilityScore := math.Round(clampFloat(
		durabilityPct*0.60+
			availabilityPct*0.35+
			monRelBonus-
			attackLeakRatio*35.0-
			paymentDropRatio*45.0-
			math.Min(16, float64(len(spofNodes))*5.0)-
			float64(activeFaults)*10.0,
		0, 100,
	))

	// 3. Scalability Score
	headroomScore := 55.0
	if maxLoadRatio > 0.78 && maxLoadRatio <= 1.0 {
		headroomScore = 55.0 - ((maxLoadRatio-0.78)/0.22)*15.0
	} else if maxLoadRatio > 1.0 {
		headroomScore = math.Max(0, 40.0-(maxLoadRatio-1.0)*45.0)
	}
	latencyScore := 45.0
	if p99LatencyMs > 65 && p99LatencyMs <= 160 {
		latencyScore = 45.0 - ((p99LatencyMs-65)/95.0)*20.0
	} else if p99LatencyMs > 160 {
		latencyScore = math.Max(0, 25.0-((p99LatencyMs-160)/250.0)*25.0)
	}
	jamPenalty := 0.0
	if flow.freightIncomingQps > 0 {
		jamPenalty = (flow.jammedTruckQps / flow.freightIncomingQps) * 22.0
	}
	scalabilityScore := math.Round(clampFloat(headroomScore+latencyScore-jamPenalty, 0, 100))

	// 4. Maintainability Score
	budgetPenalty := 0.0
	if mission.BudgetPerHour > 0 && costPerHour > mission.BudgetPerHour {
		budgetPenalty = math.Min(35.0, ((costPerHour-mission.BudgetPerHour)/mission.BudgetPerHour)*40.0)
	}
	maintBase := 62.0
	if hasHealthyMonitor {
		maintBase += 18.0
	}
	if hasGateway {
		maintBase += 7.0
	}
	if hasLB {
		maintBase += 7.0
	}
	if hasQueue {
		maintBase += 6.0
	}
	maintainabilityScore := math.Round(clampFloat(
		maintBase-budgetPenalty-float64(stressedCount)*6.0-float64(activeFaults)*14.0,
		0, 100,
	))

	// Overall Grade
	avgScore := (reliabilityScore + availabilityScore + scalabilityScore + maintainabilityScore) / 4.0
	var overallGrade model.OverallGrade
	switch {
	case avgScore >= 91 && availabilityPct >= 99.5 && activeFaults == 0:
		overallGrade = model.GradeS
	case avgScore >= 82 && availabilityPct >= 98:
		overallGrade = model.GradeA
	case avgScore >= 70 && availabilityPct >= 94:
		overallGrade = model.GradeB
	case avgScore >= 56:
		overallGrade = model.GradeC
	case avgScore >= 40:
		overallGrade = model.GradeD
	default:
		overallGrade = model.GradeF
	}

	// Rolling 40-point history ring (1-second samples).
	history := make([]model.TelemetryPoint, len(prev.History))
	copy(history, prev.History)
	shouldSample := len(history) == 0 || math.Floor(elapsedSec) > math.Floor(prev.ElapsedSec)
	if shouldSample {
		point := model.TelemetryPoint{
			TimeSec:      math.Round(elapsedSec),
			Qps:          math.Round(incomingQps),
			P99Ms:        math.Round(p99LatencyMs),
			Availability: round2(availabilityPct),
			ErrorRate:    round2(errorRatePct),
		}
		history = append(history, point)
		if len(history) > maxHistoryPoints {
			history = history[len(history)-maxHistoryPoints:]
		}
	} else if snapImmediate && len(history) > 0 {
		history[len(history)-1] = model.TelemetryPoint{
			TimeSec:      history[len(history)-1].TimeSec,
			Qps:          math.Round(incomingQps),
			P99Ms:        math.Round(p99LatencyMs),
			Availability: round2(availabilityPct),
			ErrorRate:    round2(errorRatePct),
		}
	}

	tickSeed := int64(math.Round(prev.ElapsedSec / math.Max(dt, 0.01)))
	return model.TelemetrySnapshot{
		ElapsedSec:           elapsedSec,
		IncomingQps:          round1(incomingQps),
		DeliveredQps:         round1(deliveredQps),
		DroppedQps:           round1(droppedQps),
		BlockedAttackQps:     round1(blockedAttackQps),
		LeakedAttackQps:      leakedAttackQps,
		P50LatencyMs:         p50LatencyMs,
		P99LatencyMs:         p99LatencyMs,
		ErrorRatePct:         errorRatePct,
		AvailabilityPct:      availabilityPct,
		AvailabilityNines:    formatAvailabilityNines(availabilityPct),
		CacheHitRatePct:      cacheHitRatePct,
		CdnOffloadPct:        cdnOffloadPct,
		ChunkedFreightPct:    chunkedFreightPct,
		ReplicationLagMs:     replicationLagMs,
		DurabilityPct:        durabilityPct,
		ThroughputMbps:       throughputMbps,
		CostPerHour:          costPerHour,
		ReliabilityScore:     reliabilityScore,
		AvailabilityScore:    availabilityScore,
		ScalabilityScore:     scalabilityScore,
		MaintainabilityScore: maintainabilityScore,
		OverallGrade:         overallGrade,
		ConsistencyPosture:   inferConsistencyPosture(nodes, activeFaults, availabilityPct),
		SpofNodes:            spofNodes,
		ActiveFaults:         activeFaults,
		RepairedCount:        prev.RepairedCount + newlyRepaired,
		TotalCompleted:       prev.TotalCompleted + fractionalCarry(deliveredQps*dt, tickSeed, 101),
		TotalDropped:         prev.TotalDropped + fractionalCarry(flow.legitDroppedQps*dt, tickSeed, 102),
		TotalPaymentsDropped: prev.TotalPaymentsDropped + fractionalCarry(flow.paymentsDroppedQps*dt, tickSeed, 103),
		TotalAttacksLeaked:   prev.TotalAttacksLeaked + fractionalCarry(flow.leakedAttackQps*dt, tickSeed, 104),
		TotalTrucksChunked:   prev.TotalTrucksChunked + fractionalCarry(flow.chunkedTruckQps*dt, tickSeed, 105),
		TotalTrucksJammed:    prev.TotalTrucksJammed + fractionalCarry(flow.jammedTruckQps*dt, tickSeed, 106),
		BottleneckNodeID:     bottleneckID,
		History:              history,
	}
}

// RecalculateLiveMetrics immediately re-solves steady-state analytical flow,
// node load/accept ratios, edge utilization/breakdowns, and telemetry without
// advancing simulation time or cumulative counters.
func (e *Engine) RecalculateLiveMetrics(state *model.SimulationState, mission model.MissionDefinition) {
	hasBrownout := false
	for _, c := range state.ActiveChaos {
		if c.Type == model.ChaosRegionBrownout && c.RemainingSeconds > 0 {
			hasBrownout = true
			break
		}
	}

	mix := e.EffectiveTrafficMix(*state, mission)
	ctx := buildGraphContext(e, state.Nodes, state.Edges)
	flow := e.solveTrafficFlow(state.Nodes, state.Edges, ctx, mix, state.StackProfile, hasBrownout, 0)

	for i := range state.Nodes {
		n := &state.Nodes[i]
		st := flow.nodeStats[n.ID]
		if st == nil {
			continue
		}
		n.LoadRatio = round3(st.loadRatio)
		n.AcceptRatio = round3(st.acceptRatio)
		n.OfferedQps = round1(st.offeredQps)
		n.EffectiveCapQps = round1(st.effectiveCapQps)
		n.EffectiveLatMs = round1(st.effectiveLatencyMs)
		if n.Status == model.StatusHealthy || n.Status == model.StatusStressed {
			if n.LoadRatio > 1.15 || (hasBrownout && n.Health <= 50) {
				n.Status = model.StatusStressed
			} else {
				n.Status = model.StatusHealthy
			}
		}
	}

	nextCtx := buildGraphContext(e, state.Nodes, state.Edges)
	e.applyEdgeTelemetry(state.Edges, nextCtx, flow)
	state.Telemetry = e.computeTelemetrySnapshot(
		state.Telemetry,
		state.Nodes,
		flow,
		mission,
		state.StackProfile,
		ctx.hasActiveMonitor,
		0,
		0,
		true,
	)
}
