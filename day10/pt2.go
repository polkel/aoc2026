package day10

import (
	"container/heap"
	"fmt"
	"strconv"
	"time"

	"aoc2026/day9"
)

// The current brute force BFS iteration below does not work...

// After some soul searching, I'm going to try and use a min-heap
// Full disclosure, this was not my idea, but I got a bit of a hint from AI
// Not the full answer, but just enough to get me going on an idea again
// Essentially, I'm going to keep each mazeSet in a min heap
// The priority will be movesTaken + maximumMovesRemaining
// Max moves remaining means, the most moves a maze in the set needs to solve the problem

// BFS will be a bit interesting
// Now we will store the mazeSet in a map[string]int
// Where int is the number of moves when we saw that mazeSet
// If that mazeSet exists in the map and the number of moves is less than what's stored
// We update that and keep that branch
// If it's a state that has an equal amount or more moves, we prune it

// Going to work on implementing the heap first from the golang docs
// https://pkg.go.dev/container/heap#example-package-PriorityQueue

func solvePart2(input string) string {
	sections := getSections(input)
	sectionsMin := []int{}

	for i, section := range sections {
		subsects := getSubsections(section)
		mazes := []maze2{}
		for _, subsect := range subsects {
			mazes = append(mazes, subsectionToMaze(subsect).initMaze2())
		}

		// This is where we initialize the queue
		pq := PriorityQueue{&Item{
			value:    mazes,
			priority: getPriority(mazes),
			index:    0,
		}}
		heap.Init(&pq)

		// Now we have the prio queue,
		// we need to make the visited
		key, moves := getMazeKey2(mazes)
		visitedMoves := map[string]int{key: moves}

		for pq.Len() > 0 {
			fmt.Println("Number of possibilities:", pq.Len(), "States visited:", len(visitedMoves), "Section:", i)

			item := heap.Pop(&pq).(*Item)
			currMazes := item.value
			if isMazeSetSolved2(currMazes) {
				sectionsMin = append(sectionsMin, currMazes[0].moves)
				break
			}
			dirs := []day9.Direction{day9.N, day9.E, day9.S, day9.W}
			for _, dir := range dirs {
				newMazeSet := []maze2{}
				for _, currMaze := range currMazes {
					newMaze := moveMaze(currMaze.maze, dir)
					newMazeSet = append(newMazeSet, maze2{
						maze:  newMaze,
						moves: currMaze.moves + 1,
					})
				}
				// Check if this newMazeSet is already in the visited
				key, moves := getMazeKey2(newMazeSet)
				if num, ok := visitedMoves[key]; ok && num <= moves {
					// If this state has been reached
					// In the same number of moves or less
					// We continue
					continue
				}
				visitedMoves[key] = moves
				heap.Push(&pq, &Item{
					value:    newMazeSet,
					priority: getPriority(newMazeSet),
				})
			}
		}
	}

	product := 1

	for _, num := range sectionsMin {
		product *= num
	}

	fmt.Println(sectionsMin)

	return fmt.Sprintf("The product of the minimum number of moves to solve each section is %d.\n", product)
}

func getMazeKey2(inp []maze2) (string, int) {
	moves := inp[0].moves
	rows := ""
	cols := ""
	for _, curr := range inp {
		rows += strconv.Itoa(curr.position.Row)
		cols += strconv.Itoa(curr.position.Col)
	}
	return rows + "|" + cols, moves
}

func (m maze) initMaze2() maze2 {
	return maze2{
		maze:  m,
		moves: 0,
	}
}

func getPriority(inp []maze2) int {
	maxMoves := 0
	stepsTaken := inp[0].moves

	for _, curr := range inp {
		solved, moves := solveMaze(curr.maze)
		if !solved {
			fmt.Println("Unable to solve this maze...")
			curr.showMaze()
			time.Sleep(5 * time.Second)
			return 999
		}
		if moves > maxMoves {
			maxMoves = moves
		}
	}

	return maxMoves + stepsTaken
}

// Graveyard of bruteforce below
// func solvePart2(input string) string {
// 	// Well I'm going to try and brute force this part I guess

