package day11

import (
	"fmt"
	"strconv"
	"strings"
)

// I'm going to do something else.
// Still not solved so instead of keeping every possible number.
// I will track ranges.
// For every "range" starting from [2026, 2026]
// I will calculate the reverse of the solution and see what inputs apply
// If there is a conditional, I will calculate both and see which inputs in the range still apply.
// cut it off at the point where it doesn't apply
// If not conditional, then we just apply the range and move on

// I will need to create some helpers.
// I need one helper that sorts a slice of ranges or [2]int in place
// Then another helper that merges a slice of ranges, this one not in place.

func solvePart2(input string) string {
	trimmed := strings.TrimSpace(input)
	lines := strings.Split(trimmed, "\n")

	inputSet := [][2]int{{2026, 2026}}

	for i := len(lines) - 1; i >= 0; i-- {
		fmt.Println("Current command:", i, "Input set length:", len(inputSet))
		newInputSet := [][2]int{}
		currentLine := lines[i]
		lineArgs := strings.Fields(currentLine)
		for _, inp := range inputSet {
			if len(lineArgs) == 5 {
				newArr := [2]int{}
				newArr[0] = getInput2(currentLine, inp[0])
				newArr[1] = getInput2(currentLine, inp[1])
				// Before appending, we need to make sure that newArr is in the correct order
				if newArr[0] > newArr[1] {
					newArr[0], newArr[1] = newArr[1], newArr[0]
				}
				newInputSet = append(newInputSet, newArr)
				continue
			}

			// Everything below this point has a condition
			// We need to assume two scenarios
			// One set of inputs that went through the command
			// And another that didn't
			// Then cross-reference the comparator if those inputs should have made it through
			// or not

			arrNoCommand := [2]int{inp[0], inp[1]}
			arrCommand := [2]int{}
			arrCommand[0] = getInput2(currentLine, inp[0])
			arrCommand[1] = getInput2(currentLine, inp[1])

			// Reorder the arrays
			if arrNoCommand[0] > arrNoCommand[1] {
				arrNoCommand[0], arrNoCommand[1] = arrNoCommand[1], arrNoCommand[0]
			}

			if arrCommand[0] > arrCommand[1] {
				arrCommand[0], arrCommand[1] = arrCommand[1], arrCommand[0]
			}

			comp, condVal, gtOLt := createComparator(currentLine)

			// Process no command first
			// For the ones that didn't go through the command
			// If both ends of the range do not pass the comparator, great
			// Keep this range
			// If both ends of the range pass the comparator, great, toss this range

			if !comp(arrNoCommand[0]) && !comp(arrNoCommand[1]) {
				newInputSet = append(newInputSet, arrNoCommand)
			} else if comp(arrNoCommand[0]) && comp(arrNoCommand[1]) {
				// Do nothing
			} else {
				// This is the part where one of them was right and the other was wrong
				// I think we can likely deduce which one it is based on the gtOLt
				// If "<", then this means the lesser value passed, and the greater did not pass
				// However, we are trying to include what DOESN'T pass
				// So we have to change arr[0] = condVal
				// If ">" The opposite is true. the greater value passed, and the lesser value didn't
				// So we have to bump arr[1] = condVal
				// Depending on the symbol and the condVal, we can deduce what that value needs to be capped at
				switch gtOLt {
				case "<":
					arrNoCommand[0] = condVal
				case ">":
					arrNoCommand[1] = condVal
				default:
					fmt.Println("Illegal comparison string:", gtOLt)
					return ""
				}
				newInputSet = append(newInputSet, arrNoCommand)
			}

			// Cool that's it for the ones that didn't go through the command
			// For the ones that DID go through the command
			// If both sides pass the comparison point, then we add it to the input set
			// If both sides do not pass the comparison point, then we don't add it to the input set
			// Else, same scenario, we can deduce which side it was based on the ">" sign
			// If ">" This means the arr[1] passed and arr[0] didn't. arr[0] needs to be condVal + 1
			// If "<" This means the arr[0] passed and arr[1] didn't. arr[1] needs to be condVal - 1

			if comp(arrCommand[0]) && comp(arrCommand[1]) {
				newInputSet = append(newInputSet, arrCommand)
			} else if !comp(arrCommand[0]) && !comp(arrCommand[1]) {
				// Do nothing
			} else {
				switch gtOLt {
				case ">":
					arrCommand[0] = condVal + 1
				case "<":
					arrCommand[1] = condVal - 1
				default:
					fmt.Println("Illegal comparison string:", gtOLt)
					return ""
				}
				newInputSet = append(newInputSet, arrCommand)
			}

		}
		sortRange(newInputSet)
		inputSet = mergeRange(newInputSet)
	}

	// Now we calculate the length of the input set

	sum := 0

	for _, inp := range inputSet {
		sum += inp[1] - inp[0] + 1
	}

	return fmt.Sprintln("There are", sum, "possible inputs to the solution of 2026.")
}

