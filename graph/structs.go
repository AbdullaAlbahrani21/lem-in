package graph

type Edge struct {
	to  int
	rev int // index of reverse edge in graph[to]
	cap int
}

type FlowGraph struct {
	graph [][]Edge
}

type Path struct {
	Rooms []int
	Names []string
	Len   int // number of moves needed along this path (edges)
}
