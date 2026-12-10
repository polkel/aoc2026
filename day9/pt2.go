package day9

import (
	"fmt"
	"strings"
	"time"

	"aoc2026/day3"
)

func solvePart2(input string) string {
	grid := getGrid(input)
	res, _ := deduceGrid3(grid)
	sum := 0

	for row := range len(res) {
		for col := range len(res[0]) {
			elem := res[row][col]
			if elem == '.' || elem == '#' {
				continue
			}

			sum += microMap[elem] * (1 + row + (col * 1000))
		}
	}

	fmt.Println(gridString(res))

	return fmt.Sprintf("The mainboard would take %d microseconds to print.", sum)
}

func gridString(grid [][]rune) string {
	res := ""

	for _, row := range grid {
		res += string(row) + "\n"
	}
	res = strings.ReplaceAll(res, "J", "┘")
	res = strings.ReplaceAll(res, "L", "└")
	res = strings.ReplaceAll(res, "7", "┐")
	res = strings.ReplaceAll(res, "F", "┌")
	res = strings.ReplaceAll(res, "#", "█")
	res = strings.ReplaceAll(res, "-", "─")
	res = strings.ReplaceAll(res, "|", "│")

	return res
}

// Tackling this again.
// Starting this fresh solve for part 2.
// I saw some tips online on the correct algorithm to solve this
// Since DFS or BFS would have too many branches without this

// Some ideas:
// - Make a new deduce grid
//     - Same algo as before
// - Enhance deduce grid
//     - Find '.' that only have two options
//     - This is a fork
//     - Pick an option and place it
//     - deduce grid again exhaustively
//     - Check for any small loops
//     - If any small loops exist, eliminate this option and opt for the second
//     - If no options remain, print a message and return early
//     - If both result in no small loops, no decision is made, move on to the next two-fer
//     - Any time the board is changed, start this algo again
//     - If we go through all the two option '.'s and nothing is left
//     - For now we should just print and return and see whats up :)

func printPercent(originalMissing int, grid [][]rune) {
	missing := 0

	for _, row := range grid {
		for _, trace := range row {
			if trace == '.' {
				missing++
			}
		}
	}
	fmt.Printf("%d percent complete\n\n", ((originalMissing-missing)*100)/originalMissing)
}

func deduceGrid3(grid [][]rune) (grid3 [][]rune, possible bool) {
	gridCopy := copyGrid(grid)
	possible = true

	gridCopy, _ = deduceGrid2(gridCopy)

	changed := true

	missing := 0
	for _, row := range grid {
		for _, trace := range row {
			if trace == '.' {
				missing++
			}
		}
	}

Outer:
	for changed {
		changed = false
		for row, longRow := range gridCopy {
			for col, trace := range longRow {
				// Hunt down '.' with only two possibilities
				if trace != '.' {
					continue
				}
				curr := day3.Coordinate{Row: row, Col: col}
				t := getNode(gridCopy, curr)
				conns := checkConnection2(gridCopy, t)
				traces := findPossibleTraces(conns)
				fmt.Println(gridString(gridCopy))
				printPercent(missing, gridCopy)
				// fmt.Println(string(traces), curr)

				if len(traces) != 2 {
					continue
				}

				// Here is when we iterate between both
				// Pick an option and check for small tiny loopies
				// Then do what we need to do
				// I need a tiny break, idk how to do this
				okTraces := []rune{}

				for _, currTrace := range traces {
					copyGridCopy := copyGrid(gridCopy)
					copyGridCopy[row][col] = currTrace

					copyGridCopy, possible = deduceGrid2(copyGridCopy)
					if !possible {
						continue
					}

					// fmt.Println(gridString(copyGridCopy))

					// Now check for loopies and return if there are loopies (but not complete)

					// If loop, but complete
					// return, we done
					// If loop, but not complete
					// continue
					// If not loop, add to okTraces
					comp, loopy := findLoop(copyGridCopy)
					if comp && loopy {
						return copyGridCopy, true
					} else if loopy {
						continue
					} else if !loopy {
						okTraces = append(okTraces, currTrace)
					}
				}

				// Only 1 possible trace here!
				if len(okTraces) == 1 {
					// fmt.Println(curr, "placed", string(okTraces[0]))
					gridCopy[row][col] = okTraces[0]
					changed = true
					// Run deduce grid, this should work because we did it above
					gridCopy, _ = deduceGrid2(gridCopy)
					// Now with the deduced grid, we run this algo again and find the next viable two-fer
					continue Outer
				}
			}
		}
	}

	// Will break out if there are no more possible two-fers
	// But this state is the furthest along out of all other states we've had so far
	// TODO: Check where we are at after this algo
	return gridCopy, possible
}

