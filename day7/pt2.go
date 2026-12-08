package day7

import (
	"fmt"

	"aoc2026/day3"
)

func solvePart2(input string) string {
	// Okay the below needs some help
	// I have gaussian elimination down, but it doesn't seem like it worked
	// I think I have to dedupe the instructions
	// I think I need to do the first level where I just substitute where each location name appears
	// and replace any dupes

	// trimmed := strings.TrimSpace(input)
	// lines := strings.Split(trimmed, "\n")
	// keepDeduping := true

	// for keepDeduping {
	// 	keepDeduping = false
	// 	uniqueCommand := map[string]string{}
	// 	keepString := ""
	// 	replaceString := ""

	// Outer:
	// 	for _, line := range lines {
	// 		words := strings.Fields(line)
	// 		curr := parseLine(line)
	// 		switch curr.kind {
	// 		case at:
	// 			name := words[0]
	// 			words[0] = "REDACTED"
	// 			key := strings.Join(words, " ")
	// 			existing, ok := uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name
	// 		case from:
	// 			// Do name first
	// 			// Then the end
	// 			wordsCopy := []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name := words[0]
	// 			wordsCopy[0] = "REDACTED"
	// 			key := strings.Join(wordsCopy, " ")
	// 			existing, ok := uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name

	// 			wordsCopy = []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name = words[4]
	// 			wordsCopy[4] = "REDACTED"
	// 			key = strings.Join(wordsCopy, " ")
	// 			existing, ok = uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name
	// 		case between:
	// 			wordsCopy := []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name := words[0]
	// 			wordsCopy[0] = "REDACTED"
	// 			key := strings.Join(wordsCopy, " ")
	// 			existing, ok := uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name

	// 			// Original
	// 			wordsCopy = []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name = words[3]
	// 			wordsCopy[3] = "REDACTED"
	// 			key = strings.Join(wordsCopy, " ")
	// 			existing, ok = uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name

	// 			// Switcheroni
	// 			wordsCopy = []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name = words[3]
	// 			wordsCopy[3] = wordsCopy[5]
	// 			wordsCopy[5] = "REDACTED"
	// 			key = strings.Join(wordsCopy, " ")
	// 			existing, ok = uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name

	// 			// Original
	// 			wordsCopy = []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name = words[5]
	// 			wordsCopy[5] = "REDACTED"
	// 			key = strings.Join(wordsCopy, " ")
	// 			existing, ok = uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name

	// 			// Switcheroni
	// 			wordsCopy = []string{}
	// 			wordsCopy = append(wordsCopy, words...)
	// 			name = words[5]
	// 			wordsCopy[5] = wordsCopy[3]
	// 			wordsCopy[3] = "REDACTED"
	// 			key = strings.Join(wordsCopy, " ")
	// 			existing, ok = uniqueCommand[key]
	// 			if ok && existing != name {
	// 				keepString = existing
	// 				replaceString = name
	// 				break Outer
	// 			}
	// 			uniqueCommand[key] = name

	// 		default:
	// 			fmt.Printf("Bad kind %v.\n", curr)
	// 			return ""
	// 		}
	// 	}

	// 	if keepString != "" && replaceString != "" {
	// 		keepDeduping = true
	// 		for i, line := range lines {
	// 			words := strings.Fields(line)
	// 			for j, word := range words {
	// 				if word == replaceString {
	// 					words[j] = keepString
	// 				}
	// 			}
	// 			lines[i] = strings.Join(words, " ")
	// 		}
	// 	}
	// }

	// uniqueInstructions := map[string]struct{}{}

	// for _, line := range lines {
	// 	uniqueInstructions[line] = struct{}{}
	// }

	// newInstructions := ""

	// for k := range uniqueInstructions {
	// 	newInstructions += k + "\n"
	// }

	// allInstructions := getInstructions(newInstructions)

	// This was not enough.
	// We also have to dedupe the between switcheronis

	// I had to look up some help on how to solve this because there's just no
	// Easy logical explanatory way to solve part 2
	// System of equations
	// Going to use gaussian elimination
	// Going to assign an index for each "location"

	// Index of where this location should be in our augmented matrix
	locIndex := map[string]int{}
	// We'll make X 0 so it's at the top of our gaussian elimination stuff
	// There are only 3 types of statements
	// For each statement, we get an augmented row
	// For the "at" kind it's
	// X = val so [1, val] The 1, is placed wherever its index is meant to be

	// For the "from" kind it's
	// X = val + Y
	// X - Y = val so [1 -1 val] where X and Y indices are supposed to be, they are 1 and -1

	// For the "between" kind it's
	// X = (Y + Z) / 2
	// 2X = Y + Z
	// 2X - Y - Z = 0 so [2 -1 -1 0] matching where X, Y, and Z indices are

	// We will need separate matrices for row and column

	// Then we have to create the algorithm to solve for the underdetermined system of equations
	// first iteration from top left
	// until we have iterated all the way down or all the way to the right
	// at the last iteration,
	instructions := getInstructions(input)

	locIndex["X"] = 0

	for _, instr := range instructions {

		if _, ok := locIndex[instr.name]; !ok {
			locIndex[instr.name] = len(locIndex)
		}

		if instr.kind == from || instr.kind == between {
			if _, ok := locIndex[instr.from]; !ok {
				locIndex[instr.from] = len(locIndex)
			}
		}

		if instr.kind == between {
			if _, ok := locIndex[instr.to]; !ok {
				locIndex[instr.to] = len(locIndex)
			}
		}
	}

	for k, v := range locIndex {
		if v == len(locIndex)-1 {
			locIndex[k] = 0
		}
	}

	locIndex["X"] = len(locIndex) - 1

	rowMatrix := [][]float64{}
	colMatrix := [][]float64{}
	lastIndex := len(locIndex)

	for _, instr := range instructions {
		emptyRowArray := make([]float64, lastIndex+1)
		emptyColArray := make([]float64, lastIndex+1)
		switch instr.kind {
		case at:
			currIndex, ok := locIndex[instr.name]
			if !ok {
				fmt.Printf("No index found for %s.\n", instr.name)
				return ""
			}
			emptyRowArray[currIndex] = 1
			emptyColArray[currIndex] = 1
			emptyRowArray[lastIndex] = float64(instr.rowChange)
			emptyColArray[lastIndex] = float64(instr.colChange)
		case from:
			nameIndex, ok := locIndex[instr.name]
			if !ok {
				fmt.Printf("No index found for %s.\n", instr.name)
				return ""
			}
			fromIndex, ok := locIndex[instr.from]
			if !ok {
				fmt.Printf("No index found for %s.\n", instr.from)
				return ""
			}
			emptyRowArray[nameIndex] = 1
			emptyRowArray[fromIndex] = -1
			emptyRowArray[lastIndex] = float64(instr.rowChange)
			emptyColArray[nameIndex] = 1
			emptyColArray[fromIndex] = -1
			emptyColArray[lastIndex] = float64(instr.colChange)
		case between:
			nameIndex, ok := locIndex[instr.name]
			if !ok {
				fmt.Printf("No index found for %s.\n", instr.name)
				return ""
			}
			fromIndex, ok := locIndex[instr.from]
			if !ok {
				fmt.Printf("No index found for %s.\n", instr.from)
				return ""
			}
			toIndex, ok := locIndex[instr.to]
			if !ok {
				fmt.Printf("No index found for %s.\n", instr.to)
				return ""
			}
			emptyRowArray[nameIndex] = 2
			emptyRowArray[fromIndex] = -1
			emptyRowArray[toIndex] = -1
			emptyColArray[nameIndex] = 2
			emptyColArray[fromIndex] = -1
			emptyColArray[toIndex] = -1
		default:
			fmt.Printf("No matching kind for %v.\n", instr.kind)
			return ""
		}
		rowMatrix = append(rowMatrix, emptyRowArray)
		colMatrix = append(colMatrix, emptyColArray)
	}

	// Algo
	// - Keep a count of how many pivots we have established
	//     - This is the count of rows we skip when we start + apply operations
	// - Keep a count of which pivot we are working on

	// Find row to pivotize
	// First loop through starting at the index of the number of pivots we have established
	// to the end of the matrix
	// In each loop, check the index of the current pivots we are working on
	// If it's not 0, swap the position of the matrix[pivotsEstablished], matrix[i] = matrix[i], matrix[pivotsEstablished]
	// and BREAK

	// If we found one
	// transform pivotsEstablished row to ones for currPivot
	/*
		slice := matrix[pivotsEstablished]
		divisor = slice[currPivot]
		for i := currPivot; i < lastIndex + 1; i++ {
			slice[i] /= divisor
		}
		matrix[pivotsEstablished] = slice
	*/
	// Then, everything below pivotsEstablished to len(matrix)
	// We need to zero out currPivot
	/*
		for i := pivotsEstablished + 1; i < len(matrix); i++ {
			copyReference := []float64{}
			copyReference = append(copyReference, matrix[pivotsEstablished]...)
			currentSlice := matrix[i]
			multiplyBy := currentSlice[currentPivot] * -1
			for i, num := range copyReference {
			copyReference[i] *= multiplyBy
			}
			// Now add copyReference to every element of current slice
			// And add it mback to the matrix in its location
			for j, num := range currentSlice {
			currentSlice[j] += copyReference[j]
			}
			matrix[i] = currentSlice
		}
	*/
	// ONLY IF WE FOUND ONE
	// Increment pivotsEstablished and increment currentPivot

	// If we  didn't find one, increment currentPivot and loop again

	pivotsEstablished := 0
	currPivot := 0
	currMatrix := rowMatrix

	for currPivot < lastIndex && pivotsEstablished < len(currMatrix) {
		foundMatrix := []float64{}
		for i := pivotsEstablished; i < len(currMatrix); i++ {
			if currMatrix[i][currPivot] != 0 {
				currMatrix[i], currMatrix[pivotsEstablished] = currMatrix[pivotsEstablished], currMatrix[i]
				foundMatrix = currMatrix[pivotsEstablished]
				break
			}
		}
		if len(foundMatrix) == 0 {
			// We didn't find this pivot, we increment currPivot and continue
			currPivot++
			continue
		}

		// If we did find one, we need to transform it and reassign it
		divisor := foundMatrix[currPivot]
		for i := currPivot; i < lastIndex+1; i++ {
			foundMatrix[i] /= divisor
		}
		currMatrix[pivotsEstablished] = foundMatrix

		// Now we zero out everything below this pivot
		for i := pivotsEstablished + 1; i < len(currMatrix); i++ {
			copyReference := []float64{}
			copyReference = append(copyReference, currMatrix[pivotsEstablished]...)
			currentSlice := currMatrix[i]
			multiplyBy := currentSlice[currPivot] * -1
			for i := range len(copyReference) {
				copyReference[i] *= multiplyBy
			}
			for i := range len(currentSlice) {
				currentSlice[i] += copyReference[i]
			}
			currMatrix[i] = currentSlice
		}
		currPivot++
		pivotsEstablished++
	}

	// Now we have to go backwards... from our pivotsEstablished
	// Starting from the last array in the currMatrix
	// find the pivot index
	// if no pivot index, skip it

	for i := len(currMatrix) - 1; i > 0; i-- {
		currentSlice := currMatrix[i]
		pivotIndex := findPivot(currentSlice)
		if pivotIndex == -1 {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			sliceModify := currMatrix[j]
			pivotVal := sliceModify[pivotIndex]
			sliceCopy := []float64{}
			sliceCopy = append(sliceCopy, currentSlice...)

			for k := range len(sliceCopy) {
				sliceCopy[k] *= pivotVal * -1
			}

			if allZero(sliceCopy) {
				continue
			}

			for k := range len(sliceModify) {
				sliceModify[k] += sliceCopy[k]
			}
			currMatrix[j] = sliceModify
		}
	}

	pivotsEstablished = 0
	currPivot = 0
	currMatrix = colMatrix

	for currPivot < lastIndex && pivotsEstablished < len(currMatrix) {
		foundMatrix := []float64{}
		for i := pivotsEstablished; i < len(currMatrix); i++ {
			if currMatrix[i][currPivot] != 0 {
				currMatrix[i], currMatrix[pivotsEstablished] = currMatrix[pivotsEstablished], currMatrix[i]
				foundMatrix = currMatrix[pivotsEstablished]
				break
			}
		}
		if len(foundMatrix) == 0 {
			// We didn't find this pivot, we increment currPivot and continue
			currPivot++
			continue
		}

		// If we did find one, we need to transform it and reassign it
		divisor := foundMatrix[currPivot]
		for i := currPivot; i < lastIndex+1; i++ {
			foundMatrix[i] /= divisor
		}
		currMatrix[pivotsEstablished] = foundMatrix

		// Now we zero out everything below this pivot
		for i := pivotsEstablished + 1; i < len(currMatrix); i++ {
			copyReference := []float64{}
			copyReference = append(copyReference, currMatrix[pivotsEstablished]...)
			currentSlice := currMatrix[i]
			multiplyBy := currentSlice[currPivot] * -1
			for i := range len(copyReference) {
				copyReference[i] *= multiplyBy
			}
			for i := range len(currentSlice) {
				currentSlice[i] += copyReference[i]
			}
			currMatrix[i] = currentSlice
		}
		currPivot++
		pivotsEstablished++
	}

	// Now we have to go backwards... from our pivotsEstablished
	// Starting from the last array in the currMatrix
	// find the pivot index
	// if no pivot index, skip it

	for i := len(currMatrix) - 1; i > 0; i-- {
		currentSlice := currMatrix[i]
		pivotIndex := findPivot(currentSlice)
		if pivotIndex == -1 {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			sliceModify := currMatrix[j]
			pivotVal := sliceModify[pivotIndex]
			sliceCopy := []float64{}
			sliceCopy = append(sliceCopy, currentSlice...)

			for k := range len(sliceCopy) {
				sliceCopy[k] *= pivotVal * -1
			}

			if allZero(sliceCopy) {
				continue
			}

			for k := range len(sliceModify) {
				sliceModify[k] += sliceCopy[k]
			}
			currMatrix[j] = sliceModify
		}
	}

	return fmt.Sprintf("The coordinates of X is %.0f,%.0f.\n", rowMatrix[len(rowMatrix)-1][lastIndex], colMatrix[len(colMatrix)-1][lastIndex])
}

