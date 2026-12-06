package main

import (
	"aoc2026/aoc"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

type edgeMap map[int]map[int]bool

func (e edgeMap) addEdge(a, b int) {
	if e[a] == nil {
		e[a] = map[int]bool{}
	}
	if e[b] == nil {
		e[b] = map[int]bool{}
	}
	e[a][b] = true
	e[b][a] = true
}

func solve(input []string) (int, string, error) {
	graph := edgeMap{}

	// parse input into map of maps
	for _, line := range input {
		aString, edges, _ := strings.Cut(line, "-")
		a, _ := strconv.Atoi(aString)
		for bString := range strings.SplitSeq(edges, ",") {
			b, _ := strconv.Atoi(bString)
			graph.addEdge(a, b)
		}
	}

	// find a corner
	var corner int
	for node, edges := range graph {
		if len(edges) == 2 {
			corner = node
			break
		}
	}

	// initialize a grid
	length := int(math.Sqrt(float64(len(graph))))
	center := length / 2
	grid := make([][]int, length)
	for i := range grid {
		grid[i] = make([]int, length)
	}

	// top row
	used := map[int]bool{}
	grid[0][0] = corner
	current := corner
	last := 0
	for x := 1; x < length; x++ {
		used[current] = true
		next := 0
		for edge := range graph[current] {
			if (len(graph[edge]) < 4) && (edge != last) {
				next = edge
				break
			}
		}
		grid[0][x] = next
		current, last = next, current
	}

	part1 := 0

	// differentiate test from real input
	var target int
	if length == 3 {
		target = 12
	} else {
		target = 2026
	}

	// subsequent rows
	tx, ty := 0, 0 // coords of target
	for y := 1; y < length; y++ {
		for x := range length {
			current := -1
			if x == 0 {
				for edge := range graph[grid[y-1][0]] {
					if used[edge] == false {
						current = edge
						break
					}
				}
			} else {
				last := grid[y][x-1]
				for edge := range graph[last] {
					if (used[edge] == false) && (graph[grid[y-1][x]][edge] == true) {
						current = edge
						break
					}
				}
			}
			grid[y][x] = current
			used[current] = true
			if (y == center) && (x == center) {
				part1 = current
			}
			if current == target {
				tx = x
				ty = y
				fmt.Println(tx, ty)
			}
		}
	}

	return part1, "", nil
}
