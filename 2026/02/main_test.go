package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[int, int]{
		{File: "test.txt", Part1: 16, Part2: 25},
		{File: "test2.txt", Part1: 16, Part2: 32},
	})
}
