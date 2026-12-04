//go:build ignore

package main

import (
	"fmt"
	"log"
	"math"
	"os"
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

	var top [3][2]int
	var bottom = [3][2]int{{0, math.MaxInt}, {0, math.MaxInt}, {0, math.MaxInt}}
	for id, count := range counts {
		if (count < top[2][1]) && (count > bottom[2][1]) {
			continue
		}
		if count >= top[0][1] {
			top = [3][2]int{{id, count}, top[0], top[1]}
		} else if count >= top[1][1] {
			top = [3][2]int{top[0], {id, count}, top[1]}
		} else if count >= top[2][1] {
			top[2] = [2]int{id, count}
		}

		if count <= bottom[0][1] {
			bottom = [3][2]int{{id, count}, bottom[0], bottom[1]}
		} else if count <= bottom[1][1] {
			bottom = [3][2]int{bottom[0], {id, count}, bottom[1]}
		} else if count <= bottom[2][1] {
			bottom[2] = [2]int{id, count}
		}
	}

	return top[0][0] * top[1][0] * top[2][0], bottom[0][0] * bottom[1][0] * bottom[2][0], nil
}
