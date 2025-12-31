package parser

import (
	"fmt"
	"strconv"
	"strings"
)

func parsePositiveInt(s string) (int, bool) {
	// Strict: no leading +/-, no spaces, must be > 0
	if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil || n == 0 {
		return 0, false
	}
	return n, true
}

func parseRoomLine(line string) (Room, bool) {
	// Format: name x y (space-separated)
	parts := strings.Fields(line)
	if len(parts) != 3 {
		return Room{}, false
	}
	name := parts[0]
	x, err1 := strconv.Atoi(parts[1])
	y, err2 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil {
		return Room{}, false
	}
	return Room{Name: name, X: x, Y: y}, true
}

func isLinkLine(line string) bool {
	// A link is name1-name2 with exactly one hyphen, no spaces.
	// (Room names have no spaces, so this is safe.)
	if strings.ContainsAny(line, " \t") {
		return false
	}
	if strings.Count(line, "-") != 1 {
		return false
	}
	parts := strings.Split(line, "-")
	return len(parts) == 2 && parts[0] != "" && parts[1] != ""
}

func parseLinkLine(line string) (string, string, bool) {
	parts := strings.Split(line, "-")
	a := parts[0]
	b := parts[1]
	return a, b, true
}

// Optional helper for debugging (not used now)
func (f Farm) String() string {
	return fmt.Sprintf("Ants=%d Rooms=%d Links=%d Start=%d End=%d",
		f.Ants, len(f.Rooms), countEdges(f.Adj), f.StartID, f.EndID)
}

func countEdges(adj [][]int) int {
	sum := 0
	for _, n := range adj {
		sum += len(n)
	}
	return sum / 2
}