// Sorts a range of integers in place.
// This only sorts it based on the first element of the [2]int.
// Will use insertion sort because it's easy to implement.
// Will assume that ranges[0] <= ranges[1].
// Equal first elements will not have their second element be considered in the sort
func sortRange(ranges [][2]int) {
	for i := range len(ranges) {
		curr := ranges[i]
		for j := i - 1; j >= 0; j-- {
			// Compare with curr
			// If curr[0] < ranges[j][0]
			// Swap the current index with the one above it and continue
			if curr[0] < ranges[j][0] {
				ranges[j], ranges[j+1] = ranges[j+1], ranges[j]
			} else {
				// If it's not less, we found the right place for ranges[i]
				break
			}
		}
	}
}

// Assuming that the slice that's passed is already sorted with sortRange.
// Merges ranges where there are overlaps.
func mergeRange(ranges [][2]int) [][2]int {
	res := [][2]int{}
	currArr := [2]int{}
	hasCurrArr := false

	for _, arr := range ranges {
		if !hasCurrArr {
			currArr = arr
			hasCurrArr = true
			continue
		}

		// Compare to curr arr
		// This means this next array is part of the last array actually
		// We need to find what the new extent needs to be
		if currArr[0] <= arr[0] && currArr[1]+1 >= arr[0] {
			maximum := max(arr[1], currArr[1])
			currArr[1] = maximum
		} else {
			// eject currArr into res and then set this as currArr
			res = append(res, currArr)
			currArr = arr
		}
	}

	res = append(res, currArr)

	return res
}

// Takes the whole command string
// Returns a function that takes a single integer and returns a boolean.
// Also returns the integer value of the comparison
// and whether ">" or "<"
// It is the comparison function within the command string.
func createComparator(line string) (comparator func(int) bool, condVal int, gtOLt string) {
	args := strings.Fields(line)
	if len(args) != 9 {
		fmt.Printf("Command does not have a comparison clause: %s.\n", line)
		return
	}

	gtOLt = args[7]

	if args[8] == "acc" {
		switch gtOLt {
		case "<":
			gtOLt = ">"
		case ">":
			gtOLt = "<"
		}
		condVal = stringToI(args[6])
	} else if args[6] == "acc" {
		condVal = stringToI(args[8])
	} else {
		fmt.Printf("No variable comparison in command: %s.\n", line)
	}

	comparator = func(i int) bool {
		switch gtOLt {
		case ">":
			return i > condVal
		case "<":
			return i < condVal
		default:
			fmt.Println("Invalid command format:", line)
			return false
		}
	}

	return
}

// Takes the regular input command.
// Calculates what the input should be based on the given solution.
// Consider: y = mx + b.
// This function will calculate x by doing this:
// x = (y - b) / m
func getInput2(line string, solution int) int {
	args := strings.Fields(line)
	if len(args) < 5 {
		fmt.Println("Invalid command format:", line)
	}

	arg1 := args[2]
	op := args[3]
	arg2 := args[4]

	m := 0
	b := 0

	if arg1 == "acc" {
		m++
	} else {
		b += stringToI(arg1)
	}

	if arg2 == "acc" {
		switch op {
		case "-":
			m--
		default:
			m++
		}
	} else {
		switch op {
		case "-":
			b -= stringToI(arg2)
		default:
			b += stringToI(arg2)
		}
	}

	return (solution - b) / m
}

// Alright. I did some more stuff on paper
// Graphed what these equations would look like and came up with some rules.
// There's some solution pruning you can do by just looking at the next command with a conditional

// No pruning at all for commands without a conditional, that's just straight forward
// But for the ones with a conditional,
// Consider y = mx + b
// Every equation we have takes this form

