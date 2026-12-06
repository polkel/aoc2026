package day4

import (
	"fmt"
	"strings"
)

func solvePart1(input string) string {
	// I think we are going to lose our minds with this one
	// I'm thinking of brute forcing this problem
	// since I am not good at math, I don't have any tricks up my sleeve
	// SO HERE WE GO
	// There are multiple components that I need to make

	// The first, I need a "counter" for the roygbv letters
	// Something I can increment
	// For example, the first value is "r" next is "o" then "y"
	// To increment "v" it then becomes "rr" then "ro"
	// ro -> ry -> rg -> rb -> rv -> or -> etc.
	// This will help us find all combinations of unique instructions
	// I realize there are repeats like with "rr" or if you get to "roro"
	// We will be iterating from the smaller values and if I program correctly,
	// We should never get to a repeating value that matches

	// Next, I need a function that compares if an instruction fits an input line
	// so like finding out if ???r?yo? can be accomplished by "ryg" instruction
	// I think the two inputs it's going to take are both []rune
	// instruction and line
	// it will return a bool
	// psuedo code, iterate through each rune of the line
	// i := 0; i < len(line); i++
	// To get the correct index of the instruction its
	// instructionIndex := i % len(instruction)
	// if line[i] == '?', we just continue
	// if line[i] != instruction[instructionIndex], return false
	// otherwise return true

	// Lastly, I just have to put it together
	// for loop (that is a while loop) starting at "r" instruction
	// if the instruction is the same length as the line, you're done,
	// the minimum instructions is the length of the line
	// if the instruction satisfies the line, you're done
	// the answer is the current length of instructions
	// else, increment the instruction and continue

	// That's about it, I think this will work!

	inputs := getInputs(input)
	sum := 0

	for _, line := range inputs {
		instruction := []rune{'r'}
		for {
			if len(instruction) == len(line) || compare(instruction, line) {
				sum += len(instruction)
				break
			}
			instruction = increment(instruction)
		}
	}

	return fmt.Sprintf("The total number of required instructions is %d.", sum)
}

func getInputs(input string) [][]rune {
	res := [][]rune{}
	lines := strings.Fields(input)
	for _, line := range lines {
		res = append(res, []rune(line))
	}
	return res
}

func increment(instruction []rune) []rune {
	// if instruction is empty, we just return with the first value
	if len(instruction) == 0 {
		return []rune{'r'}
	}
	lastIndex := len(instruction) - 1
	last := instruction[lastIndex]
	switch last {
	case 'r':
		instruction[lastIndex] = 'o'
	case 'o':
		instruction[lastIndex] = 'y'
	case 'y':
		instruction[lastIndex] = 'g'
	case 'g':
		instruction[lastIndex] = 'b'
	case 'b':
		instruction[lastIndex] = 'v'
	case 'v':
		prefix := increment(instruction[:lastIndex])
		prefix = append(prefix, 'r')
		return prefix
	default:
		// There should really be an error here, but I'm lazy
		fmt.Printf("Invalid last color value: %v\n", last)
		return []rune{}
	}
	return instruction
}

func compare(instruction, line []rune) bool {
	if len(instruction) == 0 {
		return false
	}
	for i, letter := range line {
		if letter == '?' {
			continue
		}
		instructionIndex := i % len(instruction)
		if instruction[instructionIndex] != letter {
			return false
		}
	}
	return true
}