// 	// We are going to do the same approach
// 	// However, for every iteration, we're going to just move all the mazes per section up, down, left, and right
// 	// We will check if any of those next "states" has already been reached previously and prune.
// 	// Still going to use the same map Set approach, except we are going to create a custom hash for the map

// 	// So like for []maze
// 	// the hash will be the combines strings of all row coords and all col coords
// 	// so like "row1row2row3|col1col2col3"
// 	// These should be unique to the position of the maze of everything, so yeah
// 	sections := getSections(input)
// 	sectionMin := []int{}

// 	for i, section := range sections {
// 		subsects := getSubsections(section)
// 		mazes := []maze{}
// 		for _, subsect := range subsects {
// 			mazes = append(mazes, subsectionToMaze(subsect))
// 		}

// 		// Solve subsection, boolean and int like the last one
// 		// add it to the section min
// 		// we multiply at the end
// 		solved, moves := solveSection(mazes)

// 		if !solved {
// 			fmt.Printf("Could not solve section %d!\n", i)
// 			return ""
// 		}

// 		sectionMin = append(sectionMin, moves)
// 	}

// 	product := 1

// 	for _, num := range sectionMin {
// 		product *= num
// 	}

// 	fmt.Println(sectionMin)

// 	return fmt.Sprintf("The product of all of the section's minimum moves is %d.\n", product)
// }

// We need a new maze type that keeps a hold of its own count of moves
type maze2 struct {
	maze
	moves int
}

// priority queue min heap section :)

type Item struct {
	value    []maze2
	priority int
	index    int
}

type PriorityQueue []*Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	// Pop should be the lowest priority
	// Since we are storing the values by least amount moves is the highest
	// Prio
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}

func (pq *PriorityQueue) update(item *Item, value []maze2, priority int) {
	item.value = value
	item.priority = priority
	heap.Fix(pq, item.index)
}

// end min heap section :)

func solveSection(inp []maze) (solved bool, moves int) {
	visited := map[string]struct{}{getMazeKey(inp): {}}
	mazeSets := [][]maze{inp}
	moves = 0

	for len(mazeSets) > 0 {
		fmt.Println("Current moves:", moves, " Length of sets:", len(mazeSets))
		nextMazeSets := [][]maze{}
		for _, current := range mazeSets {
			// Check once if this set is solved
			if isMazeSetSolved(current) {
				return true, moves
			}

			// Just move in all directions and check
			dirs := []day9.Direction{day9.N, day9.E, day9.S, day9.W}
			for _, dir := range dirs {
				newMazeSet := []maze{}
				for _, thisMaze := range current {
					// Suppress this if it's too much
					// thisMaze.showMaze()

					newMazeSet = append(newMazeSet, moveMaze(thisMaze, dir))
				}
				key := getMazeKey(newMazeSet)
				if _, ok := visited[key]; ok {
					// This next state has already been reached
					// Do not append
					continue
				}
				visited[key] = struct{}{}
				nextMazeSets = append(nextMazeSets, newMazeSet)
			}
		}
		moves++
		mazeSets = nextMazeSets
	}

	return false, 0
}

func isMazeSetSolved(inp []maze) bool {
	for _, this := range inp {
		if this.position != this.end {
			return false
		}
	}
	return true
}

func isMazeSetSolved2(inp []maze2) bool {
	for _, this := range inp {
		if this.position != this.end {
			return false
		}
	}
	return true
}

func getMazeKey(inp []maze) string {
	rows := ""
	cols := ""
	for _, curr := range inp {
		rows += strconv.Itoa(curr.position.Row)
		cols += strconv.Itoa(curr.position.Col)
	}
	return rows + "|" + cols
}

func moveMaze(inp maze, dir day9.Direction) maze {
	maybeNext := day9.AddCoordinates(inp.position, day9.Movement[dir])
	allNexts := inp.getNextMoves()

	nextPresent := false
	for _, next := range allNexts {
		if next == maybeNext {
			nextPresent = true
		}
	}

	if !nextPresent {
		return inp
	}

	return maze{
		grid:     inp.grid,
		start:    inp.start,
		end:      inp.end,
		position: maybeNext,
	}
}
