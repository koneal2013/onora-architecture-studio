package sim

import (
	"math"

	"github.com/koneal2013/onora-architecture-studio/backend/internal/model"
)

const infHops = 1_000_000

var (
	readDBKinds       = []model.NodeKind{model.NodeReadReplica, model.NodeShardedDB, model.NodeSQLDB}
	writeDBKinds      = []model.NodeKind{model.NodeSQLDB, model.NodeShardedDB}
	staticOriginKinds = []model.NodeKind{model.NodeObjectStorage, model.NodeAppServer, model.NodeSQLDB, model.NodeShardedDB}
	cdnBypassKinds    = []model.NodeKind{model.NodeGateway, model.NodeLoadBalancer, model.NodeAppServer, model.NodeCache, model.NodeReadReplica, model.NodeShardedDB, model.NodeSQLDB}
	computeOrDataDest = []model.NodeKind{model.NodeAppServer, model.NodeCache, model.NodeReadReplica, model.NodeShardedDB, model.NodeSQLDB}
)

type directTarget struct {
	edge   model.CityEdge
	target model.CityNode
}

type graphContext struct {
	nodeMap             map[string]model.CityNode
	outgoingEdges       map[string][]model.CityEdge
	hopsToKind          map[string]map[model.NodeKind]int
	healthyHopsToKind   map[string]map[model.NodeKind]int
	directTargets       map[string][]directTarget
	hasActiveMonitor    bool
	healthyMonitorCount int
}

type routeFlags struct {
	passedGateway              bool
	passedSlidingWindowGateway bool
	mitigatedHotKey            bool
	passedWsGateway            bool
	fromChunker                bool
	gopChunked                 bool
	transcoded                 bool
	prevNodeID                 string
}

type weightedRoute struct {
	edge                  model.CityEdge
	target                model.CityNode
	weight                float64
	isCacheAsideMiss      bool
	isCacheAsideHit       bool
	isCdnParallelHit      bool
	cacheAsideCacheNodeID string
}

func computeReverseBFSHops(
	e *Engine,
	nodes []model.CityNode,
	edges []model.CityEdge,
	allowDegraded bool,
) map[string]map[model.NodeKind]int {
	usableIDs := make(map[string]bool, len(nodes))
	for _, n := range nodes {
		if n.Kind == model.NodeMonitor {
			continue
		}
		var ok bool
		if allowDegraded {
			ok = n.Status != model.StatusDown
		} else {
			ok = n.Status == model.StatusHealthy || n.Status == model.StatusStressed
		}
		if ok || e.catalogEntry(n.Kind).IsSource {
			usableIDs[n.ID] = true
		}
	}

	revAdj := make(map[string][]string, len(nodes))
	for _, edge := range edges {
		if edge.Severed {
			continue
		}
		if !usableIDs[edge.From] || !usableIDs[edge.To] {
			continue
		}
		revAdj[edge.To] = append(revAdj[edge.To], edge.From)
	}

	result := make(map[string]map[model.NodeKind]int, len(nodes))
	for _, n := range nodes {
		result[n.ID] = make(map[model.NodeKind]int)
	}

	for _, kind := range model.AllNodeKinds() {
		if kind == model.NodeMonitor || kind == model.NodeInternet || kind == model.NodeCelebritySource {
			continue
		}

		queue := make([]string, 0, len(nodes))
		dist := make(map[string]int, len(nodes))

		for _, n := range nodes {
			if n.Kind == kind && usableIDs[n.ID] {
				dist[n.ID] = 0
				queue = append(queue, n.ID)
			}
		}

		for head := 0; head < len(queue); head++ {
			curr := queue[head]
			currDist := dist[curr]
			result[curr][kind] = currDist
			if currDist >= maxHops {
				continue
			}
			for _, prev := range revAdj[curr] {
				if _, visited := dist[prev]; !visited {
					dist[prev] = currDist + 1
					queue = append(queue, prev)
				}
			}
		}
	}

	return result
}

