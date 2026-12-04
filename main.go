package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type adventDay[T any] interface {
	part1Problem() string
	part1Input() []T
	part1Solution() string
	part2Problem() string
	part2Input() []T
	part2Solution() string
}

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
	var day adventDay[any]
	switch num {
	default:
		fmt.Printf("Day %d has not been implemented yet!\n", num)
		return
	}

	presentProblem(day)
}

func presentProblem(a adventDay[any]) {
	printDivider("PROBLEM PT 1")
	fmt.Println(a.part1Problem())
	time.Sleep(5 * time.Second)
	printDivider("INPUTS")
	fmt.Println(a.part1Input()...)
	printDivider("SOLUTION")
	fmt.Println(a.part1Solution())
	time.Sleep(5 * time.Second)
	printDivider("PROBLEM PT 2")
	fmt.Println(a.part2Problem())
	time.Sleep(5 * time.Second)
	printDivider("INPUTS")
	fmt.Println(a.part2Input()...)
	printDivider("SOLUTION")
	fmt.Println(a.part2Solution())
}

func printDivider(s string) {
	fmt.Printf("\n\n -------------------- %s -------------------- \n\n", s)
}
