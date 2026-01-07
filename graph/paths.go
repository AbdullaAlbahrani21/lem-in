package graph

import (
	"fmt"
	"lem-in/parser"
)

// ExtractDisjointPaths decomposes the max-flow result into individual paths.
// It returns paths as slices of original ROOM IDs, from start to end inclusive.
//
// Assumptions:
//   - You built the node-split graph with in(v)->out(v) capacity 1 for normal rooms,
//     INF for start/end, and tunnel edges out(u)->in(v) capacity 1.
//   - You ran MaxFlowEdmondsKarp already.
//
// It mutates fg (consumes flow units) during extraction.
func ExtractPaths(fg *FlowGraph, farm parser.Farm, source, sink int) ([][]int, error) {
	if source != outNode(farm.StartID) || sink != inNode(farm.EndID) {
		return nil, fmt.Errorf("unexpected source/sink mapping")
	}

	type step struct{ node, index int } // record forward edges used

	// DFS that tries to reach sink following edges that carry flow (>0 on reverse cap).
	// It records the chosen edge sequence in `pathEdges`.
	var dfs func(currentNode int, seen []bool, pathEdges *[]step) bool
	dfs = func(currentNode int, seen []bool, pathEdges *[]step) bool {
		if currentNode == sink {
			return true
		}
		seen[currentNode] = true

		for index := range fg.graph[currentNode] {
			if flowOnEdge(fg, currentNode, index) <= 0 {
				continue
			}
			nextNode := fg.graph[currentNode][index].to
			if seen[nextNode] {
				continue
			}

			*pathEdges = append(*pathEdges, step{node: currentNode, index: index})
			if dfs(nextNode, seen, pathEdges) {
				return true
			}
			// backtrack
			*pathEdges = (*pathEdges)[:len(*pathEdges)-1]
		}
		return false
	}

	paths := make([][]int, 0)

	for {
		seen := make([]bool, len(fg.graph))
		pathEdges := make([]step, 0, 32)

		if !dfs(source, seen, &pathEdges) {
			break // no more s->t flow paths
		}

		// Convert edge-walk to room IDs.
		// We start in start room.
		roomPath := make([]int, 0, len(farm.Rooms))
		roomPath = append(roomPath, farm.StartID)

		// Replay the edges to track node visitation and record rooms when entering in-nodes.
		currentNode := source
		for _, step := range pathEdges {
			// sanity: edges should be consecutive
			if step.node != currentNode {
				return nil, fmt.Errorf("internal error: non-consecutive extracted edges")
			}
			currentNode = fg.graph[step.node][step.index].to
			if isInNode(currentNode) {
				roomID := roomIDOfNode(currentNode)
				// In a correct setup, only consecutive duplicates are possible.
				if roomPath[len(roomPath)-1] != roomID {
					roomPath = append(roomPath, roomID)
				}
			}
		}

		if currentNode != sink {
			return nil, fmt.Errorf("internal error: DFS claimed success but did not reach sink")
		}
		if roomPath[len(roomPath)-1] != farm.EndID { // for safety
			roomPath = append(roomPath, farm.EndID)
		}

		// Consume exactly 1 unit of flow along the extracted path.
		for _, step := range pathEdges {
			consumeOneUnit(fg, step.node, step.index)
		}

		paths = append(paths, roomPath)
	}

	return paths, nil
}
