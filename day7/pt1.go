package day7

import (
	"fmt"
	"strconv"
	"strings"

	"aoc2026/day3"
)

func solvePart1(input string) string {
	// Okay, I think we just continue to iterate through the instructions
	// Deduct the coordinates that we can
	// There are three types of instructions
	// we will call the "at" instruction the ones that just give us the coordinates
	// The "between" instruction depends on two other coordinates
	// The "from" instruction depend on one other coordinate and solving it from there

	// We remove the instruction from the next set of instructions to iterate through
	// if they are successfully applied.

	// So components:
	// - Make an instruction type with a weak enum
	// - instructionType: "at" | "from" |"between"
	// - name: string (this is the coordinate we are trying to find)
	// - from: string
	// - to: string
	// - rowChange: int
	// - colChange: int

	// For an "at" instruction, from and to are just zero strings
	// the rowChange and colChange will be the coordinates
	// For a "from" instruction, only the "from" will be named
	// rowChange and colChange are what you have to add to the "from" location
	// For a "between" instruction, both from and to are populated
	// rowChange and colChange are both blank

	// Then we hold a running map[string]coordinate
	// Every iteration, we check if SHOVEL has already been defined
	// If so, we break and the solution is complete

	instructions := getInstructions(input)
	locations := map[string]day3.Coordinate{}
	shovel := day3.Coordinate{}

	for len(instructions) > 0 {
		// Check if shovel has already been found
		s, ok := locations["SHOVEL"]
		if ok {
			shovel = s
			break
		}

		// If not, loop through the instructions
		// and try to apply
		nextInstructions := []instruction{}
		for _, instr := range instructions {
			switch instr.kind {
			case at:
				locations[instr.name] = day3.Coordinate{
					Row: instr.rowChange,
					Col: instr.colChange,
				}
			case from:
				fromCoord, ok := locations[instr.from]
				if !ok {
					nextInstructions = append(nextInstructions, instr)
				} else {
					locations[instr.name] = day3.Coordinate{
						Row: fromCoord.Row + instr.rowChange,
						Col: fromCoord.Col + instr.colChange,
					}
				}
			case between:
				fromCoord, ok1 := locations[instr.from]
				toCoord, ok2 := locations[instr.to]
				if !ok1 || !ok2 {
					nextInstructions = append(nextInstructions, instr)
				} else {
					locations[instr.name] = day3.Coordinate{
						Row: (fromCoord.Row + toCoord.Row) / 2,
						Col: (fromCoord.Col + toCoord.Col) / 2,
					}
				}

			default:
				fmt.Printf("Unable to classify kind: %v.\n", instr.kind)
				return ""
			}
		}

		instructions = nextInstructions
	}

	return fmt.Sprintf("The SHOVEL is at %d,%d.\n", shovel.Row, shovel.Col)
}

type instructionType string

const (
	at      instructionType = "at"
	from    instructionType = "from"
	between instructionType = "between"
)

type instruction struct {
	kind              instructionType
	name              string
	from              string
	to                string
	rowChange         int
	colChange         int
	instructionString string
}

func getInstructions(input string) []instruction {
	res := []instruction{}
	trimmed := strings.TrimSpace(input)
	lines := strings.Split(trimmed, "\n")
	for _, line := range lines {
		res = append(res, parseLine(line))
	}
	return res
}

func parseLine(line string) instruction {
	words := strings.Fields(line)
	instr := instruction{}

	// Check at
	// VMQD is at 18554,17916
	if strings.Contains(line, " at ") {
		instr = parseAt(words)
	}

	// Check from
	// SNGP is +86,-102 from BJVV
	if strings.Contains(line, " from ") {
		instr = parseFrom(words)
	}

	// Check between
	// TGJCVS is between RJHJK and BNQMNN
	if strings.Contains(line, " between ") {
		instr = parseBetween(words)
	}

	instr.instructionString = line

	return instr
}

func convertCoords(coordinate string) (row, col int) {
	coords := strings.Split(coordinate, ",")

	row, ok1 := strconv.Atoi(coords[0])
	col, ok2 := strconv.Atoi(coords[1])

	if ok1 != nil || ok2 != nil {
		fmt.Printf("Unable to parse coordinates: %s.\n", coordinate)
	}
	return
}

func parseAt(words []string) instruction {
	name := words[0]
	coordinate := words[3]
	row, col := convertCoords(coordinate)

	return instruction{
		kind:      at,
		name:      name,
		rowChange: row,
		colChange: col,
	}
}

func parseFrom(words []string) instruction {
	name := words[0]
	coordinate := words[2]
	row, col := convertCoords(coordinate)
	fromName := words[4]

	return instruction{
		kind:      from,
		name:      name,
		from:      fromName,
		rowChange: row,
		colChange: col,
	}
}

func parseBetween(words []string) instruction {
	name := words[0]
	fromName := words[3]
	toName := words[5]
	return instruction{
		kind: between,
		name: name,
		from: fromName,
		to:   toName,
	}
}
