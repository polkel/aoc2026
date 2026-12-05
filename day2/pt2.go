package day2

import "fmt"

func solvePart2(input string) string {
	// Okay so now this is purely a logical problem.
	// We need to get the set of colors that our input has
	// Then once we have that set, we need to find the optimal organization
	// of that set that would take us the furthest assuming only once copy of each existed
	// Unfortunately I think the first bit of this will have to be somewhat brute force?
	// We need to return the order of letter we have to traverse
	// Then process our histogram of letters that way!

	// Pseudo code
	// - Get a count of each color's occurrence
	// - From the unique set of colors available, determine maximum traversal order
	// - In that traversal order, find that distance and keep it in the total
	// - Loop through every color's occurrence and add to the total (occurrence - 1) * 6 (maxLength)
	// - That's the answer

	// First, lets count occurrences
	colorCount := map[rune]int{}
	for _, s := range input {
		_, ok := colorCount[s]
		if !ok {
			colorCount[s] = 0
		}
		colorCount[s]++
	}

	// Get all permutations of unique colors
	colors := []rune{}

	for k := range colorCount {
		colors = append(colors, k)
	}

	perms := permutations(string(colors))

	maxDistance := getPathDistance(perms[0])

	for _, path := range perms {
		distance := getPathDistance(path)
		if distance > maxDistance {
			maxDistance = distance
		}
	}

	total := 0

	for _, count := range colorCount {
		total += (count - 1) * maxLength
	}

	total += maxDistance

	return fmt.Sprintf("The solution is %d.\n", total)
}

// Will return all possible permutations of the string passed in
// Lets see if I can do this recursively?
func permutations(s string) []string {
	res := []string{}

	// base case
	if s == "" {
		return res
	}

	runes := []rune(s)

	for i, letter := range s {
		leftover := []rune{}
		leftover = append(leftover, runes[0:i]...)
		leftover = append(leftover, runes[i+1:]...)
		perms := permutations(string(leftover))
		if len(perms) == 0 {
			res = append(res, string(letter))
		} else {
			for _, perm := range perms {
				newRunes := []rune{letter}
				newRunes = append(newRunes, []rune(perm)...)
				res = append(res, string(newRunes))
			}
		}
	}

	return res
}
