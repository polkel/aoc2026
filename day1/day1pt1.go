package day1

import (
	"fmt"
	"strconv"
	"strings"
)

func solvePart1(input string) string {
	// We need to count the occurrences of each item in the input
	// Probably using a map
	// No need to sort either
	// We will keep the top 3 occurrences in vars first, second, and third
	// Whenever we find one that is greater than any of the three, we place and shift the rest over

	inputs := getInputs(input)

	first := &container{id: 0, count: 0}
	second := &container{id: 0, count: 0}
	third := &container{id: 0, count: 0}

	containerMap := map[int]*container{}

	for _, containerID := range inputs {
		val, ok := containerMap[containerID]
		if !ok {
			val = &container{id: containerID, count: 0}
			containerMap[containerID] = val
		}
		val.count++
	}

	// Now step through the map and shift first second third as needed
	for _, c := range containerMap {
		if c.count > first.count {
			third = second
			second = first
			first = c
			continue
		}
		if c.count > second.count {
			third = second
			second = c
			continue
		}
		if c.count > third.count {
			third = c
		}
	}

	solution := first.id * second.id * third.id

	return fmt.Sprintf("The solution is %d.\n", solution)
}

func getInputs(s string) []int {
	res := []int{}
	numStrings := strings.Fields(s)
	for _, numStr := range numStrings {
		num, err := strconv.Atoi(numStr)
		if err == nil {
			res = append(res, num)
		} else {
			fmt.Printf("Error parsing input %v", numStr)
		}
	}
	return res
}

type container struct {
	id    int
	count int
}
