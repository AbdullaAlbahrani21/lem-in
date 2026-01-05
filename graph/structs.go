package graph

type Edge struct {
	to  int
	rev int // index of reverse edge in graph[to]
	cap int
}

type FlowGraph struct {
	graph [][]Edge
}
