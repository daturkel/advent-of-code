package main

import (
	"aoc2026/aoc"
	"fmt"
	"image"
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

func transform(points [3]image.Point, length, rotations int, flip bool) [3]image.Point {
	if flip {
		for i := range points {
			points[i] = image.Point{points[i].Y, points[i].X}
		}
	}
	for range rotations {
		for i := range points {
			points[i] = image.Point{length - points[i].Y - 1, points[i].X}
		}
	}
	return points
}

// sees if points can be shifted to be desired
func getShift(points [3]image.Point, desired [3]image.Point) (image.Point, error) {
	a, b, c := points[0], points[1], points[2]
	da, db, dc := desired[0], desired[1], desired[2]
	shift := da.Sub(a)
	if (b.Add(shift) == db) && (c.Add(shift) == dc) {
		return shift, nil
	}
	return image.Point{}, fmt.Errorf("%v, %v, %v not similar to %v, %v, %v", a, b, c, da, db, dc)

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

	// initialize a grid
	length := int(math.Sqrt(float64(len(graph))))
	center := length / 2
	grid := make([][]int, length)
	for i := range grid {
		grid[i] = make([]int, length)
	}
	idCoords := [3]image.Point{}

	// find a corner to start from
	var corner int
	for node, edges := range graph {
		if len(edges) == 2 {
			corner = node
			break
		}
	}

	// differentiate test from real input
	var target int
	var desiredPoints [3]image.Point
	if length == 3 {
		target = 7
		desiredPoints = [3]image.Point{{11, 20}, {10, 22}, {12, 20}}
	} else {
		target = 2026
		desiredPoints = [3]image.Point{{47, 30}, {29, 59}, {56, 35}}
	}
	t := image.Point{} // will hold target coords
	part1 := 0
	used := map[int]bool{}
	record := func(x, y, value int) {
		grid[y][x] = value
		used[value] = true

		// bookkeeping
		if value == target {
			t = image.Point{x, y}
		}
		if (value < 4) && (value > 0) {
			idCoords[value-1] = image.Point{x, y}
		}

		if (y == center) && (x == center) {
			part1 = value
		}
	}

	for y := range length {
		for x := range length {
			var current int
			switch {
			case x == 0 && y == 0:
				current = corner
			case y == 0:
				for edge := range graph[grid[0][x-1]] {
					// find next top node; it must unused and not have 4 edges
					if (len(graph[edge]) < 4) && !used[edge] {
						current = edge
						break
					}
				}
			case x == 0:
				// if we're on the left side, find the unused edge of the node above
				for edge := range graph[grid[y-1][x]] {
					if !used[edge] {
						current = edge
						break
					}
				}
			default:
				for edge := range graph[grid[y][x-1]] {
					if !used[edge] && graph[grid[y-1][x]][edge] {
						current = edge
						break
					}
				}
			}
			record(x, y, current)
		}
	}

	finalRotation := 0
	finalFlip := false
	finalShift := image.Point{}
breakpoint:
	for r := range 4 {
		for _, f := range [2]bool{false, true} {
			newPoints := transform(idCoords, length, r, f)
			shift, err := getShift(newPoints, desiredPoints)
			if err == nil {
				finalShift = shift
				finalRotation = r
				finalFlip = f
				break breakpoint
			}
		}
	}

	t = transform([3]image.Point{t, {}, {}}, length, finalRotation, finalFlip)[0]
	t = t.Add(finalShift)

	return part1, fmt.Sprintf("%v,%v", t.X, t.Y), nil
}
