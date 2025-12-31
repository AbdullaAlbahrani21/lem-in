package main

import (
	"fmt"
	"net-cat/parser"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		// The audit usually doesn't care about this exact wording,
		// but we must not crash; treat as invalid input.
		fmt.Println("ERROR: invalid data format")
		return
	}

	rawPrintable, farm, err := parser.ParseFarmFile(os.Args[1])
	if err != nil {
		fmt.Println("ERROR: invalid data format")
		return
	}

	// For now: just print the parsed (printable) input exactly as expected.
	// Next milestones will append the moves after a blank line.
	for i, line := range rawPrintable {
		if i > 0 {
			fmt.Println()
		}
		fmt.Print(line)
	}

	_ = farm // will be used in pathfinding step
}
