package day4

import (
	"fmt"
	"strings"
)

func solvePart2(input string) string {
	// New algo
	// Take larger and larger slices of the original line
	// Until one matches the recursion
	longInput := getLongInput(input)
	min := len(longInput)
	for i := range len(longInput) {
		sliceToCompare := longInput[:i]
		if compareLaxed(sliceToCompare, longInput) {
			min = len(sliceToCompare)
			break
		}
	}

	return fmt.Sprintf("The minimum number of instructions required is %d.\n", min)
}

func failedSolvePart2(input string) string {
	// I thought I could brute force it, but I can't :(
	// Below is just trying the same algorithm from part 1 on part 2
	// But it takes too long!
	longInput := getLongInput(input)
	instruction := []rune{'r'}
	for {
		fmt.Println(string(instruction))
		if len(instruction) == len(longInput) || compare(instruction, longInput) {
			break
		}
		instruction = increment(instruction)
	}
	sum := len(instruction)
	return fmt.Sprintf("The minimum number of instructions required is %d.\n", sum)
}

func getLongInput(input string) []rune {
	return []rune(strings.ReplaceAll(strings.TrimSpace(input), "\n", ""))
}

func compareLaxed(instruction, line []rune) bool {
	if len(instruction) == 0 {
		return false
	}
	// We need a copy of instruction because we don't want to
	// modify the same slice
	instruction2 := []rune{}
	instruction2 = append(instruction2, instruction...)

	for i, letter := range line {
		instructionIndex := i % len(instruction2)
		compLetter := instruction2[instructionIndex]
		if letter == '?' {
			continue
		}
		if compLetter == '?' {
			// This means that letter was not a question mark
			// We need to replace the instruction with that letter
			instruction2[instructionIndex] = letter
			continue
		}
		if letter != compLetter {
			return false
		}
	}
	return true
}
