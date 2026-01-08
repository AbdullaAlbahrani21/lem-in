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
	Rooms    []int
	Names    []string
	Len      int // number of moves needed along this path (edges)
	Assigned int
}

type pathState struct {
	positions []int // len = len(path.Names); positions[0] unused (start implicit)
	nextAntIdx   int   // next ant to inject from assignedQueues[path]
}

type move struct {
    ant  int
    text string
}