func allZero(mat []float64) bool {
	for _, num := range mat {
		if num != 0 {
			return false
		}
	}
	return true
}

func findPivot(mat []float64) int {
	// returns -1 if there is no pivot
	for i := range mat {
		if i == 1.0 {
			return i
		}
	}
	fmt.Printf("Unable to find pivot in %v.\n", mat)
	return -1
}

// Below is all silly stuff

// func solvePart2(input string) string {
// 	// So I'm guessing that the instructions are not just one directional
// 	// Like some of the instructions might require algebra
// 	// For example, to find X,
// 	// The instruction for it in my input is
// 	// ABC is +123,-123 from X

// 	// We know what ABC is, but from my current way of parsing, we will never find X.
// 	// I have to perform algebra on how I parse the from and between types
// 	// For from, if we have at least one, we can find the other one

// 	// For between, if we have at least two, we can find the last one

// 	// I am just going to copy code from my last problem and paste it here and modify it
// 	// :)
// 	// Yay laziness
// 	instructions := getInstructions(input)
// 	locations := map[string]day3.Coordinate{}
// 	xMark := day3.Coordinate{}
// 	lastLen := 5000

// 	for len(instructions) > 0 {

// 		// If nothing can be done any more, break
// 		if lastLen == len(instructions) {
// 			break
// 		}
// 		lastLen = len(instructions)
// 		// Check if X has already been found
// 		s, ok := locations["X"]
// 		if ok {
// 			xMark = s
// 			break
// 		}

