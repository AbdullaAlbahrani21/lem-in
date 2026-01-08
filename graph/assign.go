package graph

import "sort"

// AssignAnts assigns ants to paths to minimize total turns.
// Returns a slice `antToPath` where antToPath[antID] = pathIndex,
// with antID starting at 1..nAnts (index 0 unused for convenience).
//
// This mutates paths[i].Assigned.
func AssignAnts(nAnts int, paths []Path) []int {
	antToPath := make([]int, nAnts+1) // 1-based indexing for ants

	// Defensive: if there is 1 path, all ants go there.
	if len(paths) == 1 {
		for ant := 1; ant <= nAnts; ant++ {
			antToPath[ant] = 0
			paths[0].Assigned++
		}
		return antToPath
	}

	// Ensure deterministic behavior: sort paths by Len (then tie-break by index)
	// But we must not lose the original order in `paths` if you rely on it later.
	// We'll sort indices instead.
	pathIdx := make([]int, len(paths))
	for i := range pathIdx {
		pathIdx[i] = i
	}
	sort.Slice(pathIdx, func(i, j int) bool {
		pi, pj := pathIdx[i], pathIdx[j]
		if paths[pi].Len != paths[pj].Len {
			return paths[pi].Len < paths[pj].Len
		}
		return pi < pj
	})

	// Greedy assignment:
	// each ant goes to the path with minimal (Len + Assigned).
	for ant := 1; ant <= nAnts; ant++ {
		bestPath := pathIdx[0]
		bestScore := paths[bestPath].Len + paths[bestPath].Assigned

		for _, path := range pathIdx[1:] {
			score := paths[path].Len + paths[path].Assigned
			if score < bestScore {
				bestPath = path
				bestScore = score
			}
		}

		antToPath[ant] = bestPath
		paths[bestPath].Assigned++
	}

	return antToPath
}
