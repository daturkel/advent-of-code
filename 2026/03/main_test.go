package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[int, int]{
		{File: "test.txt", Part1: 1, Part2: 1},
		{File: "test0-1.txt", Part1: 0, Part2: 1},
		{File: "test0-6.txt", Part1: 0, Part2: 6},
		{File: "test2-2.txt", Part1: 2, Part2: 2},
		{File: "test2-4.txt", Part1: 2, Part2: 4},
		{File: "test5-6.txt", Part1: 5, Part2: 6},
		{File: "test91-196.txt", Part1: 91, Part2: 196},
	})
}
