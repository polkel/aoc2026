package day3

import (
	"fmt"
	"strings"
)

const (
	marked rune = '#'
	empty  rune = '.'
)

type forestMap struct {
	matrix [][]rune
}

type coordinate struct {
	row int
	col int
}

type squarePair struct {
	nw coordinate
	se coordinate
}

func solvePart1(input string) string {
	// We are going to just brute force this
	// Two for loops and we loop through the matrix
	// i := 0; i < len(row) - 1; i++ // same thing for j
	// We should break in any dimension once you're beyond the max length in any dimension
	m := getMatrix(input)
	sq := getSquares(m)
	return fmt.Sprintf("There are %d possible squares in this map.", len(sq))
}

func getMatrix(input string) forestMap {
	rows := strings.Fields(input)
	matrix := [][]rune{}
	for _, row := range rows {
		matrix = append(matrix, []rune(row))
	}
	return forestMap{matrix: matrix}
}

// Returns the top left coordinates of each marked square
// as a slice
func getSquares(m forestMap) []squarePair {
	squares := []squarePair{}
	maxCol := len(m.matrix[0])
	maxRow := len(m.matrix)
	for row := 0; row < maxRow-1; row++ {
		for col := 0; col < maxCol-1; col++ {
			if current := m.matrix[row][col]; current != marked {
				continue
			}
			// This is the maximum amount in either dimension that we have to check
			// for marked runes
			maxTraversal := maxCol - col - 1
			if rowTraversal := maxRow - row - 1; maxTraversal > rowTraversal {
				maxTraversal = rowTraversal
			}
			for add := 1; add < maxTraversal+1; add++ {
				// Check the other corners
				ne := m.matrix[row][col+add]
				sw := m.matrix[row+add][col]
				se := m.matrix[row+add][col+add]
				if ne == marked && sw == marked && se == marked {
					squares = append(squares, squarePair{
						nw: coordinate{row: row, col: col},
						se: coordinate{row: row + add, col: col + add},
					})
				}
			}
		}
	}
	return squares
}
