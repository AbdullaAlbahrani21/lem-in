package parser

type Room struct {
	Name string
	X    int
	Y    int
	ID   int // potentially redundant, might remove later
}

type Farm struct {
	Ants     int
	Rooms    []Room
	NameToID map[string]int
	Adj      [][]int
	StartID  int
	EndID    int
}
