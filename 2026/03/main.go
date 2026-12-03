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

	for n := range grid {
		for s := range grid {
			dx := s.x - n.x
			dy := s.y - n.y

			if dy <= 0 {
				continue
			}

			// aligned square
			if (dx == dy) &&
				(dx > 0) &&
				grid[Point{s.x, n.y}] &&
				grid[Point{n.x, s.y}] {
				part1++
				part2++
				continue
			}

			// diagonal square
			// eliminate
			// if (dx+dy)%2 != 0 {
			// 	continue
			// }
			cx := (float32(n.x) + float32(s.x)) / 2
			cy := (float32(n.y) + float32(s.y)) / 2
			e := Point{s.x - d, n.y}
			w := Point{n.x, s.y}
			if !(dx == 0 && dy == 0) &&
				grid[e] &&
				grid[w] {
				part2++
				fmt.Println(n, e, w, s)
			}
		}
	}

	return part1, part2, nil
}
