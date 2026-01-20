# Lem-in

## Overview

**Lem-in** is a Go implementation of the classic graph traversal and flow optimization problem, where a given number of ants must travel from a **start room** to an **end room** in the **minimum number of turns** without collisions.

The program reads a textual map description from standard input, builds an internal graph representation, finds optimal paths, assigns ants efficiently across those paths, and simulates the ants’ movement step by step.

This project demonstrates concepts such as:
- Graph construction and normalization
- Pathfinding and flow distribution
- Turn-based simulation
- Structured parsing and validation in Go

---

## Project Structure


lem-in/
├── main.go
├── go.mod
├── graph/
│ ├── assign.go
│ ├── flow.go
│ ├── helpers.go
│ ├── normalize.go
│ ├── paths.go
│ ├── sim.go
│ └── structs.go
├── parser/
│ ├── parser.go
│ ├── helpers.go
│ └── structs.go
├── testdata/
│ ├── valid.txt
│ └── invalid.txt
└── notes.txt


---

## Requirements

- Go 1.20 or later
- Terminal environment (Linux, macOS, or Windows)

---

## Installation

```bash
git clone <repository-url>
cd lem-in

go build

./lem-in < testdata/valid.txt

or

go run . < testdata/valid.txt


##The input consists of:

1.Number of ants

2.Room definitions in the format:

room_name x y


3.Links between rooms in the format:

room1-room2


4.Commands and comments:

##start defines the start room
##end defines the end room
# denotes a comment

Example Input
4
##start
A 0 0
B 1 0
##end
C 2 0
A-B
B-C

##Output Format

The original input is printed first

Each subsequent line represents one turn

Ant movements are displayed as:

L<ant_number>-<room_name>

Multiple movements in a turn are separated by spaces

Example Output
L1-B L2-B
L1-C L2-C
L3-B L4-B
L3-C L4-C

## Error Handling

The program exits with an error if:

The number of ants is invalid

Start or end rooms are missing or duplicated

Room definitions are malformed

Links reference undefined rooms

No valid path exists between start and end

Testing

Sample test cases are available in the testdata directory.

./lem-in < testdata/valid.txt
./lem-in < testdata/invalid.txt

## Authors

Mohammed Alaali
Abdulla Albahrani


## License

This project is provided for educational purposes.