func findLoop(grid [][]rune) (complete, loop bool) {
	globalVisited := map[day3.Coordinate]struct{}{}
	maxRow := len(grid)
	maxCol := len(grid[0])

	blocks := 0

	// Count number of #
	for _, rowLong := range grid {
		for _, trace := range rowLong {
			if trace == '#' {
				blocks++
			}
		}
	}

	for row := range maxRow {
	Inner:
		for col := range maxCol {
			currCoord := day3.Coordinate{Row: row, Col: col}
			if _, ok := globalVisited[currCoord]; ok {
				continue
			}
			globalVisited[currCoord] = struct{}{}
			// Don't start no loop unless it's an actual trace
			t := getNode(grid, currCoord)
			if t.trace == '.' || t.trace == '#' {
				continue
			}

			// Check from this point if there are loops
			localVisited := map[day3.Coordinate]struct{}{}
			ends := []node{t}
			for len(ends) != 0 {
				newEnds := []node{}
				for _, end := range ends {
					localVisited[end.location] = struct{}{}
					if end.trace == '.' {
						// If one of the current ends is a '.'
						// We are done, this is not a loop
						continue Inner
					}
					nextEnds := end.nextLocations()
					if len(nextEnds) != 2 {
						printSleep("Something went horribly wrong. Not 2 locations.")
						return false, true
					}
					validNextEnd := []node{}
					hasSelf := false
					// Check index
					for _, nextEnd := range nextEnds {
						if nextEnd.Row < 0 || nextEnd.Col < 0 || nextEnd.Row >= maxRow || nextEnd.Col >= maxCol {
							printSleep("Something went horribly wrong. Out of bounds location.")
							return false, true
						}
						if _, ok := localVisited[nextEnd]; !ok {
							validNextEnd = append(validNextEnd, getNode(grid, nextEnd))
							nextEndNode := getNode(grid, nextEnd)
							for _, nextEndEnd := range nextEndNode.nextLocations() {
								if nextEndEnd == end.location {
									hasSelf = true
								}
							}
						}
					}

					// This is the loop condition!
					if len(validNextEnd) == 0 {
						if len(localVisited) == (maxRow*maxCol)-blocks {
							return true, true
						} else {
							return false, true
						}
					}

					// The next end must lead back to self
					if !hasSelf {
						// fmt.Println(gridString(grid))
						// fmt.Println("Current", end.location, "next", nextEnds)
						// printSleep("Something went horribly wrong. Next rune does not have self.")
						return false, true
					}

					// This cannot be
					// Except for our first scenario where there are actually two valid next ends...
					if len(validNextEnd) > 2 {
						// fmt.Println(gridString(grid))
						// fmt.Println("Current", end.location, "next", validNextEnd)
						// printSleep("Something went horribly wrong. More than 2 valid next ends.")
						return false, true
					}

					// I think now we can say we visited this node globally
					globalVisited[end.location] = struct{}{}

					newEnds = append(newEnds, validNextEnd...)
				}
				ends = newEnds
			}

		}
	}

	return false, false
}

