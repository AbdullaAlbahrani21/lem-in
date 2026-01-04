package graph

type Edge struct {
	to  int
	rev int // index of reverse edge in g[to]
	cap int
}

type FlowGraph struct {
	g [][]Edge
}
