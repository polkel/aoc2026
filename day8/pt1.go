package day8

import (
	"fmt"
	"strconv"
	"strings"
)

func solvePart1(input string) string {
	// So I understand this problem
	// I see a pattern in how the current algorithm works
	// From the seed, it always appends the 1st letter at the 1st spot
	// Then the next 2 letters starting from the 2nd spot
	// Then the next 3 letters starting from the 3rd spot
	// etc etc
	// The pattern then becomes
	// seed + seed[0] + rev(seed[1:3]) + rev(seed[2:5]) + rev(seed[3:7])
	// But essentially
	// it's len(seed) + 1N + 2N + 3N + 4N and so forth

	// Because the inputs give us the letter to start on and the length
	// I think we can create a recursive algorithm to tell us
	// Which letter of the seed, the [i]th character is on the password
	// The recursion would pretty much continue until the [i]th character is
	// within the length of the seed

	// This is my general idea.
	// I don't have thoughts yet on the specific algorithm
	// But I think it would go something like
	// - First find which iteration character [i] is in for the given seed
	//     - So like which xN generation it's in
	// - Once you have that, you can deduce the order of an earlier character
	//   thus a smaller number from [i], say [j]
	// - Continue doing this deduction until the index is within the length
	//   of the seed
	// Seems pretty simple!
	// And I hope this is the correct algo for part 2
	// Because Day 7 kicked my ass I need a win

	// The way that problem is posed, it's making users want to craft the string before finding the
	// [i]th character. BUT I MIGHT BE SMART lol

	// Okay enough talking here we go

	inputs := getInputs(input)
	password := findPassword(inputs.seed, inputs.start, inputs.length)

	return fmt.Sprintf("The password is %s.\n", password)
}

type inp struct {
	seed   string
	start  int // This is the non-zero based index
	length int
}

func getInputs(input string) inp {
	trimmed := strings.TrimSpace(input)
	lines := strings.Split(trimmed, "\n")
	seed := strings.Fields(lines[0])[1]
	start, err := strconv.Atoi(strings.Fields(lines[1])[2])
	length, err2 := strconv.Atoi(strings.Fields(lines[2])[2])
	if err != nil || err2 != nil {
		fmt.Printf("There was an error with input %s: %v %v.\n", input, err, err2)
		return inp{}
	}
	return inp{
		seed:   seed,
		start:  start,
		length: length,
	}
}

// Returns the nonZeroIndex of the last generation of the character in the password
// If the nonZeroIndex is within the length of the seed, it just returns itself
func findLastGeneration(seed string, nonZeroIndex int) int {
	if nonZeroIndex < 1 {
		fmt.Println("Non-zero index cannot be less than 1.")
		return 0
	}
	if nonZeroIndex <= len(seed) {
		return nonZeroIndex
	}

	// Now we do the fun part
	// from the nonZeroIndex, subtract the length of the seed
	// then iterate subtracting higher and higher generations until we get a negative
	remaining := nonZeroIndex - len(seed)
	currGeneration := 1

	for remaining > currGeneration {
		remaining -= currGeneration
		currGeneration++
	}

	// After the loop above, we have the correct generation
	// And which non-zero indexed letter in that specific generation our char is

	// We have to create a reversed array of this generation of non-zero indices
	generationArr := []int{}

	for i := currGeneration + currGeneration - 1; i >= currGeneration; i-- {
		generationArr = append(generationArr, i)
	}

	// Now generationArr is in the correct order that it would be presented
	// in the password, we just find the nonZeroIndex of remaining and return that
	return generationArr[remaining-1]
}

// We'll just iterate
// No recursion even though I mentioned it above in my design spec :(
// start is non-zero index (per problem input)
func findPassword(seed string, start int, length int) string {
	password := ""

	if start < 1 || length < 1 {
		fmt.Printf("Invalid start or length: %d, %d.\n", start, length)
		return ""
	}

	for range length {
		current := start
		lastIndex := -1
		for lastIndex != current {
			lastIndex = current
			// current doesn't change if we're at the seed indices
			current = findLastGeneration(seed, current)
		}
		password += strings.Split(seed, "")[current-1]
		start++
	}
	return password
}
