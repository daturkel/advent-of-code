package main

import (
	"cmp"
	"fmt"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	path := "test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")

	start := time.Now()
	part1, part2, err := solve(input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("part 1: %v\npart 2: %v\n%v\n", part1, part2, time.Since(start))
}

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
