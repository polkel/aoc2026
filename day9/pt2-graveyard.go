package day9

import (
	"fmt"

	"aoc2026/day3"
)

func solvePart2Graveyard(input string) string {
	grid := getGrid(input)
	changed := true
	for changed {
		grid, changed = simplifyGrid(grid)
	}

	origin := day3.Coordinate{
		Row: len(grid) - 1,
		Col: len(grid[0]) - 1,
	}

	// I cheated, I saw the input and this works
	// If 0,0 was #, this wouldn't work
	start := day3.Coordinate{
		Row: len(grid) - 1,
		Col: len(grid[0]) - 2,
	}

	missing := 0

	for _, row := range grid {
		for _, trace := range row {
			if trace == '.' {
				missing++
			}
		}
	}

	res := solveGrid(grid, origin, start, e, missing)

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

	for _, line := range res {
		fmt.Println(string(line))
	}

	return fmt.Sprintf("The mainboard would take %d microseconds to print.", sum)
}

// I think this is it??? sad face
// I don't know.
// I don't have a lot of hope at this point lol
// I think I'm going to hit a stack overflow

// Just tried this the first time...
// Looks like it might work?
// We can maybe trim the amount of recursion needed if we check for anything stranded in every loop?
// And skip if there is anything stranded?
// Let's do that?

// I tried a different starting point and got to 60% complete?? whaaat
// Here's something to attempt. what if after every piece placement by next,
// We deduce the grid and that's what we pass in recursively?
// Should save us some time right?

func hasLoops(grid [][]rune) (complete, loop bool) {
	if isComplete(grid) {
		return true, true
	}

	visited := map[day3.Coordinate]struct{}{}

	for row := range len(grid) {
		for col := range len(grid[0]) {
			coord := day3.Coordinate{Row: row, Col: col}
			if _, ok := visited[coord]; ok {
				continue
			}
			visited[coord] = struct{}{}
			trace := grid[row][col]
			if trace == '#' || trace == '.' {
				continue
			}

			// loop checking
			origin := coord
			conns := getConnections(grid, coord)
			dir := n
			if conns.n == connection {
				dir = n
			}
			if conns.e == connection {
				dir = e
			}
			if conns.w == connection {
				dir = w
			}
			if conns.s == connection {
				dir = s
			}
			nt := getNext(tracePointer{
				from:  dir,
				coord: coord,
				grid:  grid,
			})
			curr := origin
			localVisited := map[day3.Coordinate]struct{}{curr: {}}
			for {
				if len(nt) == 0 {
					break
				}
				next := day3.Coordinate{Row: curr.Row + nt[0].toAdd.Row, Col: curr.Col + nt[0].toAdd.Col}
				if _, inLoop := localVisited[next]; inLoop {
					return false, true
				}
				elem := grid[next.Row][next.Col]
				if _, seen := visited[next]; seen || elem == '.' || elem == '#' {
					break
				}
				visited[next] = struct{}{}
				localVisited[next] = struct{}{}
				curr = next
				nt = getNext(tracePointer{
					from:  nt[0].from,
					coord: curr,
					grid:  grid,
				})
			}
		}
	}
	return false, false
}

func isComplete(grid [][]rune) bool {
	numElem := len(grid) * len(grid[0])
	// First count the number of #
	numBlocks := 0
	for _, row := range grid {
		for _, trace := range row {
			if trace == '#' {
				numBlocks++
			}
			if trace == '.' {
				return false
			}
		}
	}

	numTraces := numElem - numBlocks

	origin := day3.Coordinate{Row: 0, Col: 0}
	visited := 1
	next := day3.Coordinate{Row: 0, Col: 1}
	currFrom := w

	for next != origin {
		visited++
		nt := getNext(tracePointer{
			from:  currFrom,
			coord: next,
			grid:  grid,
		})
		currFrom = nt[0].from
		next = day3.Coordinate{Row: next.Row + nt[0].toAdd.Row, Col: next.Col + nt[0].toAdd.Col}
	}

	return numTraces == visited
}

