package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[int, int]{
		{File: "test.txt", Part1: 290521, Part2: 0},
		{File: "test2.txt", Part1: 50104, Part2: 0},
		{File: "test3.txt", Part1: 1853455, Part2: 0},
	})
}
