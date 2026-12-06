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

type point struct {
	x int
	y int
}

func (a point) sub(b point) point {
	return point{a.x - b.x, a.y - b.y}
}

func (a point) div(b point) (int, error) {
	if a == b {
		return 1, nil
	}
	if (b.x != 0) && (b.y != 0) && (a.x%b.x == 0) && (a.y%b.y == 0) && (a.x/b.x == a.y/b.y) {
		return a.x / b.x, nil
	}
	return 0, fmt.Errorf("cannot divide %v by %v", a, b)
}

func transform(points [3]point, length, rotations int, flip bool) [3]point {
	if flip {
		for i := range points {
			points[i] = point{points[i].y, points[i].x}
		}
	}
	for range rotations {
		for i := range points {
			points[i] = point{length - points[i].y - 1, points[i].x}
		}
	}
	return points
}

// tries to scale and shift points to match desired
// returns scale amount and shift amount
func scaleAndShift(points [3]point, desired [3]point) (int, point, error) {
	a, b, c := points[0], points[1], points[2]
	da, db, dc := desired[0], desired[1], desired[2]
	ba := b.sub(a)
	dba := db.sub(da)
	scaleBA, err := dba.div(ba)
	if err != nil {
		return 0, point{}, err
	}
	if scaleBA <= 0 {
		return 0, point{}, fmt.Errorf("invalid scale 0")
	}
	ca := c.sub(a)
	dca := dc.sub(da)
	scaleCA, err := dca.div(ca)
	if err != nil {
		return 0, point{}, err
	}
	if scaleCA != scaleBA {
		return 0, point{}, fmt.Errorf("scaleCA %v doesn't match scaleBA %v", scaleCA, scaleBA)
	}
	cb := c.sub(b)
	dcb := dc.sub(db)
	scaleCB, err := dcb.div(cb)
	if err != nil {
		return 0, point{}, err
	}
	if scaleCB != scaleBA {
		return 0, point{}, fmt.Errorf("scaleCB %v doesn't match scaleBA %v", scaleCB, scaleBA)
	}

	shift := point{da.x - a.x*scaleBA, da.y - a.y*scaleBA}

	return scaleBA, shift, nil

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
	tx, ty := 0, 0 // coords of target
	idCoords := [3]point{}
	for i := range idCoords {
		idCoords[i] = point{0, 0}
	}

	// differentiate test from real input
	var target int
	var desiredPoints [3]point
	if length == 3 {
		target = 7
		desiredPoints = [3]point{{11, 20}, {10, 22}, {12, 20}}
	} else {
		target = 2026
		desiredPoints = [3]point{{47, 30}, {29, 59}, {56, 35}}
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
			tx = x
			ty = 0
		}
		if (current < 4) && (current > 0) {
			idCoords[current-1] = point{x, 0}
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
				tx = x
				ty = y
			}
			if (current < 4) && (current > 0) {
				idCoords[current-1] = point{x, y}
			}
		}
	}

	finalScale := 0
	finalShift := point{}
	finalRotation := 0
	finalFlip := false
breakpoint:
	for r := range 4 {
		for _, f := range [2]bool{false, true} {
			newPoints := transform(idCoords, length, r, f)
			scale, shift, err := scaleAndShift(newPoints, desiredPoints)
			if err == nil {
				finalScale = scale
				finalShift = shift
				finalRotation = r
				finalFlip = f
				fmt.Println(finalScale)
				break breakpoint
			}
		}
	}

	newTarget := transform([3]point{{tx, ty}, {}, {}}, length, finalRotation, finalFlip)[0]
	newTX := newTarget.x*finalScale + finalShift.x
	newTY := newTarget.y*finalScale + finalShift.y

	return part1, fmt.Sprintf("%v,%v", newTX, newTY), nil
}
