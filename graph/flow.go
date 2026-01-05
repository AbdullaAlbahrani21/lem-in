package graph

import "lem-in/parser"

const INF = int(1e9)

func NewFlowGraph(n int) *FlowGraph {
	return &FlowGraph{graph: make([][]Edge, n)}
}

// AddEdge adds a directed edge u->v with capacity cap, and a reverse edge v->u with capacity 0.
func (fg *FlowGraph) AddEdge(u, v, cap int) {
	fwd := Edge{to: v, rev: len(fg.graph[v]), cap: cap}
	rev := Edge{to: u, rev: len(fg.graph[u]), cap: 0}
	fg.graph[u] = append(fg.graph[u], fwd)
	fg.graph[v] = append(fg.graph[v], rev)
}

func BuildFlowNetwork(farm parser.Farm) (*FlowGraph, int, int) {
	nRooms := len(farm.Rooms)
	N := 2 * nRooms

	fg := NewFlowGraph(N)

	// Room capacity edges: vin -> vout
	for v := 0; v < nRooms; v++ {
		capacity := 1
		if v == farm.StartID || v == farm.EndID {
			capacity = INF
		}
		fg.AddEdge(inNode(v), outNode(v), capacity)
	}

	// Tunnel edges: u_out -> v_in and v_out -> u_in (cap 1 each)
	// farm.Adj is undirected; it contains both directions already.
	// To avoid adding duplicates here, only add when u < v.
	for u := 0; u < nRooms; u++ {
		for _, v := range farm.Adj[u] {
			if u < v {
				fg.AddEdge(outNode(u), inNode(v), 1)
				fg.AddEdge(outNode(v), inNode(u), 1)
			}
		}
	}

	source := outNode(farm.StartID)
	sink := inNode(farm.EndID)
	return fg, source, sink
}

// MaxFlowEdmondsKarp computes max flow from s to t using Edmonds–Karp (BFS augmenting paths).
// It mutates the graph capacities (residual graph). Returns the max flow value.
func (fg *FlowGraph) MaxFlowEdmondsKarp(source, sink int) int {
	n := len(fg.graph)
	if source < 0 || source >= n || sink < 0 || sink >= n || source == sink { // probably redundant
		return 0
	}

	flow := 0

	// parentV[v] = previous vertex on BFS path to v
	// parentE[v] = which edge index in fg.g[parentV[v]] was used to reach v
	parentV := make([]int, n)
	parentE := make([]int, n)

	for {
		// BFS to find shortest (in edges) augmenting path in residual graph
		for i := 0; i < n; i++ {
			parentV[i] = -1
			parentE[i] = -1
		}
		parentV[source] = source

		queue := make([]int, 0, n)
		head := 0
		queue = append(queue, source)

		for head < len(queue) && parentV[sink] == -1 {
			node := queue[head]
			head++

			for index, edge := range fg.graph[node] {
				if edge.cap <= 0 {
					continue // no residual capacity
				}
				if parentV[edge.to] != -1 {
					continue // already discovered
				}
				parentV[edge.to] = node
				parentE[edge.to] = index
				queue = append(queue, edge.to)
				if edge.to == sink {
					break
				}
			}
		}

		// No augmenting path => we're done
		if parentV[sink] == -1 {
			break
		}

		// Find bottleneck capacity along the path s -> ... -> t
		bottleneck := INF
		for node := sink; node != source; {
			prevNode := parentV[node]
			index := parentE[node]
			if index < 0 { // Shouldn't happen if BFS is correct; bail out safely
				bottleneck = 0
				break
			}
			if fg.graph[prevNode][index].cap < bottleneck {
				bottleneck = fg.graph[prevNode][index].cap
			}
			node = prevNode
		}
		if bottleneck <= 0 { // probably redundant
			break
		}

		// Augment flow along the path: decrease forward caps, increase reverse caps
		for node := sink; node != source; {
			prevNode := parentV[node]
			index := parentE[node]
			revIndex := fg.graph[prevNode][index].rev

			fg.graph[prevNode][index].cap -= bottleneck
			fg.graph[node][revIndex].cap += bottleneck

			node = prevNode
		}

		flow += bottleneck
	}

	return flow
}
