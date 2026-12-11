package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[int, int]{
		{File: "test.txt", Part1: 3545, Part2: 40},
	})
}
