package graph

import (
	"lem-in/parser"
)

func NormalizePaths(farm parser.Farm, pathIDs [][]int) ([]Path, error) {
	output := make([]Path, 0, len(pathIDs))

	for _, path := range pathIDs {
		names := make([]string, len(path))
		for i, roomID := range path {
			names[i] = farm.Rooms[roomID].Name
		}

		output = append(output, Path{
			Rooms: append([]int(nil), path...),
			Names: names,
			Len:   len(path) - 1,
		})
	}

	return output, nil
}
