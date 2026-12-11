package day10

import (
	"fmt"
	"strings"
	"time"

	"aoc2026/day3"
	"aoc2026/day9"
)

func solvePart1(input string) string {
	// After day 9 I'm pretty demoralized lol
	// This first part seems like a really easy BFS or DFS algo
	// Given the size of the input mazes on inspection
	// I think I'm going to do BFS.

	// I saw that each section, all the robot's mazes are
	// separated by a whole column of "#"
	// I think I'm going to split each section into individual mazes
	// To make the BFS smaller
	// Rather then solving multiple at once
	// A little divide and conquer

	// I'm not the strongest on path algorithms, but I will just wing it

	// Some assumptions to make things easier, because I am not above all the help I can get
	// - Subsection of mazes are always full height of that section
	// - Inside each subsection, robot always starts on top left and safety is on bottom right

	sections := getSections(input)
	sectionMins := []int{}

	for _, section := range sections {
		sum := 0
		for _, subSect := range getSubsections(section) {
			solved, moves := solveMaze(subsectionToMaze(subSect))
			if !solved {
				fmt.Println("Could not solve this maze!")
				fmt.Println(subSect)
				time.Sleep(5 * time.Second)
				return ""
			}
			sum += moves
		}
		sectionMins = append(sectionMins, sum)
	}

	product := 1

	for _, secMin := range sectionMins {
		product *= secMin
	}

	return fmt.Sprintf("The product of the minimum moves per section is %d.\n", product)
}

func (m maze) showMaze() {
	toPrint := ""
	gridCopy := day9.CopyGrid(m.grid)
	gridCopy[m.end.Row][m.end.Col] = 'S'
	gridCopy[m.position.Row][m.position.Col] = '@'
	toPrint += "\nCurrent Maze\n"
	for _, line := range gridCopy {
		toPrint += string(line) + "\n"
	}
	fmt.Println(toPrint)
}

func solveMaze(input maze) (solved bool, moves int) {
	mazes := []maze{input}
	// Add visited when we generate it
	visited := map[day3.Coordinate]struct{}{input.position: {}}
	moves = 0
	for len(mazes) != 0 {
		next := []maze{}
		for _, current := range mazes {
			// current.showMaze()
			if current.position == current.end {
				return true, moves
			}
			nextMoves := current.getNextMoves()
			for _, nextMove := range nextMoves {
				if _, ok := visited[nextMove]; ok {
					continue
				}
				visited[nextMove] = struct{}{}
				next = append(next, maze{
					grid:     current.grid,
					start:    current.start,
					end:      current.end,
					position: nextMove,
				})
			}
		}
		moves++
		mazes = next
	}

	return false, 0
}

func (m maze) getNextMoves() []day3.Coordinate {
	res := []day3.Coordinate{}
	if m.grid[m.position.Row][m.position.Col] != '.' {
		return res
	}
	allNext := []day3.Coordinate{}
	allNext = append(allNext, day9.AddCoordinates(m.position, day9.Movement[day9.N]))
	allNext = append(allNext, day9.AddCoordinates(m.position, day9.Movement[day9.E]))
	allNext = append(allNext, day9.AddCoordinates(m.position, day9.Movement[day9.W]))
	allNext = append(allNext, day9.AddCoordinates(m.position, day9.Movement[day9.S]))

	for _, next := range allNext {
		if next.Row < 0 || next.Col < 0 || next.Row >= len(m.grid) || next.Col >= len(m.grid[0]) {
			continue
		}
		if m.grid[next.Row][next.Col] == '.' {
			res = append(res, next)
		}
	}

	return res
}

type maze struct {
	grid     [][]rune
	start    day3.Coordinate
	end      day3.Coordinate
	position day3.Coordinate
}

// Assuming the borders have been stripped and the start points are in the corners
func subsectionToMaze(input string) maze {
	res := strings.ReplaceAll(input, "@", ".")
	res = strings.ReplaceAll(res, "S", ".")

	grid := [][]rune{}

	for _, line := range strings.Fields(res) {
		grid = append(grid, []rune(line))
	}

	return maze{
		grid:     grid,
		start:    MakeCoord(0, 0),
		end:      MakeCoord(len(grid)-1, len(grid[0])-1),
		position: MakeCoord(0, 0),
	}
}

// Takes main input and splits each rectangular section
// into separate elements.
func getSections(input string) []string {
	trimmed := strings.TrimSpace(input)
	return strings.Split(trimmed, "\n\n")
}

// Takes a section string and returns only
// each subsection within that section.
// The requirements for each subsection is that the border
// is all "#" and there is only one "S" and "@" in it.
// We'll do a sliding window
func getSubsections(input string) []string {
	res := []string{}
	matrix := [][]rune{}
	lines := strings.Fields(input)
	for _, line := range lines {
		matrix = append(matrix, []rune(line))
	}
	maxHeight := len(matrix)
	maxWidth := len(matrix[0])

	// We know that all of the subsections are always the same height
	// So we will just make that assumption here to speed up the process
	// Iterate through all points
	row := 0
	height := maxHeight
	for col := range maxWidth {
		// Iterate through all subwindows from each point
		for width := 1; width < maxWidth-col+1; width++ {
			subWindow := GetWindow(matrix, MakeCoord(row, col), width, height)
			if ok, maze := isMaze(subWindow); ok {
				res = append(res, runeToString(maze))
			}
		}
	}

	return res
}

// Returns a window of a matrix provided the starting point and width and height
func GetWindow[T any](arr [][]T, topLeft day3.Coordinate, w, h int) [][]T {
	res := [][]T{}

	height := len(arr)
	width := len(arr[0])

	if w < 1 || h < 1 {
		return res
	}

	if topLeft.Row+h > height || topLeft.Col+w > width {
		fmt.Printf("Window too large. array height and width: %d, %d. Top left: %v. Requested height and width: %d, %d.\n", height, width, topLeft, h, w)
		return res
	}

	for row := topLeft.Row; row < topLeft.Row+h; row++ {
		toAdd := []T{}
		for col := topLeft.Col; col < topLeft.Col+w; col++ {
			toAdd = append(toAdd, arr[row][col])
		}
		res = append(res, toAdd)
	}

	return res
}

func MakeCoord(row, col int) day3.Coordinate {
	return day3.Coordinate{
		Row: row,
		Col: col,
	}
}

func runeToString(arr [][]rune) string {
	res := ""
	for _, line := range arr {
		res += string(line) + "\n"
	}
	return res
}

// Checks the borders for '#'
// and that the contents only contain one @ and S.
// Returns bool and the maze [][]rune
// Strips the border from it

func isMaze(arr [][]rune) (ok bool, maze [][]rune) {
	// fmt.Println("To check")
	// fmt.Println(runeToString(arr))
	res := [][]rune{}
	// Check top and bottom rows
	for col := range len(arr[0]) {
		if arr[0][col] != '#' || arr[len(arr)-1][col] != '#' {
			// fmt.Println("Top or bottom row not #")
			return false, res
		}
	}

	// Check first column and last column
	for row := range len(arr) {
		if arr[row][0] != '#' || arr[row][len(arr[0])-1] != '#' {
			// fmt.Println("Left or right column not #")
			return false, res
		}
	}

	whole := runeToString(arr)

	ats := strings.Count(whole, "@")
	ess := strings.Count(whole, "S")

	if ats != 1 || ess != 1 {
		// fmt.Println("@s or Ss not 1.")
		return false, res
	}

	// The GetWindow below should get the inner box
	return true, GetWindow(arr, MakeCoord(1, 1), len(arr[0])-2, len(arr)-2)
}
