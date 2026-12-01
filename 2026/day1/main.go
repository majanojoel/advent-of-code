package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	args := os.Args
	if len(args) != 2 {
		log.Fatalln("a path must be provided")
	}
	path := os.Args[1]
	counts, err := parseIDCounts(path)
	if err != nil {
		log.Fatal(err)
	}
	mostCommon, leastCommon, err := mostAndLeastCommonIDs(counts)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Most common answer: %d\n", product(mostCommon))
	fmt.Printf("Least common answer: %d\n", product(leastCommon))
}

// parseIDCounts reads one ID per line and returns how many times each ID appears.
func parseIDCounts(path string) (map[int]int, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("os.Open: %w", err)
	}
	defer file.Close()
	counts := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("strconv.Atoi: %w", err)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("(*bufio.Scanner).Err: %w", err)
	}
	return counts, nil
}

// mostAndLeastCommonIDs returns the three most common IDs and the three least
// common IDs. Most common ties go to the lower ID; least common ties put the
// higher ID first.
func mostAndLeastCommonIDs(counts map[int]int) ([3]int, [3]int, error) {
	var mostCommon, leastCommon [3]int
	if len(counts) < 3 {
		return mostCommon, leastCommon, fmt.Errorf("need at least 3 distinct IDs, got %d", len(counts))
	}
	// Map iteration order is random, so sort with a tie-breaker to keep the result deterministic.
	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		if c := cmp.Compare(counts[b], counts[a]); c != 0 {
			return c
		}
		return cmp.Compare(a, b)
	})
	for i := range 3 {
		mostCommon[i] = ids[i]
		leastCommon[i] = ids[len(ids)-1-i]
	}
	return mostCommon, leastCommon, nil
}

func product(ids [3]int) int {
	return ids[0] * ids[1] * ids[2]
}
