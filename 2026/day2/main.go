package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatalln("a path must be provided")
	}
	path := os.Args[1]
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalln(err)
	}
	program := strings.TrimSpace(string(data))
	fmt.Println("Part 1:", CalculateDistance(program))
	fmt.Println("Part 2:", CalculateDistancePart2(program))
}

// {"roygbv", 11},
// roygbvroygbvroygbvroygbvroygbv
func CalculateDistance(program string) int {
	locations := map[rune]int{'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	// starting location at 'r'
	currLoc := 0
	totalDistance := 0
	for _, char := range program {
		nextLoc, ok := locations[char]
		if !ok {
			log.Fatalf("unexpected character %q in program", char)
		}
		diff := nextLoc - currLoc
		// cases
		switch {
		case diff == 0:
			totalDistance += len(locations)
		case diff < 0:
			// This means that we need to loop around so say we're at 4, next is 3, dist should be 5, diff is -1
			// Say we're at 5, next is 2, dist is 3, diff is -3
			totalDistance += len(locations) + diff
		case diff > 0:
			totalDistance += diff
		}
		currLoc = nextLoc
	}
	return totalDistance
}

// CalculateDistancePart2 rearranges the program greedily: before each move the
// robot takes the remaining color that is furthest away clockwise. Staying on
// the current color is a full lap (6), one step back is 5, and so on.
func CalculateDistancePart2(program string) int {
	locations := map[rune]int{'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	numLocations := len(locations)
	counts := make([]int, numLocations)
	for _, char := range program {
		loc, ok := locations[char]
		if !ok {
			log.Fatalf("unexpected character %q in program", char)
		}
		counts[loc]++
	}
	// starting location at 'r'
	currLoc := 0
	totalDistance := 0
	for range len(program) {
		// Check colors from furthest (the current one) to nearest (one step ahead).
		for distance := numLocations; distance >= 1; distance-- {
			nextLoc := (currLoc + distance) % numLocations
			if counts[nextLoc] > 0 {
				counts[nextLoc]--
				totalDistance += distance
				currLoc = nextLoc
				break
			}
		}
	}
	return totalDistance
}