// 		// If not, loop through the instructions
// 		// and try to apply
// 		nextInstructions := []instruction{}
// 		for _, instr := range instructions {
// 			switch instr.kind {
// 			case at:
// 				locations[instr.name] = day3.Coordinate{
// 					Row: instr.rowChange,
// 					Col: instr.colChange,
// 				}
// 			case from:
// 				fromCoord, ok1 := locations[instr.from]
// 				nameCoord, ok2 := locations[instr.name]
// 				if !ok1 && !ok2 {
// 					nextInstructions = append(nextInstructions, instr)
// 				} else if ok1 {
// 					locations[instr.name] = day3.Coordinate{
// 						Row: fromCoord.Row + instr.rowChange,
// 						Col: fromCoord.Col + instr.colChange,
// 					}
// 				} else if ok2 {
// 					locations[instr.from] = day3.Coordinate{
// 						Row: nameCoord.Row - instr.rowChange,
// 						Col: nameCoord.Col - instr.colChange,
// 					}
// 				}
// 			case between:
// 				fromCoord, ok1 := locations[instr.from]
// 				toCoord, ok2 := locations[instr.to]
// 				nameCoord, ok3 := locations[instr.name]

// 				referenceKnown := []day3.Coordinate{}
// 				nameKnown := []day3.Coordinate{}
// 				if ok1 {
// 					referenceKnown = append(referenceKnown, fromCoord)
// 				}
// 				if ok2 {
// 					referenceKnown = append(referenceKnown, toCoord)
// 				}
// 				if ok3 {
// 					nameKnown = append(nameKnown, nameCoord)
// 				}

