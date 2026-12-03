package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type Point struct {
	x int
	y int
}

type Grid map[Point]bool

func newGrid(input []string) Grid {
	grid := Grid{}
	for y, line := range input {
		for x, c := range line {
			if c == '#' {
				grid[Point{x, y}] = true
			}
		}
	}
	return grid
}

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
	part1 := 0
	part2 := 0

	grid := newGrid(input)

	for a := range grid {
		for b := range grid {
			dx := b.x - a.x
			dy := b.y - a.y

			if (dy < 0) || (dx <= 0) {
				continue
			}

			// aligned square
			// a = northwest, b = northeast, c = southeast, d = southwest
			c := (Point{b.x - dy, b.y + dx})
			d := (Point{b.x - dy - dx, b.y + dx - dy})
			if grid[c] && grid[d] {
				if dy == 0 {
					part1++
				}
				part2++
				continue
			}
		}
	}

	return part1, part2, nil
}
