package day12

import (
	"fmt"
	"strings"

	"aoc2026/day3"
	"aoc2026/day9"
)

// Well, I'm at a loss.

// Full disclaimer, I didn't really know how to start this problem because
// fundamentally it's crazy. From the inputs and the problem it seems crazy to find the shortest path in
// in recursive mode.
// The problem only poses that in mundane mode, the entrances are only in the middle.
// However, I read somewhere that all of the recursive maps when expanded actually also have
// valid entrances and exits only in the middle rooms.
// If I can prove that this is true for each recursive room's expansion and that any entrance
// outside of the middle rooms lead only to dead ends, then I think we can comfortably be okay with this
// assumption

// So that's the first thing I have to do.
// Prove only the centers are valid exits/entrances.
// This is the worst part about AoC.
// There are assumptions that aren't stated. But also wouldn't be obvious unless you started to
// explore stuff.
// I was stuck on just speculating this problem and solving for the most complex scenario.
// However, even on visual inspection of the test data, this isn't immediately obvious.

// So first objective. Prove deadends.

// Okay so we proved that there are dead ends based on this solvePart1 chunk below
// Everything in both test and non-test inputs enter and exit right in the very middle of both
// mundane and recursive modes

// Oops, I deleted what I mentioned above

// So now we have to calculate the recursive cost of each rune

// Essentially we just calculated the cost of traversing each room for each recursion until we got to recursion 8.
// Then it was as simple as finding the cost of traversing the recursive room for T from east to west.
// Happy holidays.

func solvePart1(input string) string {
	rooms := getRooms(input)

	// Now we have the mundane cost of every map
	// We need to prove that from the borders of every recursive map, you can only reach the borders via the centers

	costs := map[rune]cost{}
	for k, room := range rooms {
		costs[k] = findMundaneCost(room.mundane)
	}

	for range 9 {
		newCosts := map[rune]cost{}
		for k, room := range rooms {
			newCost := findRecursiveCost(room.recursive, costs)
			newCosts[k] = newCost
		}
		costs = newCosts
	}

	// We are looking for room 'T' for east to west or vice versa
	return fmt.Sprintf("The fewest steps required to cross the 8 recursions of 'T' from west to east is %d.\n", costs['T'][day9.E][day9.W]-1)
}

type recursivePos struct {
	pos  day3.Coordinate
	from day9.Direction
}

func getNextCoordsRecursive(grid [][]rune, costs map[rune]cost, pos recursivePos) []recursivePos {
	res := []recursivePos{}

	height := len(grid)
	width := len(grid[0])

	currRune := grid[pos.pos.Row][pos.pos.Col]
	nextPos := []recursivePos{}

	for dir := range costs[currRune][pos.from] {
		switch dir {
		case day9.N:
			nextPos = append(nextPos, recursivePos{
				pos:  day3.Coordinate{Row: pos.pos.Row - 1, Col: pos.pos.Col},
				from: day9.S,
			})
		case day9.E:
			nextPos = append(nextPos, recursivePos{
				pos:  day3.Coordinate{Row: pos.pos.Row, Col: pos.pos.Col + 1},
				from: day9.W,
			})
		case day9.W:
			nextPos = append(nextPos, recursivePos{
				pos:  day3.Coordinate{Row: pos.pos.Row, Col: pos.pos.Col - 1},
				from: day9.E,
			})
		case day9.S:
			nextPos = append(nextPos, recursivePos{
				pos:  day3.Coordinate{Row: pos.pos.Row + 1, Col: pos.pos.Col},
				from: day9.N,
			})
		}
	}

	// Now we need to check each nextPos to see if it's valid
	for _, next := range nextPos {
		if next.pos.Row < 0 || next.pos.Col < 0 || next.pos.Row > height-1 || next.pos.Col > width-1 {
			continue
		}
		res = append(res, next)
	}

	return res
}

