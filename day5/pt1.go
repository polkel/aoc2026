package day5

import (
	"fmt"
	"strconv"
	"strings"
)

func solvePart1(input string) string {
	// First, we split up the commands and classify them.

	// Then I'm thinking of making a "digits" struct
	// That will have representations of the current digits
	// Based on its string, rune slice, and int value
	// Make each method that will affect it

	// THEN i don't know...
	// We need to get every permutation of commands from our list
	// and restrict it to a length of 3
	// So I'll have to make a new function for that

	// THEN we create a "set"
	// But really it's just going to be map[int]struct{}
	// So that we can keep track of all the unique keys

	// Then at the end, sum up all the keys in that map and we have
	// our answer

	vals := map[int][][]string{}
	cmds := getCommands(input)
	cmdPerms := perms(cmds, 3)

	for _, cmdSet := range cmdPerms {
		init := microwave{
			value:     0,
			digitStr:  "0",
			digitRune: []rune{'0'},
		}
		for _, command := range cmdSet {
			if isOct(command) {
				init.oct()
			} else if isBksp(command) {
				init.backspace()
			} else if ok, num := isMult(command); ok {
				init.mult(num)
			} else if ok, num = isDiv(command); ok {
				init.div(num)
			} else if ok2, from, to := isReplace(command); ok2 {
				init.replace(from, to)
			} else if ok2, to = isAppend(command); ok2 {
				init.append(to)
			} else {
				fmt.Printf("No matching command for %s.\n", command)
				return "oops"
			}
		}
		cmdArray, ok := vals[init.value]
		if !ok {
			cmdArray = [][]string{}
		}
		cmdArray = append(cmdArray, cmdSet)
		vals[init.value] = cmdArray
	}

	sum := 0

	for k := range vals {
		sum += k
	}

	return fmt.Sprintf("The sum of all distinct values is %d.\n", sum)
}

func getCommands(input string) []string {
	commands := strings.Fields(input)
	for i, command := range commands {
		// Strip brackets
		temp := []rune(command)
		temp = temp[1 : len(temp)-1]
		commands[i] = string(temp)
	}
	return commands
}

func isOct(command string) bool {
	return command == "oct"
}

func isBksp(command string) bool {
	return command == "bksp"
}

func isMult(command string) (bool, int) {
	temp := []rune(command)
	if len(temp) == 0 || temp[0] != '*' {
		return false, 0
	}
	toConvert := temp[1:]
	num, ok := strconv.Atoi(string(toConvert))
	if ok != nil {
		fmt.Printf("Could not convert %v to an int.\n", string(toConvert))
		return false, 0
	}
	return true, num
}

func isDiv(command string) (bool, int) {
	temp := []rune(command)
	if len(temp) == 0 || temp[0] != '/' {
		return false, 0
	}
	toConvert := temp[1:]
	num, ok := strconv.Atoi(string(toConvert))
	if ok != nil {
		fmt.Printf("Could not convert %v to an int.\n", string(toConvert))
		return false, 0
	}

	if num == 0 {
		fmt.Println("Cannot divide by 0.")
		return false, 0
	}

	return true, num
}

func isReplace(command string) (res bool, from, to rune) {
	temp := []rune(command)
	foundDash := false
	dashIndex := 0
	for i, letter := range temp {
		if foundDash {
			if letter != '>' {
				fmt.Printf("Found improperly formed command %s.\n", command)
				res = false
				return
			}
			break
		}
		if letter == '-' {
			foundDash = true
			dashIndex = i
			continue
		}
	}

	if !foundDash {
		res = false
		return
	}

	fromSlice := temp[:dashIndex]
	toSlice := temp[dashIndex+2:]

	if len(fromSlice) != 1 || len(toSlice) != 1 {
		fmt.Printf("Found improperly formed command %s.\n", command)
		res = false
		return
	}

	_, ok1 := strconv.Atoi(string(fromSlice))
	_, ok2 := strconv.Atoi(string(toSlice))

	if ok1 != nil || ok2 != nil {
		fmt.Printf("Found improperly formed command %s.\n", command)
		res = false
		return
	}

	from = fromSlice[0]
	to = toSlice[0]
	res = true
	return
}

func isAppend(command string) (bool, rune) {
	temp := []rune(command)
	if len(temp) != 1 {
		return false, '0'
	}

	_, ok := strconv.Atoi(command)

	if ok != nil {
		fmt.Printf("Invalid command %s.\n", command)
		return false, '0'
	}

	return true, temp[0]
}

type microwave struct {
	digitStr  string
	digitRune []rune
	value     int
}

func (m *microwave) append(input rune) {
	if m.value == 0 {
		// Do not append more zeroes on each other
		if input == '0' {
			return
		}

		m.digitStr = string(input)
		m.digitRune = []rune{input}
		// No checking here, because theoretically
		// we already checked in the isAppend function
		m.value, _ = strconv.Atoi(m.digitStr)
		return
	}
	// In this case, we really just append
	m.digitRune = append(m.digitRune, input)
	m.digitStr = string(m.digitRune)
	m.value, _ = strconv.Atoi(m.digitStr)
}

func (m *microwave) backspace() {
	if len(m.digitRune) < 2 {
		m.value = 0
		m.digitRune = []rune{'0'}
		m.digitStr = "0"
		return
	}
	m.digitRune = m.digitRune[:len(m.digitRune)-1]
	m.digitStr = string(m.digitRune)
	m.value, _ = strconv.Atoi(m.digitStr)
}

func (m *microwave) mult(num int) {
	m.value = m.value * num
	m.digitStr = strconv.Itoa(m.value)
	m.digitRune = []rune(m.digitStr)
}

func (m *microwave) div(num int) {
	m.value = m.value / num
	m.digitStr = strconv.Itoa(m.value)
	m.digitRune = []rune(m.digitStr)
}

func (m *microwave) replace(from, to rune) {
	for i, letter := range m.digitRune {
		if letter == from {
			m.digitRune[i] = to
		}
	}
	// After this conversion, we have to check for leading zeros
	// And eliminate them..
	// Probably convert it to string, get the value from Atoi
	// Convert back to strings and runes
	m.value, _ = strconv.Atoi(string(m.digitRune))
	m.digitStr = strconv.Itoa(m.value)
	m.digitRune = []rune(m.digitStr)
}

func (m *microwave) oct() {
	if m.value == 0 {
		return
	}

	currentVal := ""
	remaining := m.value
	currentMul := 8

	for remaining > 0 {
		remainder := remaining % currentMul
		remaining -= remainder
		digitToAdd := remainder / (currentMul / 8)
		currentVal = strconv.Itoa(digitToAdd) + currentVal
		currentMul *= 8
	}

	// currentVal string should be in oct now
	m.digitStr = currentVal
	m.digitRune = []rune(currentVal)
	m.value, _ = strconv.Atoi(m.digitStr)
}

func perms[T any](set []T, maxTimes int) [][]T {
	res := [][]T{}
	maxLen := min(maxTimes, len(set))
	if maxLen == 0 {
		return res
	}

	recursionRes := perms(set, maxTimes-1)

	for _, item := range set {
		res = append(res, []T{item})
		// Now attach this item to the front of everything in the response
		// Not sure if it really matters if it's the front or back
		for _, recItem := range recursionRes {
			copy := []T{}
			copy = append(copy, item)
			copy = append(copy, recItem...)
			res = append(res, copy)
		}
	}
	return res
}
