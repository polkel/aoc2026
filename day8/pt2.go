package day8

import "fmt"

func solvePart2(input string) string {
	// I freaking knew it :)
	// My bet from part 1 was correct.
	// I HOPE
	// The iteration to 100 trillion shouldn't be a problem right?
	// I hope so lmao
	// We'll see

	inputs := getInputs(input)
	inputs.start += 100000000000000
	password := findPassword(inputs.seed, inputs.start, inputs.length)
	// For the test, should be edebcaac

	return fmt.Sprintf("The password is %s.\n", password)
}
