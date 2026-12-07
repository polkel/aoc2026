package day6

import (
	"fmt"

	"aoc2026/day3"
)

// I got super lazy for this part.
// I mapped the grid by just mapping out the shortest paths along the two
// opposite sides
// Then got my own coordinates for each index we know
// Then shifted it according to our inputs.

// Got super lazy though. I can simplify these, but I'm so tired I've done 6 days
// in 3 days...

func solvePart2(input string, target int, oneI, twoI, threeI day3.Coordinate) string {
	instructions := getInstructions(input)
	lightMap := getLightMap(instructions)
	corners := findCorners(lightMap)

	first := corners[0]
	second := corners[1]
	third := corners[2]
	fourth := corners[3]

	firstPath := findShortestPath(lightMap, first, second)
	secondPath := findShortestPath(lightMap, first, third)

	var farCorner *light
	shortCorners := []*light{}

	if len(firstPath) == len(secondPath) {
		farCorner = fourth
		shortCorners = []*light{second, third}
	} else if len(firstPath) > len(secondPath) {
		farCorner = second
		shortCorners = []*light{third, fourth}
	} else {
		farCorner = third
		shortCorners = []*light{second, fourth}
	}

	// These are the edges in opposite paths
	path1 := findShortestPath(lightMap, first, shortCorners[0])
	path2 := findShortestPath(lightMap, shortCorners[1], farCorner)

	grid := [][]int{}

	for i, elem1 := range path1 {
		elem2 := path2[i]
		light1 := lightMap[elem1]
		light2 := lightMap[elem2]
		path := findShortestPath(lightMap, light1, light2)
		grid = append(grid, path)
	}

	oneIndex := day3.Coordinate{}
	twoIndex := day3.Coordinate{}
	threeIndex := day3.Coordinate{}
	targetIndex := day3.Coordinate{}

	for row, rowElems := range grid {
		for col, item := range rowElems {
			currentCoord := day3.Coordinate{Row: row, Col: col}
			switch item {
			case 1:
				oneIndex = currentCoord
			case 2:
				twoIndex = currentCoord
			case 3:
				threeIndex = currentCoord
			case target:
				targetIndex = currentCoord
			}
		}
	}

	foundRowCol := false

	rowFactor := 1
	colFactor := 1

	rowDiff := oneI.Row - twoI.Row
	colDiff := oneI.Col - twoI.Col

	if abs(rowDiff) != abs(colDiff) {
		myRowDiff := oneIndex.Row - twoIndex.Row
		myColDiff := oneIndex.Col - twoIndex.Col
		if abs(myRowDiff) != abs(rowDiff) {
			// Flip row and col for all indices
			oneIndex = day3.Coordinate{Row: oneIndex.Col, Col: oneIndex.Row}
			twoIndex = day3.Coordinate{Row: twoIndex.Col, Col: twoIndex.Row}
			threeIndex = day3.Coordinate{Row: threeIndex.Col, Col: threeIndex.Row}
			targetIndex = day3.Coordinate{Row: targetIndex.Col, Col: targetIndex.Row}
		}
		myRowDiff = oneIndex.Row - twoIndex.Row
		myColDiff = oneIndex.Col - twoIndex.Col
		if myRowDiff != rowDiff {
			rowFactor = -1
		}
		if myColDiff != colDiff {
			colFactor = -1
		}
		foundRowCol = true
	}

	rowDiff = twoI.Row - threeI.Row
	colDiff = twoI.Col - threeI.Col

	if !foundRowCol && abs(rowDiff) != abs(colDiff) {
		myRowDiff := twoIndex.Row - threeIndex.Row
		myColDiff := twoIndex.Col - threeIndex.Col
		if abs(myRowDiff) != abs(rowDiff) {
			// Flip row and col for all indices
			oneIndex = day3.Coordinate{Row: oneIndex.Col, Col: oneIndex.Row}
			twoIndex = day3.Coordinate{Row: twoIndex.Col, Col: twoIndex.Row}
			threeIndex = day3.Coordinate{Row: threeIndex.Col, Col: threeIndex.Row}
			targetIndex = day3.Coordinate{Row: targetIndex.Col, Col: targetIndex.Row}
		}
		myRowDiff = twoIndex.Row - threeIndex.Row
		myColDiff = twoIndex.Col - threeIndex.Col
		if myRowDiff != rowDiff {
			rowFactor = -1
		}
		if myColDiff != colDiff {
			colFactor = -1
		}
		foundRowCol = true
	}

	rowDiff = oneI.Row - threeI.Row
	colDiff = oneI.Col - threeI.Col

	if !foundRowCol && abs(rowDiff) != abs(colDiff) {
		myRowDiff := oneIndex.Row - threeIndex.Row
		myColDiff := oneIndex.Col - threeIndex.Col
		if abs(myRowDiff) != abs(rowDiff) {
			// Flip row and col for all indices
			oneIndex = day3.Coordinate{Row: oneIndex.Col, Col: oneIndex.Row}
			twoIndex = day3.Coordinate{Row: twoIndex.Col, Col: twoIndex.Row}
			threeIndex = day3.Coordinate{Row: threeIndex.Col, Col: threeIndex.Row}
			targetIndex = day3.Coordinate{Row: targetIndex.Col, Col: targetIndex.Row}
		}
		myRowDiff = oneIndex.Row - threeIndex.Row
		myColDiff = oneIndex.Col - threeIndex.Col
		if myRowDiff != rowDiff {
			rowFactor = -1
		}
		if myColDiff != colDiff {
			colFactor = -1
		}
		foundRowCol = true
	}

	if !foundRowCol {
		return "Unable to find the correct orientation of our grid."
	}

	oneIndex = day3.Coordinate{Row: oneIndex.Row * rowFactor, Col: oneIndex.Col * colFactor}
	twoIndex = day3.Coordinate{Row: twoIndex.Row * rowFactor, Col: twoIndex.Col * colFactor}
	threeIndex = day3.Coordinate{Row: threeIndex.Row * rowFactor, Col: threeIndex.Col * colFactor}
	targetIndex = day3.Coordinate{Row: targetIndex.Row * rowFactor, Col: targetIndex.Col * colFactor}

	// NOW
	// our coordinates are the same dimensionality
	// rows and columns match the inputs
	// it's also in the same direction
	// We just need to shift the row and column by the differences

	shiftRow := oneI.Row - oneIndex.Row
	shiftCol := oneI.Col - oneIndex.Col

	return fmt.Sprintf("The coordinates of the light with ID %d is %d,%d.\n",
		target,
		targetIndex.Row+shiftRow,
		targetIndex.Col+shiftCol,
	)
}

func abs(num int) int {
	if num < 0 {
		return -1 * num
	}
	return num
}
