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
	fmt.Println(CalculateDistance(program))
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