func buildGraphContext(e *Engine, nodes []model.CityNode, edges []model.CityEdge) *graphContext {
	nodeMap := make(map[string]model.CityNode, len(nodes))
	outgoingEdges := make(map[string][]model.CityEdge, len(nodes))
	directTargets := make(map[string][]directTarget, len(nodes))
	healthyMonitorCount := 0

	for _, n := range nodes {
		nodeMap[n.ID] = n
		if n.Kind == model.NodeMonitor && (n.Status == model.StatusHealthy || n.Status == model.StatusStressed) {
			healthyMonitorCount++
		}
	}

	for _, edge := range edges {
		outgoingEdges[edge.From] = append(outgoingEdges[edge.From], edge)
		if edge.Severed {
			continue
		}
		target, ok := nodeMap[edge.To]
		if !ok || target.Status == model.StatusDown {
			continue
		}
		if target.Kind == model.NodeMonitor || e.catalogEntry(target.Kind).IsSource {
			continue
		}
		directTargets[edge.From] = append(directTargets[edge.From], directTarget{
			edge:   edge,
			target: target,
		})
	}

	return &graphContext{
		nodeMap:             nodeMap,
		outgoingEdges:       outgoingEdges,
		hopsToKind:          computeReverseBFSHops(e, nodes, edges, true),
		healthyHopsToKind:   computeReverseBFSHops(e, nodes, edges, false),
		directTargets:       directTargets,
		hasActiveMonitor:    healthyMonitorCount > 0,
		healthyMonitorCount: healthyMonitorCount,
	}
}

func (ctx *graphContext) minHops(nodeID string, kinds []model.NodeKind, healthyOnly bool) int {
	var hopsMap map[model.NodeKind]int
	if healthyOnly {
		hopsMap = ctx.healthyHopsToKind[nodeID]
	} else {
		hopsMap = ctx.hopsToKind[nodeID]
	}
	if len(hopsMap) == 0 {
		return infHops
	}
	best := infHops
	for _, k := range kinds {
		if d, ok := hopsMap[k]; ok && d < best {
			best = d
		}
	}
	return best
}

func (ctx *graphContext) canReachAny(nodeID string, kinds []model.NodeKind, healthyOnly bool) bool {
	return ctx.minHops(nodeID, kinds, healthyOnly) < infHops
}

func (ctx *graphContext) isLeafForKinds(nodeID string, downstreamKinds []model.NodeKind) bool {
	for _, ch := range ctx.directTargets[nodeID] {
		if ctx.canReachAny(ch.target.ID, downstreamKinds, false) {
			return false
		}
	}
	return true
}

func (ctx *graphContext) hasDirectTargetKind(nodeID string, kind model.NodeKind) bool {
	for _, ch := range ctx.directTargets[nodeID] {
		if ch.target.Kind == kind {
			return true
		}
	}
	return false
}

func filterHealthyFailover(candidates []directTarget) []directTarget {
	healthy := make([]directTarget, 0, len(candidates))
	for _, c := range candidates {
		if c.target.Status == model.StatusHealthy || c.target.Status == model.StatusStressed {
			healthy = append(healthy, c)
		}
	}
	if len(healthy) > 0 {
		return healthy
	}
	return candidates
}

func weightByCapacity(e *Engine, candidates []directTarget, extraMult func(model.CityNode) float64) []weightedRoute {
	filtered := filterHealthyFailover(candidates)
	out := make([]weightedRoute, 0, len(filtered))
	for _, c := range filtered {
		capQps := math.Max(20, e.NodeEffectiveCapacity(c.target))
		mult := 1.0
		if extraMult != nil {
			mult = extraMult(c.target)
		}
		out = append(out, weightedRoute{
			edge:   c.edge,
			target: c.target,
			weight: capQps * mult,
		})
	}
	return out
}

func sumRouteWeights(routes []weightedRoute) float64 {
	total := 0.0
	for _, r := range routes {
		total += r.weight
	}
	if total <= 0 {
		return 1.0
	}
	return total
}

