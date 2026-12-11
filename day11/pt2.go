package day11

import (
	"fmt"
	"strconv"
	"strings"
)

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

func solvePart2(input string) string {
	solution := 2026
	solutionSet := map[int]struct{}{solution: {}}

	trimmed := strings.TrimSpace(input)
	lines := strings.Split(trimmed, "\n")
	commands := []command2{}

	for _, line := range lines {
		commands = append(commands, commandTo2(getCommand(line)))
	}

	for i := len(commands) - 1; i >= 0; i-- {
		newSolutionSet := map[int]struct{}{}
		currentCommand := commands[i]
		qualifier := func(i int) bool {
			return true
		}
		if i != 0 {
			qualifier = commands[i-1].qualifier
		}
		for sol := range solutionSet {
			inputs := getInputs(currentCommand.line, sol, qualifier)
			for _, num := range inputs {
				newSolutionSet[num] = struct{}{}
			}
		}
		fmt.Println("Processing command", i, "with a solution set of", len(newSolutionSet), "and last set of", len(solutionSet))
		solutionSet = newSolutionSet
	}
	fmt.Println(solutionSet)
	fmt.Println(len(solutionSet))
	return ""
}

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
