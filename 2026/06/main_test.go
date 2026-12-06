package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[int, string]{
		{File: "test.txt", Part1: 6, Part2: "12,22"},
	})
}