// If the slope is positive, there's a potential for
// a range of values to be pruned
// If we are looking at x > cond
// Then the prune looks like any solution in this range
// cond < y && y <= f(cond) where f(cond) is the value when you put it into the function f(x) = mx + b
// If we are looking at x < cond
// Then the prune looks like
// y < cond && y >= f(x)
// Any solution that fits those conditions are impossible to achieve

// Now if the slope is negative, we have a scenario of max and mins
// if x > cond then we have a max
// max = whichever is greater, cond or f(cond + 1)

// If x < cond then we have a min
// min = whichever is lesser than cond or f(cond - 1)

// I think I'm going to make a command2 type that includes a solutionQualifier: func(int) bool
// Returns true if the solution can be in the set of solutions for this equation, otherwise false
// We will use this to filter what getInputs returns
// getInputs will then gain a new parameter, qualifier func(int) bool and it will be the previous command's qualifier,
// if the previous command exists

// func solvePart2(input string) string {
// 	solution := 2026
// 	solutionSet := map[int]struct{}{solution: {}}

// 	trimmed := strings.TrimSpace(input)
// 	lines := strings.Split(trimmed, "\n")
// 	commands := []command2{}

// 	for _, line := range lines {
// 		commands = append(commands, commandTo2(getCommand(line)))
// 	}

// 	for i := len(commands) - 1; i >= 0; i-- {
// 		newSolutionSet := map[int]struct{}{}
// 		currentCommand := commands[i]
// 		qualifier := func(i int) bool {
// 			return true
// 		}
// 		if i != 0 {
// 			qualifier = commands[i-1].qualifier
// 		}
// 		for sol := range solutionSet {
// 			inputs := getInputs(currentCommand.line, sol, qualifier)
// 			for _, num := range inputs {
// 				newSolutionSet[num] = struct{}{}
// 			}
// 		}
// 		fmt.Println("Processing command", i, "with a solution set of", len(newSolutionSet), "and last set of", len(solutionSet))
// 		solutionSet = newSolutionSet
// 	}
// 	fmt.Println(solutionSet)
// 	fmt.Println(len(solutionSet))
// 	return ""
// }

// Well the solution below unfortunately runs out of memory :(
// There has to be some simplification trick that I am not seeing...

// So
// This seemed like an insurmountable task until
// I tried the test inputs on paper.
// It seems like we just have to run the command prompts backwards
// Starting from a single integer input
// There's some algebra to be done, but it's not impossible.
// For lines that have a conditional
// If what results to be the input from our current solution set
// satisfies the conditional, then we have to add that solution to the mix
// It's a set of solutions that we have to solve for backwards

// I don't have a clear algorithm in my head yet so I think I'll just start
// writing and see what happens

// We essentially need a helper that given a solution and a command line
// it needs to spit out all possible input values

// func solvePart2(input string) string {
// 	solution := 2026
// 	solutionSet := map[int]struct{}{solution: {}}

// 	trimmed := strings.TrimSpace(input)
// 	lines := strings.Split(trimmed, "\n")
// 	// We need to iterate backwards so
// 	for i := len(lines) - 1; i >= 0; i-- {
// 		fmt.Println("Processing command", i, "with a solution set of", len(solutionSet))
// 		newSolutionSet := map[int]struct{}{}
// 		line := lines[i]
// 		for sol := range solutionSet {
// 			inputs := getInputs(line, sol)
// 			for _, num := range inputs {
// 				newSolutionSet[num] = struct{}{}
// 			}
// 		}
// 		solutionSet = newSolutionSet
// 	}

// 	fmt.Println(solutionSet)
// 	fmt.Println(len(solutionSet))

// 	return ""
// }

type command2 struct {
	command
	qualifier func(int) bool
}

