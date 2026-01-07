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
func ExtractDisjointPaths(fg *FlowGraph, farm parser.Farm, source, sink int) ([][]int, error) {
	paths := make([][]int, 0)

	// Quick check: source should be out(start), sink should be in(end)
	if source != outNode(farm.StartID) || sink != inNode(farm.EndID) {
		return nil, fmt.Errorf("unexpected source/sink mapping")
	}

	for {
		// If there is no outgoing edge from source that carries flow, we are done.
		foundStart := false
		for ei := range fg.graph[source] {
			if flowOnEdge(fg, source, ei) > 0 {
				foundStart = true
				break
			}
		}
		if !foundStart {
			break
		}

		// Walk one unit of flow from source to sink.
		u := source
		roomPath := make([]int, 0, len(farm.Rooms))

		// We are conceptually at the start room.
		roomPath = append(roomPath, farm.StartID)

		// Record the exact edges used so we can consume them afterward.
		type step struct{ u, ei int }
		used := make([]step, 0, 32)

		// Safety cap to prevent infinite loops in case of a bug.
		// In a correct node-split disjoint-path setup, a path won't be longer than 2*nRooms.
		limit := 2*len(farm.Rooms) + 5

		for hops := 0; hops < limit && u != sink; hops++ {
			nextFound := false

			for ei := range fg.graph[u] {
				if flowOnEdge(fg, u, ei) <= 0 {
					continue
				}
				v := fg.graph[u][ei].to

				used = append(used, step{u: u, ei: ei})
				u = v
				nextFound = true

				// Whenever we arrive at an in-node, that corresponds to "entering" a room.
				if isInNode(u) {
					rid := roomIDOfNode(u)
					// Avoid duplicates if any weirdness occurs
					if roomPath[len(roomPath)-1] != rid {
						roomPath = append(roomPath, rid)
					}
				}
				break
			}

			if !nextFound {
				return nil, fmt.Errorf("stuck while extracting a flow path")
			}
		}

		if u != sink {
			return nil, fmt.Errorf("failed to reach sink while extracting a flow path")
		}

		// Ensure end room is included (sink is in(end), so it should already be appended)
		if roomPath[len(roomPath)-1] != farm.EndID {
			roomPath = append(roomPath, farm.EndID)
		}

		// Consume exactly 1 unit of flow along this extracted path
		for _, st := range used {
			consumeOneUnit(fg, st.u, st.ei)
		}

		paths = append(paths, roomPath)
	}

	return paths, nil
}
