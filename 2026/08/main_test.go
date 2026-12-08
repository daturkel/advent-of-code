package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[string, int]{
		{File: "test.txt", Part1: "dceacbed", Part2: 0},
	})
}