// 				sumKnown := len(referenceKnown) + len(nameKnown)

// 				if sumKnown != 2 {
// 					if sumKnown != 3 {
// 						unknownNames := ""
// 						if !ok1 {
// 							unknownNames += instr.from + " "
// 						}
// 						if !ok2 {
// 							unknownNames += instr.to + " "
// 						}
// 						if !ok3 {
// 							unknownNames += instr.name + " "
// 						}
// 						nextInstructions = append(nextInstructions, instr)
// 					}
// 				} else {
// 					if ok1 && ok2 {
// 						locations[instr.name] = day3.Coordinate{
// 							Row: (fromCoord.Row + toCoord.Row) / 2,
// 							Col: (fromCoord.Col + toCoord.Col) / 2,
// 						}
// 						continue
// 					}
// 					// At this point, we know the named is known
// 					// Only from or to are unknown
// 					knownCoord := day3.Coordinate{}
// 					unknownName := ""
// 					if ok1 {
// 						knownCoord = fromCoord
// 						unknownName = instr.to
// 					} else {
// 						knownCoord = toCoord
// 						unknownName = instr.from
// 					}

// 					// Now we do the algebra
// 					// named = (from + to) / 2
// 					// 2 * named = from + to
// 					// from (or to) = (2 * named) - to (or from)

