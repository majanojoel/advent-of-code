package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKnownPaths(t *testing.T) {
	testCases := []struct {
		program       string
		totalDistance int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, testCase := range testCases {
		require.Equal(t, testCase.totalDistance, CalculateDistance(testCase.program))
	}
}

func TestKnownPathsPart2(t *testing.T) {
	testCases := []struct {
		program       string
		totalDistance int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, testCase := range testCases {
		require.Equal(t, testCase.totalDistance, CalculateDistancePart2(testCase.program), testCase.program)
	}
}