func deduceGrid(grid [][]rune) [][]rune {
	gridCopy := copyGrid(grid)
	changed := true
	for changed {
		gridCopy, changed = simplifyGrid(gridCopy)
	}
	return gridCopy
}

func solveGrid(grid [][]rune, origin, pointer day3.Coordinate, from direction, missing int) [][]rune {
	toPrint := ""
	for _, line := range grid {
		toPrint += string(line) + "\n"
	}

	gridCopy := [][]rune{}
	complete := true
	count := 0
	for _, row := range grid {
		rowCopy := []rune{}
		for _, trace := range row {
			rowCopy = append(rowCopy, trace)
			if trace == '.' {
				complete = false
				count++
			}
		}
		gridCopy = append(gridCopy, rowCopy)
	}

	toPrint += fmt.Sprintf("%d percent complete.\n", ((missing-count)*100)/missing)

	fmt.Println(toPrint)

	if complete && isComplete(gridCopy) {
		return gridCopy
	}
	if pointer == origin {
		return [][]rune{}
	}
	next := getNext(tracePointer{
		grid:  gridCopy,
		from:  from,
		coord: pointer,
	})

	for _, nt := range next {
		secondCopy := copyGrid(gridCopy)
		secondCopy[pointer.Row][pointer.Col] = nt.trace
		nextPointer := day3.Coordinate{
			Row: pointer.Row + nt.toAdd.Row,
			Col: pointer.Col + nt.toAdd.Col,
		}
		secondCopy = deduceGrid(secondCopy)
		if hasStranded(secondCopy) {
			continue
		}
		if complete, ok := hasLoops(secondCopy); ok && !complete {
			continue
		}
		res := solveGrid(secondCopy, origin, nextPointer, nt.from, missing)
		if len(res) != 0 {
			return res
		}
	}
	return [][]rune{}
}

// Returns a different grid reference to the original one passed in
func copyGrid(grid [][]rune) [][]rune {
	res := [][]rune{}
	for _, row := range grid {
		rowCopy := []rune{}
		rowCopy = append(rowCopy, row...)
		res = append(res, rowCopy)
	}
	return res
}

// Yikes... Okay below didn't work. It worked for the smaller one, but the actual input is too big.
// Maybe we solve this with DFS instead of BFS?

// func solvePart2(input string) string {
// 	// I think we just do a BFS style solution
// 	// We need to make a new struct...
// 	// The struct will have the grid
// 	// The direction NOT to go
// 	// and the current coordinate

// 	// There will be a []specialStruct
// 	// It will always start with
// 	/*
// 		specialStruct{
// 			grid: grid,
// 			direction: n,
// 			coordinate: 0, 0
// 		}
// 	*/
// 	// We always start at top right and that will be our place of reference
// 	// We add to the next iteration by picking a direction to go and then choosing the
// 	// Correct rune to place in place of the '.'
// 	// We make a copy and add that as the new '.'
// 	// If the current coordinate is already not '.'
// 	// Just follow it to the next one and add it
// 	// This is going to be heck

// 	// First we deduce as much as we can from the original method, then we do this method.

// 	grid := getGrid(input)
// 	changed := true
// 	for changed {
// 		grid, changed = simplifyGrid(grid)
// 	}

// 	// grid is now fully deduced
// 	origin := day3.Coordinate{Row: 0, Col: 0}
// 	next := []tracePointer{
// 		{
// 			grid:  grid,
// 			from:  n,
// 			coord: origin,
// 		},
// 	}

// Outer:
// 	for {
// 		// We are likely going to run out of memory... or worse
// 		// Just freaking cry
// 		fmt.Println(len(next))
// 		nextIteration := []tracePointer{}
// 		for _, tPtr := range next {
// 			upcoming := getNext(tPtr)
// 		Inner:
// 			for _, nt := range upcoming {
// 				gridCopy := [][]rune{}
// 				for _, gridRow := range tPtr.grid {
// 					rowCopy := []rune{}
// 					rowCopy = append(rowCopy, gridRow...)
// 					gridCopy = append(gridCopy, rowCopy)
// 				}
// 				if gridCopy[tPtr.coord.Row][tPtr.coord.Col] == '.' {
// 					gridCopy[tPtr.coord.Row][tPtr.coord.Col] = nt.trace
// 				}

