package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMostAndLeastCommonIDs_Example_ShouldReturnExpected(t *testing.T) {
	counts, err := parseIDCounts("testdata/example1.txt")
	assert.NoError(t, err)
	mostCommon, leastCommon, err := mostAndLeastCommonIDs(counts)
	assert.NoError(t, err)
	assert.Equal(t, [3]int{57, 43, 76}, mostCommon)
	assert.Equal(t, [3]int{55, 45, 78}, leastCommon)
	assert.Equal(t, 186276, product(mostCommon))
	assert.Equal(t, 193050, product(leastCommon))
}

func TestMostAndLeastCommonIDs_Ties_ShouldBeDeterministic(t *testing.T) {
	counts := map[int]int{1: 2, 2: 2, 3: 2, 4: 2, 5: 2}
	// Map iteration order is random, so run several times to catch order dependence.
	for range 20 {
		mostCommon, leastCommon, err := mostAndLeastCommonIDs(counts)
		assert.NoError(t, err)
		assert.Equal(t, [3]int{1, 2, 3}, mostCommon)
		assert.Equal(t, [3]int{5, 4, 3}, leastCommon)
	}
}

func TestMostAndLeastCommonIDs_FewerThanThreeIDs_ShouldError(t *testing.T) {
	_, _, err := mostAndLeastCommonIDs(map[int]int{1: 1, 2: 1})
	assert.Error(t, err)
}

func TestParseIDCounts_NoTrailingNewline_ShouldCountLastLine(t *testing.T) {
	counts, err := parseIDCounts("testdata/no_trailing_newline.txt")
	assert.NoError(t, err)
	assert.Equal(t, map[int]int{1: 1, 2: 2}, counts)
}