func selectOutgoingRoutes(
	e *Engine,
	node model.CityNode,
	packetKind model.PacketKind,
	ctx *graphContext,
	flags routeFlags,
	nodeLoadHints map[string]float64,
) []weightedRoute {
	rawTargets := ctx.directTargets[node.ID]
	if len(rawTargets) == 0 {
		return nil
	}

	// Suppress immediate backtracking if another route exists.
	nonBacktrack := make([]directTarget, 0, len(rawTargets))
	for _, c := range rawTargets {
		if c.target.ID != flags.prevNodeID {
			nonBacktrack = append(nonBacktrack, c)
		}
	}
	candidates := rawTargets
	if len(nonBacktrack) > 0 {
		candidates = nonBacktrack
	}

	pickShortestTo := func(pool []directTarget, kinds []model.NodeKind, healthyOnly bool) []directTarget {
		bestDist := infHops
		for _, c := range pool {
			if d := ctx.minHops(c.target.ID, kinds, healthyOnly); d < bestDist {
				bestDist = d
			}
		}
		if bestDist >= infHops {
			return nil
		}
		matched := make([]directTarget, 0, len(pool))
		for _, c := range pool {
			if ctx.minHops(c.target.ID, kinds, healthyOnly) == bestDist {
				matched = append(matched, c)
			}
		}
		return matched
	}

	pickByReachability := func(priorityGroups [][]model.NodeKind, pool []directTarget) []directTarget {
		for _, group := range priorityGroups {
			if healthyMatches := pickShortestTo(pool, group, true); len(healthyMatches) > 0 {
				return healthyMatches
			}
			if anyMatches := pickShortestTo(pool, group, false); len(anyMatches) > 0 {
				return anyMatches
			}
		}
		return nil
	}

	loadHintOf := func(n model.CityNode) float64 {
		if nodeLoadHints != nil {
			if l, ok := nodeLoadHints[n.ID]; ok {
				return l
			}
		}
		return n.LoadRatio
	}

	switch packetKind {
	case model.PacketAttack:
		var toGateway []directTarget
		var directBypass []directTarget
		for _, c := range candidates {
			if c.target.Kind == model.NodeGateway ||
				(c.target.Kind == model.NodeDNS && ctx.canReachAny(c.target.ID, []model.NodeKind{model.NodeGateway}, false)) ||
				(c.target.Kind == model.NodeCDN && ctx.canReachAny(c.target.ID, []model.NodeKind{model.NodeGateway}, false)) {
				toGateway = append(toGateway, c)
			}
			switch c.target.Kind {
			case model.NodeLoadBalancer, model.NodeAppServer, model.NodeSQLDB, model.NodeShardedDB:
				directBypass = append(directBypass, c)
			}
		}
		if len(toGateway) > 0 && len(directBypass) > 0 {
			routes := weightByCapacity(e, toGateway, nil)
			routes = append(routes, weightByCapacity(e, directBypass, nil)...)
			return routes
		}
		if len(toGateway) > 0 {
			return weightByCapacity(e, toGateway, nil)
		}
		fallback := pickByReachability([][]model.NodeKind{
			{model.NodeGateway},
			{model.NodeLoadBalancer, model.NodeAppServer},
			{model.NodeSQLDB, model.NodeShardedDB, model.NodeCache, model.NodeObjectStorage},
		}, candidates)
		if len(fallback) > 0 {
			return weightByCapacity(e, fallback, nil)
		}
		return weightByCapacity(e, candidates, nil)

	case model.PacketStatic:
		var directCDN []directTarget
		var originCandidates []directTarget
		for _, c := range candidates {
			if c.target.Kind == model.NodeCDN {
				directCDN = append(directCDN, c)
			} else if ctx.canReachAny(c.target.ID, staticOriginKinds, false) {
				originCandidates = append(originCandidates, c)
			}
		}
		if len(directCDN) > 0 && len(originCandidates) > 0 {
			leafCDNs := make([]directTarget, 0, len(directCDN))
			for _, c := range directCDN {
				if ctx.isLeafForKinds(c.target.ID, staticOriginKinds) {
					leafCDNs = append(leafCDNs, c)
				}
			}
			if len(leafCDNs) == len(directCDN) {
				healthyCDNs := filterHealthyFailover(leafCDNs)
				avgLoad := 0.0
				for _, c := range healthyCDNs {
					avgLoad += loadHintOf(c.target)
				}
				avgLoad /= float64(len(healthyCDNs))
				hitRate := getCdnHitRate(healthyCDNs[0].target, avgLoad)

				cdnRoutes := weightByCapacity(e, healthyCDNs, nil)
				cdnTotalW := sumRouteWeights(cdnRoutes)
				origRoutes := weightByCapacity(e, originCandidates, nil)
				origTotalW := sumRouteWeights(origRoutes)

				combined := make([]weightedRoute, 0, len(cdnRoutes)+len(origRoutes))
				for _, r := range cdnRoutes {
					r.weight = (r.weight / cdnTotalW) * hitRate
					r.isCdnParallelHit = true
					combined = append(combined, r)
				}
				for _, r := range origRoutes {
					r.weight = (r.weight / origTotalW) * (1.0 - hitRate)
					combined = append(combined, r)
				}
				return combined
			}
		}

		matched := pickByReachability([][]model.NodeKind{
			{model.NodeCDN},
			{model.NodeObjectStorage},
			{model.NodeAppServer},
			{model.NodeSQLDB, model.NodeShardedDB, model.NodeCache},
		}, candidates)
		if len(matched) > 0 {
			return weightByCapacity(e, matched, nil)
		}
		return weightByCapacity(e, candidates, nil)

	case model.PacketFreightTruck:
		nonComputePool := make([]directTarget, 0, len(candidates))
		for _, c := range candidates {
			if c.target.Kind != model.NodeAppServer && c.target.Kind != model.NodeSQLDB {
				nonComputePool = append(nonComputePool, c)
			}
		}
		if cleanChunker := pickByReachability([][]model.NodeKind{{model.NodeChunker}}, nonComputePool); len(cleanChunker) > 0 {
			return weightByCapacity(e, cleanChunker, nil)
		}
		matched := pickByReachability([][]model.NodeKind{
			{model.NodeChunker},
			{model.NodeObjectStorage},
			{model.NodeTranscoder, model.NodeQueue},
			{model.NodeGateway, model.NodeLoadBalancer, model.NodeAppServer},
			{model.NodeSQLDB, model.NodeShardedDB},
		}, candidates)
		if len(matched) > 0 {
			return weightByCapacity(e, matched, nil)
		}
		return weightByCapacity(e, candidates, nil)

	case model.PacketChunk:
		switch node.Kind {
		case model.NodeChunker:
			var directQueue, directObj []directTarget
			for _, c := range candidates {
				if c.target.Kind == model.NodeQueue {
					directQueue = append(directQueue, c)
				} else if c.target.Kind == model.NodeObjectStorage {
					directObj = append(directObj, c)
				}
			}
			if len(directQueue) > 0 && len(directObj) > 0 {
				routes := weightByCapacity(e, directQueue, func(model.CityNode) float64 { return 4.0 })
				routes = append(routes, weightByCapacity(e, directObj, func(model.CityNode) float64 { return 1.0 })...)
				return routes
			}
			matched := pickByReachability([][]model.NodeKind{
				{model.NodeQueue},
				{model.NodeTranscoder},
				{model.NodeObjectStorage},
				{model.NodeCDN, model.NodeShardedDB, model.NodeSQLDB, model.NodeAppServer},
			}, candidates)
			if len(matched) > 0 {
				return weightByCapacity(e, matched, nil)
			}
			return weightByCapacity(e, candidates, nil)

		case model.NodeQueue:
			matched := pickByReachability([][]model.NodeKind{
				{model.NodeTranscoder},
				{model.NodeObjectStorage},
				{model.NodeCDN, model.NodeAppServer, model.NodeShardedDB, model.NodeSQLDB},
			}, candidates)
			if len(matched) > 0 {
				return weightByCapacity(e, matched, nil)
			}
			return weightByCapacity(e, candidates, nil)

		case model.NodeObjectStorage:
			if !flags.transcoded {
				var toPipeline []directTarget
				for _, c := range candidates {
					if (c.target.Kind == model.NodeQueue && ctx.canReachAny(c.target.ID, []model.NodeKind{model.NodeTranscoder}, false)) ||
						c.target.Kind == model.NodeTranscoder {
						toPipeline = append(toPipeline, c)
					}
				}
				return weightByCapacity(e, toPipeline, nil)
			}

		case model.NodeTranscoder:
			matched := pickByReachability([][]model.NodeKind{
				{model.NodeObjectStorage},
				{model.NodeCDN},
				{model.NodeShardedDB, model.NodeSQLDB},
			}, candidates)
			if len(matched) > 0 {
				return weightByCapacity(e, matched, nil)
			}
			return weightByCapacity(e, candidates, nil)
		}

		matched := pickByReachability([][]model.NodeKind{
			{model.NodeTranscoder},
			{model.NodeObjectStorage},
			{model.NodeCDN},
			{model.NodeShardedDB, model.NodeSQLDB},
		}, candidates)
		if len(matched) > 0 {
			return weightByCapacity(e, matched, nil)
		}
		return weightByCapacity(e, candidates, nil)

	case model.PacketRealtime:
		rtPool := make([]directTarget, 0, len(candidates))
		for _, c := range candidates {
			if c.target.Kind != model.NodeTranscoder && c.target.Kind != model.NodeChunker {
				rtPool = append(rtPool, c)
			}
		}
		activePool := candidates
		if len(rtPool) > 0 {
			activePool = rtPool
		}

		if !flags.passedWsGateway {
			nonAppPool := make([]directTarget, 0, len(activePool))
			for _, c := range activePool {
				if c.target.Kind != model.NodeAppServer {
					nonAppPool = append(nonAppPool, c)
				}
			}
			if cleanWS := pickByReachability([][]model.NodeKind{{model.NodeWSGateway}}, nonAppPool); len(cleanWS) > 0 {
				return weightByCapacity(e, cleanWS, nil)
			}
			if anyWS := pickByReachability([][]model.NodeKind{{model.NodeWSGateway}}, activePool); len(anyWS) > 0 {
				return weightByCapacity(e, anyWS, nil)
			}
		}

		realtimeCompatible := make([]directTarget, 0, len(activePool))
		for _, c := range activePool {
			if c.target.Kind != model.NodeQueue {
				realtimeCompatible = append(realtimeCompatible, c)
				continue
			}
			qChildren := ctx.directTargets[c.target.ID]
			if len(qChildren) == 0 {
				realtimeCompatible = append(realtimeCompatible, c)
				continue
			}
			hasNonMedia := false
			for _, qc := range qChildren {
				if qc.target.Kind != model.NodeTranscoder && qc.target.Kind != model.NodeChunker {
					hasNonMedia = true
					break
				}
			}
			if hasNonMedia {
				realtimeCompatible = append(realtimeCompatible, c)
			}
		}

		searchPool := activePool
		if len(realtimeCompatible) > 0 {
			searchPool = realtimeCompatible
		}
		matched := pickByReachability([][]model.NodeKind{
			{model.NodeQueue},
			{model.NodeShardedDB, model.NodeCache, model.NodeFanoutWorker},
			{model.NodeAppServer},
			{model.NodeSQLDB, model.NodeReadReplica},
		}, searchPool)
		filtered := matched
		if flags.passedWsGateway {
			filtered = make([]directTarget, 0, len(matched))
			for _, c := range matched {
				if c.target.Kind != model.NodeWSGateway {
					filtered = append(filtered, c)
				}
			}
		}
		if len(filtered) > 0 {
			return weightByCapacity(e, filtered, nil)
		}
		return weightByCapacity(e, searchPool, nil)

	case model.PacketCelebrity:
		celebPool := make([]directTarget, 0, len(candidates))
		for _, c := range candidates {
			if c.target.Kind != model.NodeChunker && c.target.Kind != model.NodeTranscoder && c.target.Kind != model.NodeWSGateway {
				celebPool = append(celebPool, c)
			}
		}
		activePool := candidates
		if len(celebPool) > 0 {
			activePool = celebPool
		}

		if !flags.mitigatedHotKey {
			if node.Kind != model.NodeFanoutWorker {
				if toFanout := pickByReachability([][]model.NodeKind{{model.NodeFanoutWorker}}, activePool); len(toFanout) > 0 {
					return weightByCapacity(e, toFanout, nil)
				}
			}

			var directCaches, dbCandidates []directTarget
			for _, c := range activePool {
				if c.target.Kind == model.NodeCache {
					directCaches = append(directCaches, c)
				} else if ctx.canReachAny(c.target.ID, readDBKinds, false) {
					dbCandidates = append(dbCandidates, c)
				}
			}
			if len(directCaches) > 0 && len(dbCandidates) > 0 {
				leafCaches := make([]directTarget, 0, len(directCaches))
				for _, c := range directCaches {
					if ctx.isLeafForKinds(c.target.ID, readDBKinds) {
						leafCaches = append(leafCaches, c)
					}
				}
				if len(leafCaches) == len(directCaches) {
					healthyCaches := filterHealthyFailover(leafCaches)
					avgLoad := 0.0
					for _, c := range healthyCaches {
						avgLoad += loadHintOf(c.target)
					}
					avgLoad /= float64(len(healthyCaches))
					hitRate := math.Min(0.88, getCacheHitRate(healthyCaches[0].target, avgLoad)+0.04)

					cacheRoutes := weightByCapacity(e, healthyCaches, nil)
					cacheW := sumRouteWeights(cacheRoutes)
					dbRoutes := weightByCapacity(e, dbCandidates, func(t model.CityNode) float64 {
						if t.Kind == model.NodeReadReplica {
							return 2.5
						}
						return 1.0
					})
					dbW := sumRouteWeights(dbRoutes)

					combined := make([]weightedRoute, 0, len(cacheRoutes)+len(dbRoutes))
					for _, r := range cacheRoutes {
						r.weight = (r.weight / cacheW) * hitRate
						r.isCacheAsideHit = true
						combined = append(combined, r)
					}
					for _, r := range dbRoutes {
						r.weight = (r.weight / dbW) * (1.0 - hitRate)
						r.isCacheAsideMiss = true
						r.cacheAsideCacheNodeID = healthyCaches[0].target.ID
						combined = append(combined, r)
					}
					return combined
				}
			}

			if node.Kind != model.NodeCache {
				if toCache := pickByReachability([][]model.NodeKind{{model.NodeCache}}, activePool); len(toCache) > 0 {
					return weightByCapacity(e, toCache, nil)
				}
			}
		}

		matched := pickByReachability([][]model.NodeKind{
			{model.NodeCache},
			{model.NodeReadReplica, model.NodeShardedDB},
			{model.NodeQueue, model.NodeAppServer},
			{model.NodeSQLDB},
		}, activePool)
		filtered := make([]directTarget, 0, len(matched))
		for _, c := range matched {
			if c.target.Kind != node.Kind {
				filtered = append(filtered, c)
			}
		}
		finalSet := activePool
		if len(filtered) > 0 {
			finalSet = filtered
		} else if len(matched) > 0 {
			finalSet = matched
		}
		return weightByCapacity(e, finalSet, func(t model.CityNode) float64 {
			if t.Kind == model.NodeReadReplica {
				return 2.2
			}
			return 1.0
		})

	case model.PacketPayment:
		if !flags.passedGateway && node.Kind != model.NodeAppServer && node.Kind != model.NodeSQLDB {
			gwPool := make([]directTarget, 0, len(candidates))
			for _, c := range candidates {
				if c.target.Kind == model.NodeGateway ||
					(c.target.Kind != model.NodeAppServer && c.target.Kind != model.NodeSQLDB) {
					gwPool = append(gwPool, c)
				}
			}
			if toGW := pickByReachability([][]model.NodeKind{{model.NodeGateway}}, gwPool); len(toGW) > 0 {
				return weightByCapacity(e, toGW, nil)
			}
		}

		if node.Kind == model.NodeAppServer {
			var toSQL []directTarget
			for _, c := range candidates {
				if c.target.Kind == model.NodeReadReplica || c.target.Kind == model.NodeCDN {
					continue
				}
				if c.target.Kind == model.NodeCache && ctx.isLeafForKinds(c.target.ID, []model.NodeKind{model.NodeSQLDB}) {
					continue
				}
				if ctx.canReachAny(c.target.ID, []model.NodeKind{model.NodeSQLDB}, false) {
					toSQL = append(toSQL, c)
				}
			}
			if len(toSQL) > 0 {
				var directSQL, viaQueue []directTarget
				for _, c := range toSQL {
					if c.target.Kind == model.NodeSQLDB {
						directSQL = append(directSQL, c)
					} else if c.target.Kind == model.NodeQueue {
						viaQueue = append(viaQueue, c)
					}
				}
				if len(directSQL) > 0 {
					return weightByCapacity(e, directSQL, nil)
				}
				if len(viaQueue) > 0 {
					return weightByCapacity(e, viaQueue, nil)
				}
				return weightByCapacity(e, toSQL, nil)
			}
		}

		durable := pickByReachability([][]model.NodeKind{
			{model.NodeSQLDB},
			{model.NodeShardedDB},
			{model.NodeAppServer},
			{model.NodeLoadBalancer, model.NodeGateway},
		}, candidates)
		safeDurable := make([]directTarget, 0, len(durable))
		for _, c := range durable {
			if c.target.Kind != model.NodeReadReplica &&
				c.target.Kind != model.NodeCDN &&
				c.target.Kind != model.NodeChunker &&
				c.target.Kind != model.NodeWSGateway {
				safeDurable = append(safeDurable, c)
			}
		}
		if len(safeDurable) > 0 {
			return weightByCapacity(e, safeDurable, nil)
		}
		if len(durable) > 0 {
			return weightByCapacity(e, durable, nil)
		}
		return weightByCapacity(e, candidates, nil)

	case model.PacketWrite:
		if node.Kind == model.NodeAppServer {
			var durableRoutes []directTarget
			for _, c := range candidates {
				if c.target.Kind == model.NodeReadReplica || c.target.Kind == model.NodeCDN {
					continue
				}
				if c.target.Kind == model.NodeCache && ctx.isLeafForKinds(c.target.ID, writeDBKinds) {
					continue
				}
				if ctx.canReachAny(c.target.ID, writeDBKinds, false) {
					durableRoutes = append(durableRoutes, c)
				}
			}
			if len(durableRoutes) > 0 {
				var asyncToDB, directDB []directTarget
				for _, c := range durableRoutes {
					switch c.target.Kind {
					case model.NodeQueue, model.NodeFanoutWorker:
						asyncToDB = append(asyncToDB, c)
					case model.NodeShardRouter, model.NodeShardedDB, model.NodeSQLDB:
						directDB = append(directDB, c)
					}
				}
				if len(asyncToDB) > 0 && len(directDB) == 0 {
					return weightByCapacity(e, asyncToDB, nil)
				}
				if len(asyncToDB) > 0 && len(directDB) > 0 {
					routes := weightByCapacity(e, asyncToDB, func(model.CityNode) float64 { return 1.5 })
					routes = append(routes, weightByCapacity(e, directDB, func(model.CityNode) float64 { return 0.8 })...)
					return routes
				}
				if len(directDB) > 0 {
					var viaRouter, directSharded []directTarget
					for _, c := range directDB {
						if c.target.Kind == model.NodeShardRouter {
							viaRouter = append(viaRouter, c)
						} else if c.target.Kind == model.NodeShardedDB {
							directSharded = append(directSharded, c)
						}
					}
					if len(viaRouter) > 0 {
						return weightByCapacity(e, viaRouter, nil)
					}
					if len(directSharded) > 0 {
						return weightByCapacity(e, directSharded, nil)
					}
					return weightByCapacity(e, directDB, nil)
				}
				return weightByCapacity(e, durableRoutes, nil)
			}
		}

		matched := pickByReachability([][]model.NodeKind{
			{model.NodeShardedDB, model.NodeSQLDB},
			{model.NodeQueue, model.NodeFanoutWorker},
			{model.NodeAppServer},
			{model.NodeLoadBalancer, model.NodeGateway},
			{model.NodeObjectStorage},
		}, candidates)
		nonReplica := make([]directTarget, 0, len(matched))
		for _, c := range matched {
			if c.target.Kind != model.NodeReadReplica &&
				c.target.Kind != model.NodeCDN &&
				c.target.Kind != model.NodeChunker &&
				c.target.Kind != model.NodeWSGateway {
				nonReplica = append(nonReplica, c)
			}
		}
		if len(nonReplica) > 0 {
			return weightByCapacity(e, nonReplica, nil)
		}
		if len(matched) > 0 {
			return weightByCapacity(e, matched, nil)
		}
		return weightByCapacity(e, candidates, nil)

	default: // model.PacketRead
		if node.Kind == model.NodeAppServer || node.Kind == model.NodeLoadBalancer {
			var directCaches, dbCandidates []directTarget
			for _, c := range candidates {
				if c.target.Kind == model.NodeCache {
					directCaches = append(directCaches, c)
				} else if ctx.canReachAny(c.target.ID, readDBKinds, false) {
					dbCandidates = append(dbCandidates, c)
				}
			}

			if len(directCaches) > 0 && len(dbCandidates) > 0 {
				leafCaches := make([]directTarget, 0, len(directCaches))
				for _, c := range directCaches {
					if ctx.isLeafForKinds(c.target.ID, readDBKinds) {
						leafCaches = append(leafCaches, c)
					}
				}
				if len(leafCaches) == len(directCaches) {
					healthyCaches := filterHealthyFailover(leafCaches)
					avgLoad := 0.0
					for _, c := range healthyCaches {
						avgLoad += loadHintOf(c.target)
					}
					avgLoad /= float64(len(healthyCaches))
					hitRate := getCacheHitRate(healthyCaches[0].target, avgLoad)

					cacheRoutes := weightByCapacity(e, healthyCaches, nil)
					cacheW := sumRouteWeights(cacheRoutes)
					dbRoutes := weightByCapacity(e, dbCandidates, func(t model.CityNode) float64 {
						switch t.Kind {
						case model.NodeReadReplica:
							return 3.2
						case model.NodeShardedDB, model.NodeShardRouter:
							return 1.8
						default:
							return 1.0
						}
					})
					dbW := sumRouteWeights(dbRoutes)

					combined := make([]weightedRoute, 0, len(cacheRoutes)+len(dbRoutes))
					for _, r := range cacheRoutes {
						r.weight = (r.weight / cacheW) * hitRate
						r.isCacheAsideHit = true
						combined = append(combined, r)
					}
					for _, r := range dbRoutes {
						r.weight = (r.weight / dbW) * (1.0 - hitRate)
						r.isCacheAsideMiss = true
						r.cacheAsideCacheNodeID = healthyCaches[0].target.ID
						combined = append(combined, r)
					}
					return combined
				}
			}

			// Inline cache: route 100% of reads to cache first.
			if len(directCaches) > 0 {
				return weightByCapacity(e, directCaches, nil)
			}

			// Direct DB routing: strongly prefer read_replica over primary sql_db.
			if len(dbCandidates) > 0 {
				return weightByCapacity(e, dbCandidates, func(t model.CityNode) float64 {
					switch t.Kind {
					case model.NodeReadReplica:
						return 6.0
					case model.NodeShardedDB, model.NodeShardRouter:
						return 2.8
					default:
						return 1.0
					}
				})
			}
		}

		// Cache miss path: prefer read_replica -> shard_router/sharded_db -> sql_db.
		if node.Kind == model.NodeCache {
			var dbs []directTarget
			for _, c := range candidates {
				if ctx.canReachAny(c.target.ID, readDBKinds, false) {
					dbs = append(dbs, c)
				}
			}
			if len(dbs) > 0 {
				return weightByCapacity(e, dbs, func(t model.CityNode) float64 {
					switch t.Kind {
					case model.NodeReadReplica:
						return 3.2
					case model.NodeShardedDB, model.NodeShardRouter:
						return 1.8
					default:
						return 1.0
					}
				})
			}
		}

		// Standard edge -> compute -> data path, avoiding pure media/ws branches.
		var computeOrData []directTarget
		for _, c := range candidates {
			if c.target.Kind == model.NodeChunker || c.target.Kind == model.NodeTranscoder || c.target.Kind == model.NodeWSGateway {
				continue
			}
			if c.target.Kind == model.NodeCDN && ctx.isLeafForKinds(c.target.ID, cdnBypassKinds) {
				continue
			}
			if ctx.canReachAny(c.target.ID, computeOrDataDest, false) {
				computeOrData = append(computeOrData, c)
			}
		}

		if len(computeOrData) > 0 {
			var hasDNS, hasGateway, hasLB, hasApp []directTarget
			for _, c := range computeOrData {
				switch c.target.Kind {
				case model.NodeDNS:
					hasDNS = append(hasDNS, c)
				case model.NodeGateway:
					hasGateway = append(hasGateway, c)
				case model.NodeLoadBalancer:
					hasLB = append(hasLB, c)
				case model.NodeAppServer:
					hasApp = append(hasApp, c)
				}
			}
			if node.Kind == model.NodeInternet || node.Kind == model.NodeDNS {
				if node.Kind == model.NodeInternet && len(hasDNS) > 0 {
					return weightByCapacity(e, hasDNS, nil)
				}
				if len(hasGateway) > 0 {
					return weightByCapacity(e, hasGateway, nil)
				}
				if len(hasLB) > 0 {
					return weightByCapacity(e, hasLB, nil)
				}
				if len(hasApp) > 0 {
					return weightByCapacity(e, hasApp, nil)
				}
			}
			if node.Kind == model.NodeGateway {
				if len(hasLB) > 0 {
					return weightByCapacity(e, hasLB, nil)
				}
				if len(hasApp) > 0 {
					return weightByCapacity(e, hasApp, nil)
				}
			}
			if node.Kind == model.NodeLoadBalancer && len(hasApp) > 0 {
				return weightByCapacity(e, hasApp, nil)
			}
			return weightByCapacity(e, computeOrData, func(t model.CityNode) float64 {
				if t.Kind == model.NodeReadReplica {
					return 3.0
				}
				return 1.0
			})
		}

		fallback := pickByReachability([][]model.NodeKind{
			{model.NodeCache},
			{model.NodeReadReplica, model.NodeShardedDB, model.NodeSQLDB},
			{model.NodeAppServer},
			{model.NodeObjectStorage},
		}, candidates)
		if len(fallback) > 0 {
			return weightByCapacity(e, fallback, nil)
		}
		return weightByCapacity(e, candidates, nil)
	}
}
