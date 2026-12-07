package main

import (
	"aoc2026/aoc"
	"testing"
)

func TestSolve(t *testing.T) {
	aoc.TestExamples(t, solve, []aoc.Example[string, string]{
		{File: "test.txt", Part1: "10185,13797", Part2: "0,0"},
	})
}
