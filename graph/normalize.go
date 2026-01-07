package graph

import (
	"fmt"
	"lem-in/parser"
)

func NormalizePaths(farm parser.Farm, pathIDs [][]int) ([]Path, error) {
	if len(pathIDs) == 0 { // probably redundant
		return nil, fmt.Errorf("no paths")
	}

	output := make([]Path, 0, len(pathIDs))

	for pathID, path := range pathIDs {
		if len(path) < 2 { // probably redundant, handled by parser
			return nil, fmt.Errorf("path %d too short", pathID)
		}
		if path[0] != farm.StartID || path[len(path)-1] != farm.EndID { // probably redundant, handled by parser
			return nil, fmt.Errorf("path %d does not start/end correctly", pathID)
		}

		names := make([]string, len(path))
		for i, roomID := range path {
			if roomID < 0 || roomID >= len(farm.Rooms) { // probably redundant, handled by ExtractPaths
				return nil, fmt.Errorf("path %d has invalid room id %d", pathID, roomID)
			}
			names[i] = farm.Rooms[roomID].Name
		}

		output = append(output, Path{
			Rooms: append([]int(nil), path...), // copy for safety
			Names: names,
			Len:   len(path) - 1,
		})	
	}

	return output, nil
}
