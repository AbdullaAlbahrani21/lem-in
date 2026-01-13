package main

import (
	"fmt"
	"lem-in/graph"
	"lem-in/parser"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		// The audit usually doesn't care about this exact wording,
		// but we must not crash; treat as invalid input.
		fmt.Println("ERROR: file not provided.")
		return
	}

	printable, farm, err := parser.ParseFarmFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: file pasrsing failed.")
		return
	}

	fg, source, sink := graph.BuildFlowNetwork(farm)
	maxFlow := fg.MaxFlowEdmondsKarp(source, sink)
	if maxFlow == 0 {
		fmt.Println("ERROR: No path from start to end.")
		return
	}

	pathIDs, err := graph.ExtractPaths(fg, farm, source, sink)
	if err != nil {
		fmt.Println("ERROR: failed to extract paths.")
		return
	}

	paths, err := graph.NormalizePaths(farm, pathIDs)
	if err != nil {
		fmt.Println("ERROR: failed to normalize paths")
		return
	}

	antToPath := graph.AssignAnts(farm.Ants, paths)

	moves, err := graph.SimulateMoves(farm, paths, antToPath)
	if err != nil {
		fmt.Println("ERROR: failed simulation")
		return
	}

	for _, line := range printable {
		fmt.Println(line)
	}

	fmt.Println()

	for _, line := range moves {
		fmt.Println(line)
	}

}
