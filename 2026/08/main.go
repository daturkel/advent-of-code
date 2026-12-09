package main

import (
	"aoc2026/aoc"
	"math"
	"strconv"
	"strings"
)

const offset = 100_000_000_000_000

// solve (x^2+x)/2=y
// this gets us the largest triangle number < y
func getTriIdx(y int) int {
	c := -2 * y
	disc := math.Sqrt(float64(1 - 4*c))
	num := max(-1+disc, -1-disc)
	return int(num) / 2
}

// given x from above, get the triangle number back
func idxToTri(x int) int {
	return x * (x + 1) / 2
}

func main() { aoc.Run(solve) }

func find(idx int, seed string, cache map[int]rune) rune {
	lenSeed := len(seed)
	for {
		// if idx is in the seed, return it
		if idx < lenSeed {
			return rune(seed[idx])
		}
		// what's the highest triangle number below idx?
		triIdx := getTriIdx(idx - lenSeed)
		tri := idxToTri(triIdx)
		// how far are we from the highest triangle number
		triOffset := idx - lenSeed - tri
		// flip it and reverse it:
		// get the index that was used to generate our current index
		// think of it as triIdx + (triIdx - triOffset)
		// i.e. the index triOffset from the end of the data that got reversed-then-copied
		idx = triIdx*2 - triOffset
	}
}

func solve(input []string) (string, string, error) {
	seed := input[0][6:]
	start, _ := strconv.Atoi(input[1][16:])
	length, _ := strconv.Atoi(input[2][17:])

	cache := map[int]rune{}
	for seedIdx, char := range seed {
		cache[seedIdx] = char
	}

	part1 := strings.Builder{}
	idx := start - 1
	for range length {
		got := find(idx, seed, cache)
		part1.WriteRune(got)
		idx++
	}

	part2 := strings.Builder{}
	// index of the character, counting from end of the seed
	idx = start + offset - 1
	// make a cache of index -> char and seed it with the seed

	for range length {
		got := find(idx, seed, cache)
		part2.WriteRune(got)
		idx++
	}

	return part1.String(), part2.String(), nil
}