// 				if hasStranded(gridCopy) {
// 					continue
// 				}

// 				nextCoord := day3.Coordinate{
// 					Row: nt.toAdd.Row + tPtr.coord.Row,
// 					Col: nt.toAdd.Col + tPtr.coord.Col,
// 				}
// 				if nextCoord == origin {
// 					// Continue if there are still '.' in gridCopy
// 					// If no '.' in gridCopy, set grid to gridCopy
// 					// and break Outer
// 					for _, row := range gridCopy {
// 						for _, letter := range row {
// 							if letter == '.' {
// 								continue Inner
// 							}
// 						}
// 					}
// 					grid = gridCopy
// 					break Outer
// 				}
// 				// Add this next trace to the nextIteration
// 				nextIteration = append(nextIteration, tracePointer{
// 					grid:  gridCopy,
// 					from:  nt.from,
// 					coord: nextCoord,
// 				})
// 			}
// 		}
// 		next = nextIteration
// 	}

// 	for _, row := range grid {
// 		fmt.Println(string(row))
// 	}

// 	return ""
// }

type tracePointer struct {
	grid  [][]rune
	from  direction
	coord day3.Coordinate
}

type nextTrace struct {
	trace rune
	toAdd day3.Coordinate
	from  direction
}

// Returns true if any of the '.' in the grid are stranded.
func hasStranded(grid [][]rune) bool {
	maxRow := len(grid)
	maxCol := len(grid[0])
	total := maxRow * maxCol
	count := 0
	for row := range maxRow {
		for col := range maxCol {
			trace := grid[row][col]

			// if trace != '.' {
			// 	count++
			// 	continue
			// }

			// UNCOMMENT THIS IF THERE ARE STILL STRANDS
			// We check everything, if anything is stranded we get out.
			// NOT SURE WHY MY ALGO STRANDS SOME PIECES
			// CHECK CONNECTIONS AND SIMPLIFY CONNECTIONS SHOULD LITERALLY NOT DO THAT??
			// I found the bug
			// Check connections needed to proactively block...
			if trace == '#' {
				continue
			}

			conns := getConnections(grid, day3.Coordinate{
				Row: row,
				Col: col,
			})
			b := 0
			if conns.n == blocked {
				b++
			}
			if conns.e == blocked {
				b++
			}
			if conns.w == blocked {
				b++
			}
			if conns.s == blocked {
				b++
			}
			if b > 2 {
				return true
			}

			// Dang okay we might have scenarios where we have a '.' with 3 or more connections somehow
			// AND THAT CANT EXIST EITHER
			c := 0
			if conns.n == connection {
				c++
			}
			if conns.e == connection {
				c++
			}
			if conns.w == connection {
				c++
			}
			if conns.s == connection {
				c++
			}
			if c > 2 {
				return true
			}

		}
	}

	completed := (count * 100) / total
	// fmt.Printf("%d percent complete.\n", completed)
	completed++

	return false
}

func getConnections(grid [][]rune, coord day3.Coordinate) connections {
	conns := connections{
		n: checkConnection(grid, n, day3.Coordinate{Row: coord.Row - 1, Col: coord.Col}),
		e: checkConnection(grid, e, day3.Coordinate{Row: coord.Row, Col: coord.Col + 1}),
		s: checkConnection(grid, s, day3.Coordinate{Row: coord.Row + 1, Col: coord.Col}),
		w: checkConnection(grid, w, day3.Coordinate{Row: coord.Row, Col: coord.Col - 1}),
	}

	conns = simplifyConns(conns)
	return conns
}