// 					locations[unknownName] = day3.Coordinate{
// 						Row: (2 * nameCoord.Row) - knownCoord.Row,
// 						Col: (2 * nameCoord.Col) - knownCoord.Col,
// 					}
// 				}

// 			default:
// 				fmt.Printf("Unable to classify kind: %v.\n", instr.kind)
// 				return ""
// 			}
// 		}

// 		instructions = nextInstructions
// 	}

// 	// Failed assessment...
// 	// if len(instructions) != 0 {
// 	// 	// Characterize remaining instructions
// 	// 	remaining := map[string]*problemTally{}
// 	// 	for _, instr := range instructions {
// 	// 		pType, unknown := characterizeInstruction(instr, locations)
// 	// 		for _, name := range unknown {
// 	// 			tally, ok := remaining[name]
// 	// 			if !ok {
// 	// 				tally = &problemTally{}
// 	// 				remaining[name] = tally
// 	// 			}
// 	// 			switch pType {
// 	// 			case "a":
// 	// 				tally.a++
// 	// 			case "b":
// 	// 				tally.b++
// 	// 			case "c":
// 	// 				tally.c++
// 	// 			case "d":
// 	// 				tally.d++
// 	// 			default:
// 	// 				fmt.Printf("Unable to find pType %s.\n", pType)
// 	// 				return ""
// 	// 			}
// 	// 		}
// 	// 	}

// 	// 	remainingCount := map[problemTally]int{}
// 	// 	for k, v := range remaining {

// 	// 		target := problemTally{
// 	// 			a: 1,
// 	// 			b: 0,
// 	// 			c: 0,
// 	// 			d: 1,
// 	// 		}

// 	// 		if *v == target {
// 	// 			fmt.Println(k)
// 	// 		}

// 	// 		if _, ok := remainingCount[*v]; !ok {
// 	// 			remainingCount[*v] = 1
// 	// 		} else {
// 	// 			remainingCount[*v]++
// 	// 		}
// 	// 	}

// 	// 	fmt.Println(remainingCount)
// 	// }

// 	// return fmt.Sprintf("The X is at %d,%d.\n", xMark.Row, xMark.Col)
// 	// Ah shoot this wasn't helpful

// 	// I think we step down the instruction line
// 	// After we've parsed everything we can,
// 	// Need to make a map of remaining instructions keyed by the name of the unknown
// 	// The record will be map[name][]newInstructionType
// 	/*
// 		type newInstructionType struct {
// 			instructionString string
// 			unknowns []string
// 		}
// 	*/

