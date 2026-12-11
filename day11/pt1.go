package day11

import (
	"fmt"
	"strconv"
	"strings"
)

// This seems suspiciously easy...

// But like all aoc problems
// There's likely a part two twist...
// Like rearrange the commands to get the highest value
// or something strange like that

// We obviously need a command parser
// The commands are always in the same structure
// acc = arg1 op arg2 [if arg3 conditional arg4]

// The command will always set the value to the accumulator
// So when we parse each line we can discard that

// All arguments can either be the current accumulator itself OR an integer value
// If a conditional exists in the command line
// It will always appear in the same place
// It needs to be evaluated first or else, it's a no-op

// All ops are either + or -
// Makes things easy for us

// All conditionals are either < or >
// I don't see anything else

// Design
// I think we should create a new type
// For each command
// It will hold the string of the command
// and a pointer to an integer, (the acc)
// Then make methods that evaluate that command

// actually I'm going to curry functions

func solvePart1(input string) string {
	startVal := 2026
	acc := startVal
	commands := getCommands(input)

	for _, comm := range commands {
		acc = comm.operation(acc, false)
	}

	return fmt.Sprintf("The location ID of item %d is %d.\n", startVal, acc)
}

type command struct {
	line      string
	operation func(int, bool) int
}

func getCommands(input string) []command {
	trimmed := strings.TrimSpace(input)
	lines := strings.Split(trimmed, "\n")
	commands := []command{}
	for _, line := range lines {
		commands = append(commands, getCommand(line))
	}
	return commands
}

// Command generator
func getCommand(line string) command {
	args := strings.Fields(line)

	// len is 5 if no conditional
	// len is 9 if conditional

	if len(args) < 5 {
		fmt.Printf("Invalid command format %s.\n", line)
		return command{}
	}

	arg1 := args[2]
	arg2 := args[4]
	op := args[3]

	funcToReturn := func(i int, b bool) int {
		sum := 0
		if arg1 != "acc" {
			num, err := strconv.Atoi(arg1)
			if err != nil {
				fmt.Printf("Error parsing string to int: %v.\n", err)
				return 0
			}
			sum += num
		} else {
			// arg1 is a variable
			sum += i
		}

		if arg2 != "acc" {
			num, err := strconv.Atoi(arg2)
			if err != nil {
				fmt.Printf("Error parsing string to int: %v.\n", err)
				return 0
			}
			// Check op
			if op == "-" {
				num *= -1
			}
			sum += num
		} else {
			// arg2 is a variable
			if op == "-" {
				sum -= i
			} else {
				sum += i
			}
		}

		// fmt.Printf("Ran %s. acc was %d.\n", line, i)

		return sum
	}

	// Now we have the function without the conditional, but let's check if we need to process the conditional
	// Return early if no conditionals
	if len(args) == 5 {
		return command{
			line:      line,
			operation: funcToReturn,
		}
	}

	if len(args) != 9 {
		fmt.Printf("Invalid command format %s.\n", line)
		return command{}
	}

	arg3 := args[6]
	arg4 := args[8]
	// These are only < or >
	cond := args[7]

	// Make a wrapper to the earlier funcToReturn
	newFuncToReturn := func(i int, override bool) int {
		if override {
			return funcToReturn(i, true)
		}

		first := 0
		second := 0
		if arg3 == "acc" {
			first = i
		} else {
			num, err := strconv.Atoi(arg3)
			if err != nil {
				fmt.Printf("Error parsing string to int: %v.\n", err)
				return 0
			}
			first = num
		}
		if arg4 == "acc" {
			second = i
		} else {
			num, err := strconv.Atoi(arg4)
			if err != nil {
				fmt.Printf("Error parsing string to int: %v.\n", err)
				return 0
			}
			second = num
		}

		if cond == "<" && first < second {
			return funcToReturn(i, true)
		} else if cond == ">" && first > second {
			return funcToReturn(i, true)
		} else {
			return i
		}
	}

	return command{
		line:      line,
		operation: newFuncToReturn,
	}
}

func op(arg1, arg2 int, op string) int {
	switch op {
	case "+":
		return arg1 + arg2
	case "-":
		return arg1 - arg2
	default:
		fmt.Printf("Illegal op %s.\n", op)
		return 0
	}
}
