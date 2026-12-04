package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example{
		{File: "test.txt", Part1: 16, Part2: 29},
	})
}
