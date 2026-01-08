package graph

import (
	"fmt"
	"lem-in/parser"
	"sort"
	"strconv"
	"strings"
)

// SimulateMoves produces the movement lines (each line = one turn) for the given paths,
// using antToPath assignment (1..nAnts) and paths[i].Assigned counts.
//
// Precondition: paths are node-disjoint (except start/end), and each path starts at start and ends at end.
func SimulateMoves(farm parser.Farm, paths []Path, antToPath []int) ([]string, error) {
	nAnts := farm.Ants
	if nAnts == 0 { // probably redundant
		return nil, fmt.Errorf("no ants")
	}
	if len(paths) == 0 { // probably redundant
		return nil, fmt.Errorf("no paths")
	}
	if len(antToPath) != nAnts+1 { // probably redundant
		return nil, fmt.Errorf("antToPath length mismatch")
	}

	// For each path, build a queue of ants assigned to it in increasing ant ID order.
	assignedQueues := make([][]int, len(paths))
	for ant := 1; ant <= nAnts; ant++ {
		path := antToPath[ant]
		if path < 0 || path >= len(paths) { // probably redundant
			return nil, fmt.Errorf("invalid path index for ant %d", ant)
		}
		assignedQueues[path] = append(assignedQueues[path], ant)
	}

	// For each path, positions[k] holds the ant ID currently in room index k of that path.
	// We do not store index 0 (start) because start can hold unlimited ants and is implicit.
	// Indices run 1..last (where last is end). End can hold multiple ants, but we can still store it.

	states := make([]pathState, len(paths))
	for i := range paths {
		states[i] = pathState{
			positions:  make([]int, len(paths[i].Names)), // positions[0] unused
			nextAntIdx: 0,
		}
	}

	movedToEnd := 0
	lines := make([]string, 0, 128)

	// Continue until all ants are at end
	for movedToEnd < nAnts {
		moves := make([]move, 0)

		for pathIdx := range paths {
			path := paths[pathIdx]
			state := &states[pathIdx]
			last := len(path.Names) - 1 // end index in path

			// 1) Move ants forward along the path (from end backward to 1)
			// We move from last-1 down to 1 into i+1 if empty OR i+1 is end (end can stack).
			for i := last - 1; i >= 1; i-- {
				ant := state.positions[i]
				if ant == 0 {
					continue
				}

				next := i + 1
				// If next is end, always allowed (stacking at end)
				if next == last {
					state.positions[i] = 0
					// We don't need to store multiple ants at end; but for printing we treat it as a move.
					// We'll temporarily place it, then immediately "count it" and clear that slot.
					moves = append(moves, move{
						ant:  ant,
						text: "L" + strconv.Itoa(ant) + "-" + path.Names[last],
					})
					movedToEnd++
					// do not occupy end slot permanently (end has infinite capacity)
					continue
				}

				// For intermediate rooms: must be empty
				if state.positions[next] == 0 {
					state.positions[i] = 0
					state.positions[next] = ant
					moves = append(moves, move{
						ant:  ant,
						text: "L" + strconv.Itoa(ant) + "-" + path.Names[next],
					})
				}
			}

			// 2) Inject a new ant from start into room index 1 if possible
			// You can inject at most one ant per path per turn (because the first tunnel is capacity 1 per turn).
			if state.nextAntIdx < len(assignedQueues[pathIdx]) {
				if last == 1 {
					// Special case: path is start->end directly.
					// We can send one ant directly to end per turn on this path.
					ant := assignedQueues[pathIdx][state.nextAntIdx]
					state.nextAntIdx++
					moves = append(moves, move{
						ant:  ant,
						text: "L" + strconv.Itoa(ant) + "-" + path.Names[last],
					})
					movedToEnd++
				} else if state.positions[1] == 0 {
					ant := assignedQueues[pathIdx][state.nextAntIdx]
					state.nextAntIdx++
					state.positions[1] = ant
					moves = append(moves, move{
						ant:  ant,
						text: "L" + strconv.Itoa(ant) + "-" + path.Names[1],
					})
				}
			}
		}

		sort.Slice(moves, func(i, j int) bool {
			return moves[i].ant < moves[j].ant
		})

		out := make([]string, 0, len(moves))
		for _, m := range moves {
			out = append(out, m.text)
		}

		if len(out) > 0 {
			lines = append(lines, strings.Join(out, " "))
		} else {
			// If nothing moved but not all ants at end, we'd be stuck => bug or inconsistent assignment.
			return nil, fmt.Errorf("simulation stuck before all ants reached end")
		}
	}

	return lines, nil
}
