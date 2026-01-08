package graph

import "lem-in/parser"

func outNode(v int) int { return 2*v + 1 }

func inNode(v int) int { return 2 * v }

func isInNode(x int) bool { return x%2 == 0 }
func isOutNode(x int) bool { return x%2 == 1 }

func roomIDOfNode(x int) int {
	if isInNode(x) {
		return x / 2
	}
	return (x - 1) / 2
}

// flowOnEdge returns how much flow currently exists on the forward edge u->(edge index).
// That amount is stored as residual capacity on the reverse edge.
func flowOnEdge(fg *FlowGraph, u, idx int) int {
	e := fg.graph[u][idx]
	rev := fg.graph[e.to][e.rev]
	return rev.cap
}

// consumeOneUnit subtracts 1 unit of flow from forward edge u->(index),
// i.e. it decreases reverse residual cap by 1 and increases forward residual cap by 1.
func consumeOneUnit(fg *FlowGraph, currentNode, idx int) {
	nextNode := fg.graph[currentNode][idx].to
	revIdx := fg.graph[currentNode][idx].rev

	// forward residual increases
	fg.graph[currentNode][idx].cap += 1
	// reverse residual decreases
	fg.graph[nextNode][revIdx].cap -= 1
}

func isNeighbor(farm parser.Farm, u, v int) bool {
	for _, nb := range farm.Adj[u] {
		if nb == v {
			return true
		}
	}
	return false
}

func decodeTunnelEdge(farm parser.Farm, fromNode, toNode int) (u, v int, ok bool) {
	// Must be out(u) -> in(v)
	if !isOutNode(fromNode) || !isInNode(toNode) {
		return 0, 0, false
	}

	u = roomIDOfNode(fromNode)
	v = roomIDOfNode(toNode)

	// Must be a real tunnel in the original graph
	if u < 0 || u >= len(farm.Rooms) || v < 0 || v >= len(farm.Rooms) {
		return 0, 0, false
	}
	if !isNeighbor(farm, u, v) {
		return 0, 0, false
	}
	// Also prevent start->start nonsense unless it’s explicitly a self-link
	if u == v && !isNeighbor(farm, u, u) {
		return 0, 0, false
	}
	return u, v, true
}
