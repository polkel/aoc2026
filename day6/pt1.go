package day6

import (
	"fmt"
	"strconv"
	"strings"
)

func solvePart1(input string) string {
	// I am not really sure how to solve this one
	// My first thoughts are that I have to actually recreate the square grid in some fashion
	// Like each light I make a struct with north, east, west, south fields
	// But how do I find the correct orientation!

	// Another thought that I have is that I just find the edges and take it from there
	// I can find the middle if I find the values of the edges
	// Start at one edge, find the middle
	// go to the opposite edge, find the middle
	// Then find the shortest distance between those two edges
	// The middle of that shortest path is the middle middle
	// Let's do this I suppose...

	instructions := getInstructions(input)
	lightMap := getLightMap(instructions)
	corners := findCorners(lightMap)

	first := corners[0]
	second := corners[1]
	third := corners[2]
	fourth := corners[3]

	firstPath := findShortestPath(lightMap, first, second)
	secondPath := findShortestPath(lightMap, first, third)

	var farCorner *light
	shortCorners := []*light{}

	if len(firstPath) == len(secondPath) {
		farCorner = fourth
		shortCorners = []*light{second, third}
	} else if len(firstPath) > len(secondPath) {
		farCorner = second
		shortCorners = []*light{third, fourth}
	} else {
		farCorner = third
		shortCorners = []*light{second, fourth}
	}

	// These are the edges in opposite paths
	path1 := findShortestPath(lightMap, first, shortCorners[0])
	path2 := findShortestPath(lightMap, shortCorners[1], farCorner)

	// Find the middle of each path
	mid1 := path1[len(path1)/2]
	mid2 := path2[len(path2)/2]

	midLight1, ok1 := lightMap[mid1]
	midLight2, ok2 := lightMap[mid2]

	if !ok1 || !ok2 {
		fmt.Printf("One of these light IDs are missing: %d, %d.\n", mid1, mid2)
		return ""
	}

	finalPath := findShortestPath(lightMap, midLight1, midLight2)

	middle := finalPath[len(finalPath)/2]

	return fmt.Sprintf("The ID of the light in the exact middle of the grid is %d.\n", middle)
}

type light struct {
	id    int
	edges []*light
}

type instruction struct {
	source       int
	destinations []int
}

func getInstructions(input string) []instruction {
	instructions := []instruction{}
	lines := strings.Fields(input)
	for _, line := range lines {
		line = strings.ReplaceAll(line, "-", " ")
		line = strings.ReplaceAll(line, ",", " ")
		numStrs := strings.Fields(line)
		instr := instruction{
			source:       0,
			destinations: []int{},
		}

		for i, numStr := range numStrs {
			num, ok := strconv.Atoi(numStr)
			if ok != nil {
				fmt.Printf("Cannot convert %s to int.", numStr)
				return instructions
			}
			if i == 0 {
				instr.source = num
			} else {
				instr.destinations = append(instr.destinations, num)
			}
		}
		instructions = append(instructions, instr)
	}
	return instructions
}

func getLightMap(instructions []instruction) map[int]*light {
	res := map[int]*light{}
	for _, instr := range instructions {
		sourceLight, ok := res[instr.source]

		if !ok {
			sourceLight = &light{
				id:    instr.source,
				edges: []*light{},
			}
			res[instr.source] = sourceLight
		}

		for _, dest := range instr.destinations {
			destLight, ok := res[dest]
			if !ok {
				destLight = &light{
					id:    dest,
					edges: []*light{},
				}
				res[dest] = destLight
			}
			sourceLight.edges = append(sourceLight.edges, destLight)
			destLight.edges = append(destLight.edges, sourceLight)
		}
	}
	return res
}

func findCorners(lights map[int]*light) []*light {
	corners := []*light{}
	for _, k := range lights {
		if len(k.edges) == 2 {
			corners = append(corners, k)
		}
	}
	return corners
}

func findShortestPath(lights map[int]*light, from, to *light) (path []int) {
	seen := map[int]struct{}{
		from.id: {},
	}
	// A collection of paths so far
	next := [][]int{{from.id}}

	// Breadth first search implementation
	for len(next) != 0 {
		nextPaths := [][]int{}
		// Loop through existing paths
		for _, path := range next {
			// guard clause
			if len(path) == 0 {
				continue
			}

			// Find the last spot in this path
			lastLightID := path[len(path)-1]
			lastLight, ok := lights[lastLightID]
			if !ok {
				fmt.Printf("Invalid light ID: %d.\n", lastLightID)
				continue
			}

			// Attempt to add all of the next paths if possible
			for _, nextLight := range lastLight.edges {
				pathCopy := []int{}
				pathCopy = append(pathCopy, path...)
				pathCopy = append(pathCopy, nextLight.id)
				// If we've seen this light already, just move on
				if _, ok := seen[nextLight.id]; ok {
					continue
				}
				// Otherwise, check if it's our destination and return
				if nextLight.id == to.id {
					return pathCopy
				}
				// Otherwise, add this to the next path to explore
				// and add it to seen
				nextPaths = append(nextPaths, pathCopy)
				seen[nextLight.id] = struct{}{}
			}
		}
		// Set the new paths to iterate on in the next loop
		next = nextPaths
	}
	// Couldn't find a path....
	return nil
}