func getNextCoordsRecursiveSteps(grid [][]rune, costs map[rune]cost, pos recursivePos) []recursivePosSteps {
	res := []recursivePosSteps{}
	height := len(grid)
	width := len(grid[0])

	currRune := grid[pos.pos.Row][pos.pos.Col]
	nextPos := []recursivePosSteps{}

	for dir := range costs[currRune][pos.from] {
		switch dir {
		case day9.N:
			nextPos = append(nextPos, recursivePosSteps{
				pos:   day3.Coordinate{Row: pos.pos.Row - 1, Col: pos.pos.Col},
				from:  day9.S,
				steps: costs[currRune][pos.from][day9.N],
			})
		case day9.E:
			nextPos = append(nextPos, recursivePosSteps{
				pos:   day3.Coordinate{Row: pos.pos.Row, Col: pos.pos.Col + 1},
				from:  day9.W,
				steps: costs[currRune][pos.from][day9.E],
			})
		case day9.W:
			nextPos = append(nextPos, recursivePosSteps{
				pos:   day3.Coordinate{Row: pos.pos.Row, Col: pos.pos.Col - 1},
				from:  day9.E,
				steps: costs[currRune][pos.from][day9.W],
			})
		case day9.S:
			nextPos = append(nextPos, recursivePosSteps{
				pos:   day3.Coordinate{Row: pos.pos.Row + 1, Col: pos.pos.Col},
				from:  day9.N,
				steps: costs[currRune][pos.from][day9.S],
			})
		}
	}

	// Now we need to check each nextPos to see if it's valid
	for _, next := range nextPos {
		if next.pos.Row < 0 || next.pos.Col < 0 || next.pos.Row > height-1 || next.pos.Col > width-1 {
			continue
		}
		res = append(res, next)
	}

	return res
}

// Transforms the text input into a map[rune]roomMap.
// The key is the room's rune.
func getRooms(input string) map[rune]roomMap {
	res := map[rune]roomMap{}

	// Assume that the text input is in a standard structure.
	// Where every 3 blocks of text make up a single room

	trimmed := strings.TrimSpace(input)
	blocks := strings.Split(trimmed, "\n\n")
	for i := 0; i < len(blocks); i += 3 {
		identifier := blocks[i]
		recursive := blocks[i+1]
		mundane := blocks[i+2]
		// This should get the rune of the room
		runeID := rune(identifier[len(identifier)-3])
		res[runeID] = roomMap{mundane: mundane, recursive: recursive}
	}

	return res
}

type roomMap struct {
	mundane   string
	recursive string
}

type cost map[day9.Direction]map[day9.Direction]int

func findRecursiveCost(recursiveMap string, costsByRoom map[rune]cost) cost {
	res := cost{}
	lines := strings.Fields(recursiveMap)
	grid := [][]rune{}
	for _, line := range lines {
		grid = append(grid, []rune(line))
	}

	height := len(grid)
	width := len(grid[0])
	midRow := height / 2
	midCol := width / 2

	dirs := []day9.Direction{day9.N, day9.E, day9.W, day9.S}

	for _, dir := range dirs {
		res[dir] = map[day9.Direction]int{}
		startPos := day3.Coordinate{}
		startFrom := dir
		switch dir {
		case day9.N:
			startPos = day3.Coordinate{Row: 0, Col: midCol}
		case day9.E:
			startPos = day3.Coordinate{Row: midRow, Col: width - 1}
		case day9.W:
			startPos = day3.Coordinate{Row: midRow, Col: 0}
		case day9.S:
			startPos = day3.Coordinate{Row: height - 1, Col: midCol}
		default:
			fmt.Println("Invalid dir:", dir)
			return cost{}
		}
		currPos := []recursivePosSteps{{from: startFrom, pos: startPos, steps: 0}}
		visited := map[recursivePos]struct{}{currPos[0].recursivePos: {}}
		for len(currPos) > 0 {
			nextPos := []recursivePosSteps{}
			for _, thisPos := range currPos {
				nextSet := getNextCoordsRecursiveSteps(grid, costsByRoom, thisPos.recursivePos)
				for _, next := range nextSet {
					// Check if next is in visited
					_, ok := visited[next.recursivePos]
					if ok {
						continue
					} else {
						visited[next.recursivePos] = struct{}{}
					}

					added := false

					// Now check if next will exit
					if next.pos.Row == 0 {
						// See if there's an exit north
						for key, val := range costsByRoom[grid[next.pos.Row][next.pos.Col]][next.from] {
							if key == day9.N {
								res[dir][key] = thisPos.steps + next.steps + val
								added = true
							}
						}
					} else if next.pos.Col == 0 {
						// See if there's an exit west
						for key, val := range costsByRoom[grid[next.pos.Row][next.pos.Col]][next.from] {
							if key == day9.W {
								res[dir][key] = thisPos.steps + next.steps + val
								added = true
							}
						}
					} else if next.pos.Row == height-1 {
						// See if there's an exit south
						for key, val := range costsByRoom[grid[next.pos.Row][next.pos.Col]][next.from] {
							if key == day9.S {
								res[dir][key] = thisPos.steps + next.steps + val
								added = true
							}
						}
					} else if next.pos.Col == width-1 {
						// See if there's an exit east
						for key, val := range costsByRoom[grid[next.pos.Row][next.pos.Col]][next.from] {
							if key == day9.E {
								res[dir][key] = thisPos.steps + next.steps + val
								added = true
							}
						}
					}

					if !added {
						// No exits... add to the next
						nextPos = append(nextPos, recursivePosSteps{
							recursivePos: next.recursivePos,
							steps:        thisPos.steps + next.steps,
						})
					}

				}
			}
			currPos = nextPos
		}
	}

	return res
}

