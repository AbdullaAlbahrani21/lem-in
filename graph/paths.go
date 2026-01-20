package graph

import (
	"fmt"
	"lem-in/parser"
)

// ExtractPaths decomposes the max-flow result into individual paths.
// It returns paths as slices of ROOM IDs
func ExtractPaths(fg *FlowGraph, farm parser.Farm, source, sink int) ([][]int, error) {
	type step struct{ node, idx int } // record forward edges used

	// DFS that tries to reach sink following edges that carry flow.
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
			break // no more source->sink flow paths
		}

		// Convert edge-walk to room IDs.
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

			// Record movement ONLY on real tunnel edges: out(u) to in(v)
			if isOutNode(from) && isInNode(to) {
				currentRoomID := roomIDOfNode(from)
				nextRoomID := roomIDOfNode(to)

				if !isNeighbor(farm, currentRoomID, nextRoomID) {
					// Not a real tunnel step, ignore
					continue
				}

				if roomPath[len(roomPath)-1] != nextRoomID {
					roomPath = append(roomPath, nextRoomID)
				}
			}
		}

		// Consume exactly 1 unit of flow along the extracted path.
		for _, step := range pathEdges {
			consumeOneUnit(fg, step.node, step.idx)
		}

		paths = append(paths, roomPath)
	}

	return paths, nil
}
