package main

import (
	"aoc2026/aoc"
	"image"
)

func main() { aoc.Run(solve) }

const offset = 100

type grid struct {
	g      [][]rune
	starts []image.Point
}

func newGrid(input []string) grid {
	g := make([][]rune, len(input))
	for i := range g {
		g[i] = []rune(input[i])
	}
	starts := []image.Point{}
	for x, char := range g[1] {
		if char == '@' {
			starts = append(starts, image.Point{x, 1})
		}
	}
	return grid{g, starts}
}

func (g grid) getScore() int {
	score := 0
	for _, start := range g.starts {
		score += g.navigate(start)
	}
	return score
}

func (g grid) get(p image.Point) rune {
	return g.g[p.Y][p.X]
}

func (g grid) set(p image.Point, c rune) {
	g.g[p.Y][p.X] = c
}

var dirs = [4]image.Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

func (g grid) navigate(s image.Point) int {
	q := []image.Point{s}
	g.set(s, offset)
	for {
		p := q[0]
		q = q[1:]
		for _, dir := range dirs {
			try := p.Add(dir)
			if g.get(try) == '.' {
				g.set(try, g.get(p)+1)
				q = append(q, try)
			} else if g.get(try) == 'S' {
				return int(g.get(p)+1) - offset
			}
		}
	}
}

func solve(input []string) (int, int, error) {
	grids := []grid{}
	yStart := 0
	input = append(input, "")
	for y := range input {
		if input[y] == "" {
			grids = append(grids, newGrid(input[yStart:y]))
			yStart = y + 1
		}
	}
	part1 := 1
	for i := range grids {
		part1 *= grids[i].getScore()
	}
	return part1, 0, nil
}
