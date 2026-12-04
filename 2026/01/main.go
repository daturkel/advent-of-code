package main

import (
	"aoc2026/aoc"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

func main() { aoc.Run(solve) }

func solve(input []string) (int, int, error) {
	counts := make(map[int]int)

	for _, line := range input {
		id, err := strconv.Atoi(line)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid id %q: %w", line, err)
		}
		counts[id]++
	}

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int { return cmp.Compare(counts[b], counts[a]) })

	numIds := len(ids)

	return ids[0] * ids[1] * ids[2], ids[numIds-1] * ids[numIds-2] * ids[numIds-3], nil
}
