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

	type step struct{ node, idx int } // record forward edges used

	// DFS that tries to reach sink following edges that carry flow (>0 on reverse cap).
	// It records the chosen edge sequence in `pathEdges`.
	var dfs func(currentNode int, seen []bool, pathEdges *[]step) bool
	dfs = func(currentNode int, seen []bool, pathEdges *[]step) bool {
		if currentNode == sink {
			return true
		}
		seen[currentNode] = true

		for idx := range fg.graph[currentNode] {
			// Only follow edges that currently carry flow.
			if flowOnEdge(fg, currentNode, idx) <= 0 {
				continue
			}
			nextNode := fg.graph[currentNode][idx].to

			if isOutNode(currentNode) && isInNode(nextNode) {
				currentID := roomIDOfNode(currentNode)
				nextID := roomIDOfNode(nextNode)

				// out(v)->in(v) is reverse of room-cap edge; ignore
				if currentID == nextID {
					continue
				}
				// only accept real tunnels
				if !isNeighbor(farm, currentID, nextID) {
					continue
				}

			} else if isInNode(currentNode) && isOutNode(nextNode) {
				currentID := roomIDOfNode(currentNode)
				nextID := roomIDOfNode(nextNode)

				// only allow in(v)->out(v)
				if currentID != nextID {
					continue
				}

			} else {
				continue
			}

			*pathEdges = append(*pathEdges, step{node: currentNode, idx: idx})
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
			if step.node != currentNode {
				return nil, fmt.Errorf("internal error: non-consecutive extracted edges")
			}

			from := currentNode
			to := fg.graph[step.node][step.idx].to
			currentNode = to

			// Record movement ONLY on real tunnel edges: out(u) -> in(v)
			if isOutNode(from) && isInNode(to) {
				u := roomIDOfNode(from)
				v := roomIDOfNode(to)

				// Must correspond to a real tunnel in the original farm
				if u < 0 || u >= len(farm.Rooms) || v < 0 || v >= len(farm.Rooms) {
					return nil, fmt.Errorf("internal error: decoded tunnel out of range")
				}
				if !isNeighbor(farm, u, v) {
					// Not a real tunnel step; ignore (or error while debugging)
					continue
				}

				if roomPath[len(roomPath)-1] != v {
					roomPath = append(roomPath, v)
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
			consumeOneUnit(fg, step.node, step.idx)
		}

		paths = append(paths, roomPath)
	}

	return paths, nil
}