// Returns only definitive traces or returns nothing
// Definitive meaning it's not a '.' or a '#'
func findPossibleTraces(conns map[direction]indicator) []rune {
	res := []rune{}
	b := 0
	c := 0
	f := 0
	for _, v := range conns {
		switch v {
		case blocked:
			b++
		case connection:
			c++
		case free:
			f++
		}
	}

	if c > 2 || b > 2 {
		return res
	}

	// blocked case
	if b == 2 {
		// Just do every case manually...
		// |
		if conns[e] == blocked && conns[w] == blocked {
			res = append(res, '|')
		}
		// -
		if conns[n] == blocked && conns[s] == blocked {
			res = append(res, '-')
		}
		// J
		if conns[e] == blocked && conns[s] == blocked {
			res = append(res, 'J')
		}
		// L
		if conns[w] == blocked && conns[s] == blocked {
			res = append(res, 'L')
		}
		// F
		if conns[n] == blocked && conns[w] == blocked {
			res = append(res, 'F')
		}
		// 7
		if conns[n] == blocked && conns[e] == blocked {
			res = append(res, '7')
		}
		return res
	}

	// connected case
	if c == 2 {
		// Just do every case manually...
		// |
		if conns[n] == connection && conns[s] == connection {
			res = append(res, '|')
		}
		// -
		if conns[e] == connection && conns[w] == connection {
			res = append(res, '-')
		}
		// J
		if conns[n] == connection && conns[w] == connection {
			res = append(res, 'J')
		}
		// L
		if conns[n] == connection && conns[e] == connection {
			res = append(res, 'L')
		}
		// F
		if conns[e] == connection && conns[s] == connection {
			res = append(res, 'F')
		}
		// 7
		if conns[w] == connection && conns[s] == connection {
			res = append(res, '7')
		}
		return res
	}

	if c == 1 {
		if conns[n] == connection {
			if conns[e] != blocked {
				res = append(res, 'L')
			}
			if conns[w] != blocked {
				res = append(res, 'J')
			}
			if conns[s] != blocked {
				res = append(res, '|')
			}
		}
		if conns[e] == connection {
			if conns[n] != blocked {
				res = append(res, 'L')
			}
			if conns[w] != blocked {
				res = append(res, '-')
			}
			if conns[s] != blocked {
				res = append(res, 'F')
			}
		}
		if conns[w] == connection {
			if conns[n] != blocked {
				res = append(res, 'J')
			}
			if conns[e] != blocked {
				res = append(res, '-')
			}
			if conns[s] != blocked {
				res = append(res, '7')
			}
		}
		if conns[s] == connection {
			if conns[n] != blocked {
				res = append(res, '|')
			}
			if conns[e] != blocked {
				res = append(res, 'F')
			}
			if conns[w] != blocked {
				res = append(res, '7')
			}
		}
		return res
	}

	// Need to complete this!
	// For the other possibilities!
	// |
	if conns[n] != blocked && conns[s] != blocked {
		res = append(res, '|')
	}
	// -
	if conns[e] != blocked && conns[w] != blocked {
		res = append(res, '-')
	}
	// J
	if conns[n] != blocked && conns[w] != blocked {
		res = append(res, 'J')
	}
	// L
	if conns[n] != blocked && conns[e] != blocked {
		res = append(res, 'L')
	}
	// F
	if conns[e] != blocked && conns[s] != blocked {
		res = append(res, 'F')
	}
	// 7
	if conns[w] != blocked && conns[s] != blocked {
		res = append(res, '7')
	}

	return res
}

