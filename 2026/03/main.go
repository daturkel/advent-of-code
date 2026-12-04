package main

import "aoc2026/aoc"

type Point struct {
	x int
	y int
}

func main() { aoc.Run(solve) }

func solve(input []string) (int, int, error) {
	part1 := 0
	part2 := 0

	grid := map[Point]bool{}
	for y, line := range input {
		for x, c := range line {
			if c == '#' {
				grid[Point{x, y}] = true
			}
		}
	}

	for a := range grid {
		for b := range grid {
			dx := b.x - a.x
			dy := b.y - a.y

			// ensure that a is top-left/top and b is right/top-right so each
			// square is counted only once
			if (dy < 0) || (dx <= 0) {
				continue
			}

			// a = northwest, b = northeast, c = southeast, d = southwest
			c := (Point{b.x - dy, b.y + dx})
			d := (Point{c.x - dx, c.y - dy})
			if grid[c] && grid[d] {
				// dy == 0 -> grid-aligned square
				if dy == 0 {
					part1++
				}
				part2++
			}
		}
	}

	return part1, part2, nil
}
