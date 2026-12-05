package day2

import "fmt"

const (
	r int = iota
	o
	y
	g
	b
	v
)

const maxLength = 6

var runeMap = map[rune]int{
	'r': r,
	'o': o,
	'y': y,
	'g': g,
	'b': b,
	'v': v,
}

func solvePart1(input string) string {
	// I think we make enums of each color to a number
	// do a to - from subtraction
	// if negative or 0 add the full length of the path
	// keep track of a sum
	return fmt.Sprintf("The solution is %d.\n", getPathDistance(input))
}

func getDistance(from int, to int) int {
	res := to - from
	if res <= 0 {
		res += maxLength
	}
	return res
}

func getPathDistance(input string) int {
	position := r

	traveled := 0

	for _, s := range input {
		destination, ok := runeMap[s]

		if !ok {
			fmt.Printf("SOMETHING HAS GONE HORRIBLY WRONG. WE DON'T HAVE THIS COLOR: %v.\n", s)
			break
		}

		traveled += getDistance(position, destination)
		position = destination
	}

	return traveled
}
