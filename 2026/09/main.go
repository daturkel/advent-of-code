package main

import (
	"aoc2026/aoc"
	"slices"
)

func main() { aoc.Run(solve) }

type edge int

const (
	cant edge = iota
	can
	must
)

// north, east, south, west
type edges [4]edge

func getCharCost(char rune, x, y int) int {
	cost := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}[char]
	pF := y + 1
	pF += 1000 * x
	return cost * pF
}

type grid struct {
	g      [][]rune
	width  int
	height int
}

func newGrid(input []string) grid {
	g := make([][]rune, len(input))
	for i, line := range input {
		g[i] = []rune(line)
	}
	return grid{g, len(g[0]), len(g)}
}

func (g grid) get(x, y int) rune {
	if x >= 0 && x < g.width && y >= 0 && y < g.height {
		return g.g[y][x]
	}
	return 0
}

func (g grid) set(x, y int, c rune) {
	g.g[y][x] = c
}

// vectors for n,e,s,w
var vectors [4][2]int = [4][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

// in n,e,s,w order, which runes require a connection?
var eligible [4][]rune = [4][]rune{{'|', 'F', '7'}, {'-', '7', 'J'}, {'|', 'J', 'L'}, {'-', 'F', 'L'}}

// relative to x,y, do north, east, south, and west support, forbid, or require a connection?
func (g grid) check(x, y int) edges {
	e := edges{}
	for i := range 4 {
		tx, ty := x+vectors[i][0], y+vectors[i][1]
		char := g.get(tx, ty)
		if slices.Contains(eligible[i], char) {
			e[i] = must
		} else if char == '.' {
			e[i] = can
		}
	}

	counts := map[edge]int{}
	for _, edge := range e {
		counts[edge]++
	}
	// if there's two cants, upgrade all cans to musts
	if counts[cant] == 2 {
		for i := range e {
			if e[i] == can {
				e[i] = must
			}
		}
	} else if counts[must] == 2 {
		// if there's two musts, downgrade all cans to cants
		for i := range e {
			if e[i] == can {
				e[i] = cant
			}
		}
	}
	return e
}

func (g grid) getCost() int {
	cost := 0
	for y := range g.height {
		for x := range g.width {
			cost += getCharCost(g.get(x, y), x, y)
		}
	}
	return cost
}

func solve(input []string) (int, int, error) {
	g := newGrid(input)
	for {
		n := 0
		for y := range g.height {
			for x := range g.width {
				if g.get(x, y) == '.' {
					switch g.check(x, y) {
					case edges{cant, must, cant, must}:
						g.set(x, y, '-')
						n += 1
					case edges{must, cant, must, cant}:
						g.set(x, y, '|')
						n += 1
					case edges{must, must, cant, cant}:
						g.set(x, y, 'L')
						n += 1
					case edges{must, cant, cant, must}:
						g.set(x, y, 'J')
						n += 1
					case edges{cant, must, must, cant}:
						g.set(x, y, 'F')
						n += 1
					case edges{cant, cant, must, must}:
						g.set(x, y, '7')
						n += 1
					}
				}
			}
		}
		// if we didn't add anything, stop
		if n == 0 {
			break
		}
	}
	return g.getCost(), 0, nil
}
