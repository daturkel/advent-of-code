package main

import (
	"aoc2026/aoc"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

func solve(input []string) (string, int, error) {
	seed := input[0][6:]
	start, _ := strconv.Atoi(input[1][16:])
	length, _ := strconv.Atoi(input[2][17:])
	minLength := start + length

	// grow the seed
	longSeed := strings.Builder{}
	longSeed.WriteString(seed)
	i := 0
	n := 1
	for longSeed.Len() < minLength+1000000000 {
		next := []rune(longSeed.String()[i : i+n])
		slices.Reverse([]rune(next))
		longSeed.WriteString(string(next))
		i++
		n++
	}
	last := 0
	for i = range 18500000 {
		if i+length <= longSeed.Len() {
			if longSeed.String()[i:i+length] == "deacbedc" {
				fmt.Println(i, i-last)
				last = i
			}
		}
	}

	return longSeed.String()[start-1 : start+length-1], 0, nil
}