func getNext(tp tracePointer) []nextTrace {
	res := []nextTrace{}
	currElem := tp.grid[tp.coord.Row][tp.coord.Col]
	if currElem == '#' {
		return res
	}
	if currElem != '.' {
		switch currElem {
		case '|':
			switch tp.from {
			case n:
				res = append(res, nextTrace{
					trace: currElem,
					from:  n,
					toAdd: day3.Coordinate{Row: 1, Col: 0},
				})
			case s:
				res = append(res, nextTrace{
					trace: currElem,
					from:  s,
					toAdd: day3.Coordinate{Row: -1, Col: 0},
				})
			}
		case '-':
			switch tp.from {
			case e:
				res = append(res, nextTrace{
					trace: currElem,
					from:  e,
					toAdd: day3.Coordinate{Row: 0, Col: -1},
				})
			case w:
				res = append(res, nextTrace{
					trace: currElem,
					from:  w,
					toAdd: day3.Coordinate{Row: 0, Col: 1},
				})
			}
		case 'L':
			switch tp.from {
			case n:
				res = append(res, nextTrace{
					trace: currElem,
					from:  w,
					toAdd: day3.Coordinate{Row: 0, Col: 1},
				})
			case e:
				res = append(res, nextTrace{
					trace: currElem,
					from:  s,
					toAdd: day3.Coordinate{Row: -1, Col: 0},
				})
			}
		case 'J':
			switch tp.from {
			case n:
				res = append(res, nextTrace{
					trace: currElem,
					from:  e,
					toAdd: day3.Coordinate{Row: 0, Col: -1},
				})
			case w:
				res = append(res, nextTrace{
					trace: currElem,
					from:  s,
					toAdd: day3.Coordinate{Row: -1, Col: 0},
				})
			}
		case 'F':
			switch tp.from {
			case s:
				res = append(res, nextTrace{
					trace: currElem,
					from:  w,
					toAdd: day3.Coordinate{Row: 0, Col: 1},
				})
			case e:
				res = append(res, nextTrace{
					trace: currElem,
					from:  n,
					toAdd: day3.Coordinate{Row: 1, Col: 0},
				})
			}
		case '7':
			switch tp.from {
			case s:
				res = append(res, nextTrace{
					trace: currElem,
					from:  e,
					toAdd: day3.Coordinate{Row: 0, Col: -1},
				})
			case w:
				res = append(res, nextTrace{
					trace: currElem,
					from:  n,
					toAdd: day3.Coordinate{Row: 1, Col: 0},
				})
			}
		}
		return res
	}
	conns := getConnections(tp.grid, tp.coord)

	if (conns.n == free || conns.n == connection) && tp.from != n {
		res = append(res, nextTrace{
			trace: getDirectionRune(n, tp.from),
			toAdd: day3.Coordinate{Row: -1, Col: 0},
			from:  s,
		})
	}
	if (conns.e == free || conns.e == connection) && tp.from != e {
		res = append(res, nextTrace{
			trace: getDirectionRune(e, tp.from),
			toAdd: day3.Coordinate{Row: 0, Col: 1},
			from:  w,
		})
	}
	if (conns.w == free || conns.w == connection) && tp.from != w {
		res = append(res, nextTrace{
			trace: getDirectionRune(w, tp.from),
			toAdd: day3.Coordinate{Row: 0, Col: -1},
			from:  e,
		})
	}
	if (conns.s == free || conns.s == connection) && tp.from != s {
		res = append(res, nextTrace{
			trace: getDirectionRune(s, tp.from),
			toAdd: day3.Coordinate{Row: 1, Col: 0},
			from:  n,
		})
	}

	return res
}

func getDirectionRune(from, to direction) rune {
	conns := connections{
		n: blocked,
		e: blocked,
		s: blocked,
		w: blocked,
	}

	if from == n || to == n {
		conns.n = connection
	}
	if from == s || to == s {
		conns.s = connection
	}
	if from == e || to == e {
		conns.e = connection
	}
	if from == w || to == w {
		conns.w = connection
	}

	trace, ok := connectionMap[conns]
	if !ok {
		fmt.Printf("Invalid connections for a rune %v.\n", conns)
	}
	return trace
}
