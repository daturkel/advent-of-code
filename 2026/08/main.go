package main

import (
	"aoc2026/aoc"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

const offset = 10

// solve (x^2+x)/2=y
func getTriangleIdx(y int) int {
	c := -2 * y
	disc := math.Sqrt(float64(1 - 4*c))
	num := max(-1+disc, -1-disc)
	return int(num) / 2
}

func idxToTri(x int) int {
	return x * (x + 1) / 2
}

func main() { aoc.Run(solve) }

func solve(input []string) (string, string, error) {
	seed := input[0][6:]
	start, _ := strconv.Atoi(input[1][16:])
	length, _ := strconv.Atoi(input[2][17:])
	minLength := start + length

	// grow the seed
	longSeed := strings.Builder{}
	longSeed.WriteString(seed)
	i := 0
	n := 1
	for longSeed.Len() < minLength+offset {
		next := []rune(longSeed.String()[i : i+n])
		slices.Reverse([]rune(next))
		longSeed.WriteString(string(next))
		i++
		n++
	}

	part1 := longSeed.String()[start-1 : start+length-1]

	cache := map[int]rune{}
	for seedIdx, char := range seed {
		cache[seedIdx-len(seed)+1] = char
	}

	var find func(idx int) rune
	find = func(idx int) rune {
		fmt.Println("find", idx)
		if _, ok := cache[idx]; !ok {
			triIdx := getTriangleIdx(idx)
			tri := idxToTri(triIdx)
			triOffset := idx - tri + 1
			newIdx := (triIdx)*2 - triOffset - length - 1 // this is wrong; need to use triidx
			cache[idx] = find(newIdx)

		}
		return cache[idx]
	}

	part2 := strings.Builder{}
	// index of the character, counting from end of the seed
	idx := start + offset - len(seed)
	// make a cache of index -> char and seed it with the seed

	for range length {
		got := find(idx)
		fmt.Println("got", string(got))
		part2.WriteRune(got)
		idx++
	}

	fmt.Println(longSeed.String()[start+offset-1 : start+offset+length-1])

	return part1, part2.String(), nil
}
