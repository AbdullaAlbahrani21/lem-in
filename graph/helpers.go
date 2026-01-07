package graph

func outNode(v int) int { return 2*v + 1 }
func inNode(v int) int  { return 2 * v }

func isInNode(x int) bool { return x%2 == 0 }
func roomIDOfNode(x int) int {
	if isInNode(x) {
		return x / 2
	}
	return (x - 1) / 2
}

// flowOnEdge returns how much flow currently exists on the forward edge u->(edge index ei).
// That amount is stored as residual capacity on the reverse edge.
func flowOnEdge(fg *FlowGraph, u, ei int) int {
	e := fg.graph[u][ei]
	rev := fg.graph[e.to][e.rev]
	return rev.cap
}

// consumeOneUnit subtracts 1 unit of flow from forward edge u->(ei),
// i.e. it decreases reverse residual cap by 1 and increases forward residual cap by 1.
func consumeOneUnit(fg *FlowGraph, u, ei int) {
	v := fg.graph[u][ei].to
	revIndex := fg.graph[u][ei].rev

	// forward residual increases
	fg.graph[u][ei].cap += 1
	// reverse residual decreases
	fg.graph[v][revIndex].cap -= 1
}
