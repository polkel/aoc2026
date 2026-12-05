package day1

import "fmt"

func solvePart2(input string) string {
	// We have to do the same comparison but in reverse
	// All mostly the same but the comparison is different

	inputSlice := getInputs(input)

	first := &container{id: 0, count: 99999}
	second := &container{id: 0, count: 99999}
	third := &container{id: 0, count: 99999}

	containerMap := map[int]*container{}

	for _, containerID := range inputSlice {
		val, ok := containerMap[containerID]
		if !ok {
			val = &container{id: containerID, count: 0}
			containerMap[containerID] = val
		}
		val.count++
	}

	// Now step through the map and shift first second third as needed
	for _, c := range containerMap {
		if c.count < first.count {
			third = second
			second = first
			first = c
			continue
		}
		if c.count < second.count {
			third = second
			second = c
			continue
		}
		if c.count < third.count {
			third = c
		}
	}

	solution := first.id * second.id * third.id

	return fmt.Sprintf("The solution is %d.\n", solution)
}
