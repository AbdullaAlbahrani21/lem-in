package parser

import (
	"bufio"
	"errors"
	"os"
	"strings"
)

// Parser-facing errors.
// main.go prints these verbatim.
var (
	ErrInvalid      = errors.New("INPUT ERROR: invalid data format. please check README.MD file for usage info")
	ErrOpen         = errors.New("INPUT ERROR: unable to open input file")
	ErrCommand      = errors.New("INPUT ERROR: unknown command found")
	ErrAnts         = errors.New("INPUT ERROR: Invalid number of ants")
	ErrName         = errors.New("INPUT ERROR: room name must not start with '#' or 'L'")
	ErrDuplName     = errors.New("INPUT ERROR: room names must not be duplicated")
	ErrTunnel       = errors.New("INPUT ERROR: no tunnels defined")
	ErrTunnelFormat = errors.New("INPUT ERROR: tunnel formatting error")
	ErrDuplTunnel   = errors.New("INPUT ERROR: tunnels must not be duplicated")
	ErrStartEnd     = errors.New("INPUT ERROR: start or end room undefined")
	ErrCoordinates  = errors.New("INPUT ERROR: duplicate coordinates found")
)

func ParseFarmFile(path string) (printable []string, farm Farm, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, Farm{}, ErrOpen
	}
	defer f.Close()

	farm = Farm{
		NameToID: make(map[string]int),
		StartID:  -1,
		EndID:    -1,
	}

	sc := bufio.NewScanner(f)

	// Parsing phases:
	// 1) ants
	// 2) rooms (until we see a link line name1-name2)
	// 3) links
	const (
		phaseAnts  = 0
		phaseRooms = 1
		phaseLinks = 2
	)
	phase := phaseAnts

	// When we read ##start or ##end, the *next room line* defines that room.
	nextIsStart := false
	nextIsEnd := false

	// Track duplicates for tunnels (e.g. 0-2 and 2-0 are considered the same)
	edgeSet := make(map[[2]int]struct{})
	coordSet := make(map[[2]int]struct{})

	lineNo := 0
	for sc.Scan() {
		lineNo++
		line := strings.TrimRight(sc.Text(), "\r")

		trim := strings.TrimSpace(line)
		if trim == "" {
			// Empty lines are usually not expected; treat as invalid to be strict.
			return nil, Farm{}, ErrInvalid
		}

		// Comments / commands handling
		if strings.HasPrefix(trim, "#") {
			if strings.HasPrefix(trim, "##") {
				// Commands
				switch trim {
				case "##start":
					// meaningful command; include in printable output
					printable = append(printable, trim)
					nextIsStart = true
					nextIsEnd = false
				case "##end":
					printable = append(printable, trim)
					nextIsEnd = true
					nextIsStart = false
				default:
					return nil, Farm{}, ErrCommand
				}
			} else {
				printable = append(printable, trim)
			}
			continue
		}

		// Not a comment/command: must be ants/room/link depending on phase.
		switch phase {
		case phaseAnts:
			ants, ok := parsePositiveInt(trim)
			if !ok {
				return nil, Farm{}, ErrAnts
			}
			farm.Ants = ants
			printable = append(printable, trim)
			phase = phaseRooms

		case phaseRooms:
			// If it looks like a link line, switch to links phase and re-handle.
			if isLinkLine(trim) {
				phase = phaseLinks
				// fallthrough by handling as link below
			} else {
				room, ok := parseRoomLine(trim)
				if !ok {
					return nil, Farm{}, ErrInvalid
				}

				// Validate room name rules
				if strings.HasPrefix(room.Name, "L") || strings.HasPrefix(room.Name, "#") {
					return nil, Farm{}, ErrName
				}
				// if strings.ContainsAny(room.Name, " \t") { // Technically redundant because we used Fields earlier, could remove
				// 	return nil, Farm{}, ErrInvalid
				// }
				if _, exists := farm.NameToID[room.Name]; exists {
					return nil, Farm{}, ErrDuplName
				}

				coordKey := [2]int{room.X, room.Y}
				if _, exists := coordSet[coordKey]; exists {
					return nil, Farm{}, ErrCoordinates
				}
				coordSet[coordKey] = struct{}{}

				room.ID = len(farm.Rooms)
				farm.Rooms = append(farm.Rooms, room)
				farm.NameToID[room.Name] = room.ID
				farm.Adj = append(farm.Adj, []int{}) // reserve slot

				if nextIsStart {
					if farm.StartID != -1 {
						return nil, Farm{}, ErrInvalid
					}
					farm.StartID = room.ID
					nextIsStart = false
				} else if nextIsEnd {
					if farm.EndID != -1 {
						return nil, Farm{}, ErrInvalid
					}
					farm.EndID = room.ID
					nextIsEnd = false
				}
				printable = append(printable, trim)
				continue
			}

			// If we switched phase, continue into link handling.
			fallthrough

		case phaseLinks:
			// Once in links phase, rooms are no longer allowed.
			if !isLinkLine(trim) {
				// a stray room line after links started is invalid
				return nil, Farm{}, ErrInvalid
			}

			A, B, ok := parseLinkLine(trim)
			if !ok {
				return nil, Farm{}, ErrInvalid
			}

			// Check whether rooms exist, and don't allow self-linking
			idA, okA := farm.NameToID[A]
			idB, okB := farm.NameToID[B]
			if !okA || !okB || (idA == idB) {
				return nil, Farm{}, ErrTunnelFormat
			}

			// incorporate bidirectionality to recognize mirrors
			if idA > idB {
				idA, idB = idB, idA
			}
			key := [2]int{idA, idB}
			if _, exists := edgeSet[key]; exists {
				return nil, Farm{}, ErrDuplTunnel
			}
			edgeSet[key] = struct{}{}

			// Add undirected edge
			farm.Adj[idA] = append(farm.Adj[idA], idB)
			farm.Adj[idB] = append(farm.Adj[idB], idA)

			printable = append(printable, trim)

		default: // Likely unreachable
			return nil, Farm{}, ErrInvalid
		}
	}

	if err := sc.Err(); err != nil {
		return nil, Farm{}, ErrInvalid
	}

	// Final validations
	// if farm.Ants <= 0 { // Redundant, already checked in parsePositiveInt
	// 	return nil, Farm{}, ErrInvalid
	// }
	if farm.StartID == -1 || farm.EndID == -1 {
		return nil, Farm{}, ErrStartEnd
	}
	// if farm.StartID == farm.EndID { // Redundant, room name uniqueness is already enforced
	// 	return nil, Farm{}, ErrInvalid
	// }
	// If ##start/##end was last line, invalid
	if nextIsStart || nextIsEnd {
		return nil, Farm{}, ErrInvalid
	}
	// Must have at least one link for any meaningful run
	if len(edgeSet) == 0 {
		return nil, Farm{}, ErrTunnel
	}

	return printable, farm, nil
}
