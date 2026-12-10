package main

import (
	"aoc2026/aoc"
	"fmt"
	"image"
	"strings"
)

func main() { aoc.Run(solve) }

var dirs = [4]image.Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}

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

func (g grid) getScorePart1() int {
	score := 0
	for _, start := range g.starts {
		score += g.navigate(points{start})
	}
	return score
}

func (g grid) add(b points, d image.Point) (points, bool) {
	out := make(points, len(b))
	moved := false
	for i := range b {
		try := b[i].Add(d)
		c := g.g[try.Y][try.X]
		if c != '#' {
			out[i] = try
			moved = true
		} else {
			out[i] = b[i]
		}
	}
	return out, moved
}

func (g grid) getScorePart2() int {
	return g.navigate(g.starts)
}

func (g grid) navigate(s points) int {
	cache := map[string]int{}
	cache[s.String()] = 0
	q := []points{s}
	for {
		p := q[0]
		q = q[1:]
		for _, dir := range dirs {
			try, moved := g.add(p, dir)
			if !moved {
				continue
			}
			_, cached := cache[try.String()]
			if g.isEnd(try) {
				return cache[p.String()] + 1
			}
			if !cached {
				cache[try.String()] = cache[p.String()] + 1
				q = append(q, try)
			}
		}
	}
}

func (g grid) isEnd(p points) bool {
	for i := range p {
		if g.g[p[i].Y][p[i].X] != 'S' {
			return false
		}
	}
	return true
}

type points []image.Point

func (p points) String() string {
	sb := strings.Builder{}
	for _, point := range p {
		fmt.Fprintf(&sb, "%s,", point)
	}
	return sb.String()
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
	part2 := 1
	for i := range grids {
		part1 *= grids[i].getScorePart1()
		part2 *= grids[i].getScorePart2()
	}
	return part1, part2, nil
}