func commandTo2(comm command) command2 {
	args := strings.Fields(comm.line)

	// If no condition, all solutions qualify
	if len(args) == 5 {
		return command2{
			command: comm,
			qualifier: func(i int) bool {
				return true
			},
		}
	}

	if len(args) != 9 {
		fmt.Println("Invalid command:", comm.line)
		return command2{}
	}

	// Now we need to find the slope and the condition
	op := args[3]
	arg := args[4]
	positiveSlope := true
	if op == "-" && arg == "acc" {
		positiveSlope = false
	}

	arg1 := args[6]
	cond := args[7]
	arg2 := args[8]

	condVal := 0
	if arg1 != "acc" {
		condVal = stringToI(arg1)
	}
	if arg2 != "acc" {
		condVal = stringToI(arg2)
	}

	// flip the condition, we are always assuming that "acc" is on the left side of the comparison
	if arg2 == "acc" {
		switch cond {
		case "<":
			cond = ">"
		case ">":
			cond = "<"
		}
	}

	qualifierFunc := func(sol int) bool {
		// fmt.Println("Qualifier for:", comm.line)
		if positiveSlope {
			condValEval := comm.operation(condVal, true)
			if condValEval == condVal {
				// fmt.Println("qualifier same value", condVal, condValEval)
				return true
			}
			switch cond {
			case ">":
				// fmt.Println("positive slope, greater than")
				return !(condVal < sol && sol <= condValEval)
			case "<":
				// fmt.Println("positive slope, less than")
				return !(sol < condVal && sol >= condValEval)
			default:
				fmt.Println("No matching cond for:", cond)
				return false
			}
		}
		// all negative slope here
		switch cond {
		// max
		case ">":
			// fmt.Println("negative slope, greater than")
			condValEval := comm.operation(condVal+1, true)
			maximum := max(condValEval, condVal)
			return sol <= maximum
		// min
		case "<":
			// fmt.Println("negative slope, less than")
			condValEval := comm.operation(condVal-1, true)
			minimum := min(condValEval, condVal)
			return sol >= minimum
		default:
			fmt.Println("No matching cond for:", cond)
			return false
		}
	}

	return command2{
		command:   comm,
		qualifier: qualifierFunc,
	}
}

// This will return all possible inputs with a solution from a command line
// Taking into account the conditional if it exists
func getInputs(line string, solution int, qualifier func(int) bool) []int {
	res := []int{}

	args := strings.Fields(line)

	if len(args) < 5 {
		fmt.Printf("Incorrectly formatted command: %s.\n", line)
		return res
	}

	arg1 := args[2]
	op := args[3]
	arg2 := args[4]

	unknownFactor := 0
	constant := 0

	if arg1 == "acc" {
		unknownFactor++
	} else {
		constant += stringToI(arg1)
	}
	if arg2 == "acc" {
		if op == "-" {
			unknownFactor--
		} else {
			unknownFactor++
		}
	} else {
		if op == "-" {
			constant -= stringToI(arg2)
		} else {
			constant += stringToI(arg2)
		}
	}

	if unknownFactor == 0 {
		fmt.Printf("This command causes the input to zero: %s.\n", line)
		return res
	}

	input := (solution - constant) / unknownFactor

	// No conditional, return this solution set now
	if len(args) == 5 {
		if qualifier(input) {
			res = append(res, input)
		}
		return res
	}

	// We have a conditional so lets get to it
	if len(args) != 9 {
		fmt.Printf("Incorrectly formatted command: %s.\n", line)
		return res
	}

	arg3 := args[6]
	cond := args[7]
	arg4 := args[8]

	first := 0
	second := 0

	if arg3 == "acc" {
		first = input
	} else {
		first = stringToI(arg3)
	}
	if arg4 == "acc" {
		second = input
	} else {
		second = stringToI(arg4)
	}

	if cond == ">" && first > second {
		res = append(res, input)
	} else if cond == "<" && first < second {
		res = append(res, input)
	}

	// Now we need to check if it's even possible for the current solution
	// To "skip" this condition if it was passed in as an input
	// It would determine whether it's a possible input of this set
	if arg3 == "acc" {
		first = solution
	} else {
		first = stringToI(arg3)
	}
	if arg4 == "acc" {
		second = solution
	} else {
		second = stringToI(arg4)
	}

	if cond == ">" && first <= second {
		res = append(res, solution)
	} else if cond == "<" && first >= second {
		res = append(res, solution)
	}

	// This should properly prune the backwards stepping hopefully!
	if len(res) == 0 {
		fmt.Printf("There was no solution to: %s, with %d as the solution.\n", line, solution)
	}

	newRes := []int{}
	for _, num := range res {
		if qualifier(num) {
			newRes = append(newRes, num)
		}
	}

	return newRes
}

func stringToI(s string) int {
	num, err := strconv.Atoi(s)
	if err != nil {
		fmt.Printf("Error parsing string to int: %v.\n", err)
		return 0
	}
	return num
}
