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
	edge := fg.graph[u][idx]
	rev := fg.graph[edge.to][edge.rev]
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
