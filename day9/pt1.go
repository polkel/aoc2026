package day9

import (
	"fmt"
	"strings"

	"aoc2026/day3"
)

func solvePart1(input string) string {
	// Here's my instinct.
	// I think that the overall algorithm is asking us to continue iterating
	// on the grid until there are no possible deduced changes

	// So what makes sense to me is to create an enum that will represent if a grid direction
	// is free (as in free to be anything) is a connection or is definitely not a connection

	// Then, we can make an identifier struct that has n, e, s, w as fields as indicator types
	// Then make a map of that struct, mapped to the rune of each identifiable type

	// The last bits seem trivial where it's just a single pass through the remaining grid
	// and summing up with rules

	grid := getGrid(input)

	changed := true
	for changed {
		grid, changed = simplifyGrid(grid)
	}

	sum := 0

	for row := range len(grid) {
		for col := range len(grid[0]) {
			elem := grid[row][col]
			if elem == '.' || elem == '#' {
				continue
			}

			sum += microMap[elem] * (1 + row + (col * 1000))
		}
	}

	for _, line := range grid {
		fmt.Println(string(line))
	}

	return fmt.Sprintf("The mainboard would take %d microseconds to print.", sum)
}

var microMap = map[rune]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func getGrid(input string) [][]rune {
	res := [][]rune{}

	lines := strings.Fields(input)

	for _, line := range lines {
		res = append(res, []rune(line))
	}

	return res
}

type indicator int

const (
	free indicator = iota
	connection
	blocked
)

type connections struct {
	n, e, s, w indicator
}

// Need to map out |, -, F, 7, J, L, and #
// jk this doesn't work
var connectionMap = map[connections]rune{
	{
		n: connection,
		s: connection,
		e: blocked,
		w: blocked,
	}: '|',
	{
		n: blocked,
		s: blocked,
		e: connection,
		w: connection,
	}: '-',
	{
		s: connection,
		e: connection,
		n: blocked,
		w: blocked,
	}: 'F',
	{
		w: connection,
		s: connection,
		e: blocked,
		n: blocked,
	}: '7',
	{
		n: connection,
		w: connection,
		e: blocked,
		s: blocked,
	}: 'J',
	{
		n: connection,
		e: connection,
		s: blocked,
		w: blocked,
	}: 'L',
	{
		n: blocked,
		s: blocked,
		e: blocked,
		w: blocked,
	}: '#',
}

// Returns the next deduced grid and changed is true if anything was
func simplifyGrid(grid [][]rune) (res [][]rune, changed bool) {
	changed = false
	maxRow := len(grid)
	maxCol := len(grid[0])
	for row := range maxRow {
		for col := range maxCol {
			if grid[row][col] != '.' {
				continue
			}
			conns := connections{
				n: checkConnection(grid, n, day3.Coordinate{Row: row - 1, Col: col}),
				e: checkConnection(grid, e, day3.Coordinate{Row: row, Col: col + 1}),
				s: checkConnection(grid, s, day3.Coordinate{Row: row + 1, Col: col}),
				w: checkConnection(grid, w, day3.Coordinate{Row: row, Col: col - 1}),
			}

			conns = simplifyConns(conns)
			trace := findElem(conns)

			if trace != '.' {
				changed = true
				grid[row][col] = trace
			}
		}
	}
	return grid, changed
}

type direction int

const (
	n direction = iota
	e
	s
	w
)

// Pass in whole grid, the direction from where we are checking, and the coordinate of what we are checking to
// find if it's a connection or blocked or free
func checkConnection(grid [][]rune, d direction, coord day3.Coordinate) indicator {
	maxRow := len(grid)
	maxCol := len(grid[0])

	// Out of bounds
	if coord.Row < 0 || coord.Row >= maxRow || coord.Col < 0 || coord.Col >= maxCol {
		return blocked
	}

	elem := grid[coord.Row][coord.Col]

	if elem == '.' {
		return free
	}
	switch d {
	case n:
		if elem == '|' || elem == 'F' || elem == '7' {
			return connection
		}
	case e:
		if elem == '-' || elem == 'J' || elem == '7' {
			return connection
		}
	case s:
		if elem == '|' || elem == 'J' || elem == 'L' {
			return connection
		}
	case w:
		if elem == '-' || elem == 'F' || elem == 'L' {
			return connection
		}
	default:
		fmt.Printf("Invalid direction %v.\n", d)
	}

	return blocked
}

// Simplifies the connection if there are two total "blocked"
// This means the other two must be connections
func simplifyConns(conn connections) connections {
	b := 0
	c := 0
	if conn.n == blocked {
		b++
	} else if conn.n == connection {
		c++
	}
	if conn.e == blocked {
		b++
	} else if conn.e == connection {
		c++
	}
	if conn.s == blocked {
		b++
	} else if conn.s == connection {
		c++
	}
	if conn.w == blocked {
		b++
	} else if conn.w == connection {
		c++
	}

	if b == 2 && c != 2 {
		if conn.n == free {
			conn.n = connection
		}
		if conn.e == free {
			conn.e = connection
		}
		if conn.w == free {
			conn.w = connection
		}
		if conn.s == free {
			conn.s = connection
		}
	} else if c == 2 && b != 2 {
		if conn.n == free {
			conn.n = blocked
		}
		if conn.e == free {
			conn.e = blocked
		}
		if conn.w == free {
			conn.w = blocked
		}
		if conn.s == free {
			conn.s = blocked
		}
	}

	// Need to also check if there are already two connections... we need to block everything else

	return conn
}

// Determines which rune this element is based on its connections
func findElem(conn connections) rune {
	if conn.n == connection && conn.s == connection {
		return '|'
	}
	if conn.e == connection && conn.w == connection {
		return '-'
	}
	if conn.s == connection && conn.e == connection {
		return 'F'
	}
	if conn.w == connection && conn.s == connection {
		return '7'
	}
	if conn.n == connection && conn.w == connection {
		return 'J'
	}
	if conn.n == connection && conn.e == connection {
		return 'L'
	}
	return '.'
}
