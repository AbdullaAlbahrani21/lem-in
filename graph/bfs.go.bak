package graph

import "lem-in/parser"

// ShortestPathBFS returns the shortest path from StartID to EndID as a slice of room IDs.
func ShortestPathBFS(farm parser.Farm) ([]int, bool) {
	n := len(farm.Rooms)

	visited := make([]bool, n)
	prev := make([]int, n)
	// Change sentinel value in prev from 0 to -1
	for i := range prev {
		prev[i] = -1
	}

	// Simple queue using a slice + head index
	queue := make([]int, 0, n)
	head := 0

	start := farm.StartID
	end := farm.EndID

	visited[start] = true
	queue = append(queue, start)

	for head < len(queue) {
		current := queue[head]
		head++

		if current == end {
			break
		}

		for _, neighbor := range farm.Adj[current] {
			if visited[neighbor] {
				continue
			}
			visited[neighbor] = true
			prev[neighbor] = current
			queue = append(queue, neighbor)
		}
	}

	if !visited[end] { // Should be unreachable
		return nil, false
	}

	// Reconstruct path by walking prev[] backwards from end to start
	path := make([]int, 0)
	for i := end; i != -1; i = prev[i] {
		path = append(path, i)
		if i == start { // probably unreachable
			break
		}
	}

	// Reverse path in-place
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}

	// Sanity: path must start at start and end at end
	if len(path) == 0 || path[0] != start || path[len(path)-1] != end {
		return nil, false
	}

	return path, true
}
