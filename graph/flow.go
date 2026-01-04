package graph

import "lem-in/parser"

const INF = int(1e9)

func NewFlowGraph(n int) *FlowGraph {
	return &FlowGraph{g: make([][]Edge, n)}
}

func (fg *FlowGraph) AddEdge(u, v, cap int) {
	fwd := Edge{to: v, rev: len(fg.g[v]), cap: cap}
	rev := Edge{to: u, rev: len(fg.g[u]), cap: 0}
	fg.g[u] = append(fg.g[u], fwd)
	fg.g[v] = append(fg.g[v], rev)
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
