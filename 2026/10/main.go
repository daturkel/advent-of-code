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
		score += g.navigate(start)
	}
	return score
}

func (g grid) get(p image.Point) rune {
	return g.g[p.Y][p.X]
}

func (g grid) navigate(s image.Point) int {
	cache := map[string]int{}
	cache[points{s}.String()] = 0
	q := []image.Point{s}
	for {
		p := q[0]
		q = q[1:]
		for _, dir := range dirs {
			try := p.Add(dir)
			_, cached := cache[points{try}.String()]
			if g.get(try) == '.' && !cached {
				cache[points{try}.String()] = cache[points{p}.String()] + 1
				q = append(q, try)
			} else if g.get(try) == 'S' {
				return int(cache[points{p}.String()] + 1)
			}
		}
	}
}

type points []image.Point

func (p points) String() string {
	sb := strings.Builder{}
	for _, point := range p {
		sb.WriteString(fmt.Sprintf("%s,", point))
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
	for i := range grids {
		part1 *= grids[i].getScorePart1()
	}
	return part1, 0, nil
}