// 	// We'll start at X's instructions, collect next instructions to parse
// 	// we'll have a seen := map[string]struct{}{}
// 	// Where we will record the instructionString and skip adding an instruction to the next batch
// 	// if we've seen it
// 	// Then finish when there are no more instructions left
// 	// Then we print the instructions in order the we saw it...

// 	if len(instructions) != 0 {
// 		remainingRecord := map[string][]newInstructionType{}
// 		for _, instr := range instructions {
// 			_, unknown := characterizeInstruction(instr, locations)
// 			for _, unk := range unknown {
// 				arr, ok := remainingRecord[unk]
// 				if !ok {
// 					arr = []newInstructionType{}
// 				}
// 				newUnk := []string{}
// 				for _, unk2 := range unknown {
// 					if unk != unk2 {
// 						newUnk = append(newUnk, unk2)
// 					}
// 				}
// 				arr = append(arr, newInstructionType{
// 					instructionString: instr.instructionString,
// 					unknowns:          newUnk,
// 				})

// 				remainingRecord[unk] = arr
// 			}
// 		}

// 		seen := map[string]struct{}{}
// 		seenOrdered := []string{}
// 		next := remainingRecord["X"]

// 		for len(next) != 0 {
// 			newNext := []newInstructionType{}
// 			for _, curr := range next {
// 				_, ok := seen[curr.instructionString]
// 				if ok {
// 					continue
// 				}
// 				seen[curr.instructionString] = struct{}{}
// 				seenOrdered = append(seenOrdered, curr.instructionString)
// 				for _, nextUp := range curr.unknowns {
// 					if val, ok := remainingRecord[nextUp]; ok {
// 						newNext = append(newNext, val...)
// 					}
// 				}
// 			}
// 			next = newNext
// 		}

// 		for _, k := range seenOrdered {
// 			words := strings.Fields(k)
// 			for i, word := range words {
// 				if _, ok := locations[word]; ok {
// 					words[i] = "KNOWN"
// 				}
// 			}
// 			fmt.Println(words)
// 		}

// 		fmt.Println(len(seenOrdered))

// 	}

// 	return fmt.Sprintf("%v\n", xMark)
// }

type newInstructionType struct {
	instructionString string
	unknowns          []string
}

func characterizeInstruction(instr instruction, known map[string]day3.Coordinate) (pType string, unknown []string) {
	unknown = []string{}
	remainingType := instrType{}
	remainingType.nameKnown = 0
	remainingType.referenceKnown = 0
	switch instr.kind {
	case from:
		remainingType.kind = from
		unknown = []string{instr.from, instr.name}
		if _, ok := known[instr.from]; ok {
			fmt.Printf("This instruction is known %v.\n", instr)
			return
		}
		if _, ok := known[instr.name]; ok {
			fmt.Printf("This instruction is known %v.\n", instr)
			return
		}
	case between:
		remainingType.kind = between
		if _, ok := known[instr.name]; ok {
			remainingType.nameKnown = 1
		} else {
			unknown = append(unknown, instr.name)
		}
		if _, ok := known[instr.from]; ok {
			remainingType.referenceKnown += 1
		} else {
			unknown = append(unknown, instr.from)
		}
		if _, ok := known[instr.to]; ok {
			remainingType.referenceKnown += 1
		} else {
			unknown = append(unknown, instr.to)
		}
		if remainingType.nameKnown+remainingType.referenceKnown > 1 {
			fmt.Printf("This instruction is known %v.\n", instr)
			return
		}
	default:
		fmt.Printf("This instruction is known %v.\n", instr)
		return
	}

	pType = remainingMap[remainingType]

	return
}

type instrType struct {
	kind           instructionType // from or between
	nameKnown      int             // 0 or 1
	referenceKnown int             // 0 or 1 or 2
}

var remainingMap = map[instrType]string{
	{
		kind:           from,
		nameKnown:      0,
		referenceKnown: 0,
	}: "a",
	{
		kind:           between,
		nameKnown:      0,
		referenceKnown: 0,
	}: "b",
	{
		kind:           between,
		nameKnown:      1,
		referenceKnown: 0,
	}: "c",
	{
		kind:           between,
		nameKnown:      0,
		referenceKnown: 1,
	}: "d",
}

type problemTally struct {
	a int
	b int
	c int
	d int
}
