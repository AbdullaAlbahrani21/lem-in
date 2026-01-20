package graph

import "sort"

// AssignAnts assigns ants to paths to minimize total turns.
// Returns a slice `antToPath` where antToPath[antID] = pathIndex,
// with antID starting at 1..nAnts (index 0 unused for convenience).
func AssignAnts(nAnts int, paths []Path) []int {
	antToPath := make([]int, nAnts+1) // 1-based indexing for ants

	// Ensure deterministic behavior: sort paths by Len (then tie-break by index)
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

	// Each ant goes to the path with minimal (Len + Assigned).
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
