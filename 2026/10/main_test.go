package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[int, int]{
		{File: "test.txt", Part1: 48384, Part2: 11424},
	})
}
