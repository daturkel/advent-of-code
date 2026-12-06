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
	ba := b.Sub(a)
	dbda := db.Sub(da)
	shift1 := dbda.Sub(ba)
	ca := c.Sub(a)
	dcda := dc.Sub(da)
	shift2 := dcda.Sub(ca)
	cb := c.Sub(b)
	dcdb := dc.Sub(db)
	shift3 := dcdb.Sub(cb)
	if (shift1 == shift2) && (shift1 == shift3) {
		return da.Sub(a), nil
	}
	return image.Point{}, fmt.Errorf("%v != %v", shift1, shift2)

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
	idCoords := [3]image.Point{}
	for i := range idCoords {
		idCoords[i] = image.Point{0, 0}
	}

	// differentiate test from real input
	var target int
	t := image.Point{}
	var desiredPoints [3]image.Point
	if length == 3 {
		target = 7
		desiredPoints = [3]image.Point{{11, 20}, {10, 22}, {12, 20}}
	} else {
		target = 2026
		desiredPoints = [3]image.Point{{47, 30}, {29, 59}, {56, 35}}
	}

	// top row
	used := map[int]bool{}
	grid[0][0] = corner
	last := 0
	current := corner
	next := 0
	for x := range length {
		for edge := range graph[current] {
			if (len(graph[edge]) < 4) && (edge != last) {
				next = edge
				break
			}
		}
		used[current] = true
		grid[0][x] = current

		if current == target {
			t = image.Point{x, 0}
		}
		if (current < 4) && (current > 0) {
			idCoords[current-1] = image.Point{x, 0}
		}
		current, last = next, current
	}

	part1 := 0

	// subsequent rows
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
				t = image.Point{x, y}
			}
			if (current < 4) && (current > 0) {
				idCoords[current-1] = image.Point{x, y}
			}
		}
	}

	finalShift := image.Point{}
	finalRotation := 0
	finalFlip := false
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
