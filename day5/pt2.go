package day5

import (
	"fmt"
	"strconv"
)

func solvePart2(input string) string {
	// So here's how we have to do this.
	// We have to keep a running set of values we have reached.
	// Then, starting at 0, press every button and check the results
	// If the resulting value is already in the set, we don't add it to the next set
	// If the resulting value is not yet in the set, we add it to the set, but also
	// add that value to the next iteration
	// Then in the next iteration, for every thing in the current set, we find all possible values and repeat
	// Very importantly, disqualify any values that exceed 9999

	cmds := getCommands(input)
	next := []microwave{makeMicrowave(0)}
	uniqueVals := map[int]struct{}{0: {}}

	for len(next) > 0 {
		newNext := []microwave{}
		for _, mWave := range next {
			for _, cmd := range cmds {
				mCopy := mWave.copy()
				mCopy.runCommand(cmd)
				if mCopy.value > 9999 {
					continue
				}
				if _, ok := uniqueVals[mCopy.value]; !ok {
					uniqueVals[mCopy.value] = struct{}{}
					newNext = append(newNext, mCopy)
				}
			}
		}
		next = newNext
	}

	sum := 0

	for k := range uniqueVals {
		sum += k
	}

	return fmt.Sprintf("The sum of each distinct number is %d.\n", sum)
}

func (m *microwave) runCommand(command string) {
	if isOct(command) {
		m.oct()
	} else if isBksp(command) {
		m.backspace()
	} else if ok, num := isMult(command); ok {
		m.mult(num)
	} else if ok, num = isDiv(command); ok {
		m.div(num)
	} else if ok2, from, to := isReplace(command); ok2 {
		m.replace(from, to)
	} else if ok2, to = isAppend(command); ok2 {
		m.append(to)
	} else {
		fmt.Printf("No matching command for %s.\n", command)
	}
}

func (m *microwave) copy() microwave {
	newRuneSlice := []rune{}
	newRuneSlice = append(newRuneSlice, m.digitRune...)
	return microwave{
		digitStr:  m.digitStr,
		value:     m.value,
		digitRune: newRuneSlice,
	}
}

func makeMicrowave(val int) microwave {
	if val < 0 {
		return microwave{}
	}
	valStr := strconv.Itoa(val)
	return microwave{
		value:     val,
		digitStr:  valStr,
		digitRune: []rune(valStr),
	}
}