type recursivePosSteps struct {
	recursivePos
	steps int
}

// This cost calculation includes the starting point. The problem doesn't do this, but
// if the starting point cost is not included, the connection between each mundane map
// will not be calculated correctly.
// We'll just need to subtract 1 from the total number of steps at the end of this problem.
func findMundaneCost(mundaneMap string) cost {
	res := cost{}
	grid := [][]rune{}
	// turn the map into a grid of runes
	lines := strings.Fields(mundaneMap)
	for _, line := range lines {
		grid = append(grid, []rune(line))
	}

	// Now we BFS from each "middle"
	height := len(grid)
	width := len(grid[0])

	midRow := height / 2
	midCol := width / 2

	// Start with north
	dirs := []day9.Direction{day9.N, day9.S, day9.E, day9.W}

	for _, dir := range dirs {

		currDir := dir
		res[currDir] = map[day9.Direction]int{}
		start := day3.Coordinate{}

		switch dir {
		case day9.N:
			start = day3.Coordinate{Row: 0, Col: midCol}
		case day9.S:
			start = day3.Coordinate{Row: height - 1, Col: midCol}
		case day9.E:
			start = day3.Coordinate{Row: midRow, Col: width - 1}
		case day9.W:
			start = day3.Coordinate{Row: midRow, Col: 0}
		}

		nextPos := []day3.Coordinate{start}
		steps := 1
		visited := map[day3.Coordinate]struct{}{nextPos[0]: {}}

		for len(nextPos) > 0 {
			nextNext := []day3.Coordinate{}
			for _, curr := range nextPos {
				nextSteps := getNextCoordsMundane(grid, curr)
				for _, nextStep := range nextSteps {
					// Check if we've already visited
					_, ok := visited[nextStep]
					if ok {
						continue
					} else {
						visited[nextStep] = struct{}{}
					}

					// Check if the nextStep is on an edge
					// If it is, add the cost and don't add
					if nextStep.Row == 0 {
						res[currDir][day9.N] = steps + 1
					} else if nextStep.Row == height-1 {
						res[currDir][day9.S] = steps + 1
					} else if nextStep.Col == 0 {
						res[currDir][day9.W] = steps + 1
					} else if nextStep.Col == width-1 {
						res[currDir][day9.E] = steps + 1
					} else {
						// Add this coordinate to the next BFS
						nextNext = append(nextNext, nextStep)
					}
				}
			}
			nextPos = nextNext
			steps++
		}
	}
	return res
}

// Returns the next possible coordinates in mundane grid
func getNextCoordsMundane(grid [][]rune, pos day3.Coordinate) []day3.Coordinate {
	res := []day3.Coordinate{}
	height := len(grid)
	width := len(grid[0])
	if pos.Row < 0 || pos.Row >= height || pos.Col < 0 || pos.Col >= width {
		fmt.Println("Invalid coordinate for the grid:", pos)
		return res
	}

	next := []day3.Coordinate{}
	// up
	next = append(next, day3.Coordinate{Row: pos.Row - 1, Col: pos.Col})
	// down
	next = append(next, day3.Coordinate{Row: pos.Row + 1, Col: pos.Col})
	// left
	next = append(next, day3.Coordinate{Row: pos.Row, Col: pos.Col - 1})
	// right
	next = append(next, day3.Coordinate{Row: pos.Row, Col: pos.Col + 1})

	for _, nextPos := range next {
		if nextPos.Row < 0 || nextPos.Row >= height || nextPos.Col < 0 || nextPos.Col >= width {
			continue
		}
		if grid[nextPos.Row][nextPos.Col] == '.' {
			res = append(res, nextPos)
		}
	}

	return res
}
