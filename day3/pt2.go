package day3

import "fmt"

type squarePoints struct {
	corners [4]Coordinate
}

func solvePart2(input string) string {
	// We can do something very similar to part 1
	// However now, instead of just checking the four corners per point
	// We have to check a smaller rectangular grid to the right and below
	// of the current point
	// Say we have a 6 x 6 matrix we are investigating
	// If the point we are investigating is on row 2 column 3
	// The rectangle we have to investigate is from columns 4 through 6
	// and rows 2 through 6
	// This should cover all possible squares
	// For each point compared to 2, 3, we just have to calculate the
	// other corners
	// So say we are 2,3 and we are checking 3, 5
	// we went right by two and down by 1
	// The next corner from 3,5 goes down by 2 and left by 1 (row + 2 and column -1)
	// so that corner is 5, 4
	// Last corner is left by 2, and up by 1 (col - 2 and row - 1)
	// so 4,2
	// The square is 2,3, 3,5, 5,4, and 4,2

	// ......
	// ..#...
	// ....#.
	// .#....
	// ...#..
	// ......

	// Great

	m := getMatrix(input)
	sq := getSquares2(m)

	return fmt.Sprintf("There are %d possible squares in this map.", len(sq))
}

func getSquares2(m forestMap) []squarePoints {
	squares := []squarePoints{}

	maxRow := len(m.matrix)
	maxCol := len(m.matrix[0])

	// Iterate through all the points except for the very edges
	for row := 0; row < maxRow-1; row++ {
		for col := 0; col < maxCol-1; col++ {
			if current := m.matrix[row][col]; current != marked {
				continue
			}

			// iterate through the subrectangle to the right of this current point
			for i := row; i < maxRow; i++ {
				for j := col + 1; j < maxCol; j++ {
					if current := m.matrix[i][j]; current != marked {
						continue
					}
					from := Coordinate{Row: row, Col: col}
					to := Coordinate{Row: i, Col: j}
					sq := getSquarePoints(from, to)

					// Check if the last two corners are in bounds
					third := sq.corners[2]
					fourth := sq.corners[3]
					if !isWithinBounds(m.matrix, third) || !isWithinBounds(m.matrix, fourth) {
						continue
					}

					// Now check the last elements
					thirdE := m.matrix[third.Row][third.Col]
					fourthE := m.matrix[fourth.Row][fourth.Col]

					if thirdE != marked || fourthE != marked {
						continue
					}

					squares = append(squares, sq)
				}
			}

		}
	}

	return squares
}

func isWithinBounds[T any](m [][]T, pt Coordinate) bool {
	maxRowIndex := len(m) - 1
	maxColIndex := len(m[0]) - 1
	if pt.Row < 0 || pt.Col < 0 || pt.Row > maxRowIndex || pt.Col > maxColIndex {
		return false
	}
	return true
}

func getSquarePoints(from, to Coordinate) squarePoints {
	corners := [4]Coordinate{}
	corners[0] = from
	corners[1] = to
	first := to.Col - from.Col
	second := to.Row - from.Row
	corners[2] = Coordinate{
		Row: to.Row + first,
		Col: to.Col - second,
	}
	corners[3] = Coordinate{
		Row: corners[2].Row - second,
		Col: corners[2].Col - first,
	}

	return squarePoints{
		corners: corners,
	}
}