// Same as before, but just using the new helpers
// possible would be false if we end up trying to deduce something that can't exist
// due to wrong orientation!
func deduceGrid2(grid [][]rune) (grid2 [][]rune, possible bool) {
	gridCopy := copyGrid(grid)
	changed := true

	// defer func() {
	// 	fmt.Println("Before")
	// 	fmt.Println(gridString(grid))
	// 	fmt.Println("After")
	// 	fmt.Println(gridString(gridCopy))
	// }()

	for changed {
		changed = false
		for row, longRow := range gridCopy {
			for col, trace := range longRow {
				if trace != '.' {
					continue
				}
				currCoord := day3.Coordinate{Row: row, Col: col}

				t := getNode(gridCopy, currCoord)

				conns := checkConnection2(gridCopy, t)
				b := 0
				c := 0
				for _, v := range conns {
					switch v {
					case blocked:
						b++
					case connection:
						c++
					}
				}

				// This is the impossible case
				if b > 2 || c > 2 {
					printSleep(fmt.Sprintf("Found an improbable node at %v. Returning early.", t))
					return gridCopy, false
				}

				traces := findPossibleTraces(conns)
				if len(traces) == 1 {
					changed = true
					gridCopy[row][col] = traces[0]
				}

			}
		}
	}

	return gridCopy, true
}

func printSleep(input string) {
	fmt.Println(input)
	time.Sleep(300 * time.Millisecond)
}

// Return the connection state for each direction
// As it is, without simplifying
// Without assuming from the current rune!
// So you can run this on a rune that is '7' that has incorrect connections
// This is neighbor based.
func checkConnection2(grid [][]rune, t node) map[direction]indicator {
	allDirs := []direction{n, e, s, w}
	res := map[direction]indicator{}

	maxRow := len(grid)
	maxCol := len(grid[0])

	for _, dir := range allDirs {
		newLoc := addCoordinates(t.location, movement[dir])
		// Check if newLoc is out of bounds
		// if it is, then this direction is BLOCKED
		if newLoc.Row < 0 || newLoc.Col < 0 || newLoc.Row >= maxRow || newLoc.Col >= maxCol {
			res[dir] = blocked
			continue
		}
		neighbor := getNode(grid, newLoc)

		if neighbor.trace == '.' {
			res[dir] = free
			continue
		}
		res[dir] = blocked
		// If that neighbor connects back to this current coordinate, then it's a connection
		paths := neighbor.nextLocations()
		for _, path := range paths {
			if path == t.location {
				res[dir] = connection
			}
		}
	}
	return res
}

type node struct {
	trace    rune
	location day3.Coordinate
}

func addCoordinates(a, b day3.Coordinate) day3.Coordinate {
	return day3.Coordinate{
		Row: a.Row + b.Row, Col: a.Col + b.Col,
	}
}

var movement = map[direction]day3.Coordinate{
	n: {
		Row: -1,
		Col: 0,
	},
	e: {
		Row: 0,
		Col: 1,
	},
	s: {
		Row: 1,
		Col: 0,
	},
	w: {
		Row: 0,
		Col: -1,
	},
}

func getNode(grid [][]rune, loc day3.Coordinate) node {
	return node{
		trace:    grid[loc.Row][loc.Col],
		location: loc,
	}
}

// This is based on the rune's shape!
func (t node) nextLocations() []day3.Coordinate {
	res := []day3.Coordinate{}
	switch t.trace {
	case '|':
		res = append(res, addCoordinates(t.location, movement[n]))
		res = append(res, addCoordinates(t.location, movement[s]))
	case '-':
		res = append(res, addCoordinates(t.location, movement[e]))
		res = append(res, addCoordinates(t.location, movement[w]))
	case '7':
		res = append(res, addCoordinates(t.location, movement[s]))
		res = append(res, addCoordinates(t.location, movement[w]))
	case 'F':
		res = append(res, addCoordinates(t.location, movement[s]))
		res = append(res, addCoordinates(t.location, movement[e]))
	case 'L':
		res = append(res, addCoordinates(t.location, movement[n]))
		res = append(res, addCoordinates(t.location, movement[e]))
	case 'J':
		res = append(res, addCoordinates(t.location, movement[n]))
		res = append(res, addCoordinates(t.location, movement[w]))
	case '.':
		res = append(res, addCoordinates(t.location, movement[n]))
		res = append(res, addCoordinates(t.location, movement[w]))
		res = append(res, addCoordinates(t.location, movement[s]))
		res = append(res, addCoordinates(t.location, movement[e]))
	}
	return res
}
