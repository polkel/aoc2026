package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"aoc2026/day1"
	"aoc2026/day10"
	"aoc2026/day11"
	"aoc2026/day12"
	"aoc2026/day2"
	"aoc2026/day3"
	"aoc2026/day4"
	"aoc2026/day5"
	"aoc2026/day6"
	"aoc2026/day7"
	"aoc2026/day8"
	"aoc2026/day9"
	"aoc2026/templateday"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Welcome to polkel's library of 2026 Advent of Code problems and solutions!")
	fmt.Println("Please enter the day you would like to see:")
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Something went wrong: %v\n", err)
		return
	}
	num, err := strconv.Atoi(strings.TrimSpace(input))
	if err != nil {
		fmt.Printf("Input must be a valid integer: %v\n", err)
		return
	}

	// Add below whenever we have a new
	var day templateday.AdventDay
	switch num {
	case 1:
		day = day1.Day1{}
	case 2:
		day = day2.Day2{}
	case 3:
		day = day3.Day3{}
	case 4:
		day = day4.Day4{}
	case 5:
		day = day5.Day5{}
	case 6:
		day = day6.Day6{}
	case 7:
		day = day7.Day7{}
	case 8:
		day = day8.Day8{}
	case 9:
		day = day9.Day9{}
	case 10:
		day = day10.Day10{}
	case 11:
		day = day11.Day11{}
	case 12:
		day = day12.Day12{}
	default:
		fmt.Printf("Day %d has not been implemented yet!\n", num)
		return
	}

	test := false
	fmt.Println("Would you like to see the test solutions? (y/n)")
	input, err = reader.ReadString('\n')
	if err != nil {
		fmt.Printf("Something went wrong: %v\n", err)
		return
	}
	switch strings.TrimSpace(input) {
	case "y":
		test = true
	case "n":
		test = false
	default:
		fmt.Println("Invalid input.")
		return
	}

	printDivider(fmt.Sprintf("DAY %d", num))
	presentProblem(day, test)
}

func presentProblem(a templateday.AdventDay, test bool) {
	printDivider("PROBLEM PT 1")
	fmt.Println(a.Part1Problem())
	time.Sleep(2 * time.Second)

	printDivider("INPUTS")
	if test {
		fmt.Println(a.Part1TestInput())
	} else {
		fmt.Println(a.Part1Input())
	}

	printDivider("SOLUTION")
	now := time.Now()
	if test {
		fmt.Println(a.Part1TestSolution())
	} else {
		fmt.Println(a.Part1Solution())
	}
	duration := time.Since(now)
	fmt.Printf("\nSolution took %d milliseconds.\n", duration.Milliseconds())
	time.Sleep(2 * time.Second)

	printDivider("PROBLEM PT 2")
	fmt.Println(a.Part2Problem())
	time.Sleep(2 * time.Second)

	printDivider("INPUTS")
	if test {
		fmt.Println(a.Part2TestInput())
	} else {
		fmt.Println(a.Part2Input())
	}

	printDivider("SOLUTION")
	now = time.Now()
	if test {
		fmt.Println(a.Part2TestSolution())
	} else {
		fmt.Println(a.Part2Solution())
	}
	duration = time.Since(now)
	fmt.Printf("\nSolution took %d milliseconds.\n", duration.Milliseconds())
}

func printDivider(s string) {
	fmt.Printf("\n\n -------------------- %s -------------------- \n\n", s)
}
