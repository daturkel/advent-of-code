package main

import (
	"aoc2026/aoc"
	"fmt"
	"image"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

type instruction struct {
	call    func() image.Point
	invertA func() image.Point
	invertB func() image.Point
	deps    []string
}

func solve(input []string) (string, string, error) {
	locations := map[string]image.Point{}
	instructions := map[string]instruction{}

	// recursive closure for resolving location
	var find func(s string) image.Point
	find = func(s string) image.Point {
		// if we know it, done
		if loc, ok := locations[s]; ok {
			fmt.Println("know", s)
			return loc
		} else if inst, ok := instructions[s]; ok {
			// get the instruction, recurse on the dependencies, execute instruction
			for _, dep := range inst.deps {
				if _, ok := locations[dep]; !ok {
					fmt.Println("find dep", s)
					locations[dep] = find(dep)
				}
			}
			fmt.Println("find", s)
			res := inst.call()
			locations[s] = res
			return res
		}
		// unhandled case: we need to reverse direction
		return image.Point{}
	}

	for _, line := range input {
		toks := strings.Fields(line)
		sName := toks[0]
		switch toks[2] {
		case "at":
			xStr, yStr, _ := strings.Cut(toks[3], ",")
			x, _ := strconv.Atoi(xStr)
			y, _ := strconv.Atoi(yStr)
			locations[toks[0]] = image.Point{x, y}
		case "between":
			inst := instruction{
				func() image.Point {
					aName := toks[3]
					bName := toks[5]
					a := locations[aName]
					b := locations[bName]
					return image.Point{(a.X + b.X) / 2, (a.Y + b.Y) / 2}
				},
				// given s and b, find a
				func() image.Point {
					bName := toks[5]
					b := locations[bName]
					s := locations[sName]
					delta := s.Sub(b)
					return s.Add(delta)
				},
				// given s and a, find b
				func() image.Point {
					aName := toks[3]
					a := locations[aName]
					s := locations[sName]
					delta := s.Sub(a)
					return s.Add(delta)
				},
				[]string{toks[3], toks[5]},
			}
			instructions[toks[0]] = inst
		default:
			base := toks[4]
			dxStr, dyStr, _ := strings.Cut(toks[2], ",")
			dx, _ := strconv.Atoi(dxStr[1:])
			dy, _ := strconv.Atoi(dyStr[1:])
			delta := image.Point{}
			if dxStr[0] == '+' {
				delta.X = dx
			} else {
				delta.X = -dx
			}
			if dyStr[0] == '+' {
				delta.Y = dy
			} else {
				delta.Y = -dy
			}
			inst := instruction{
				func() image.Point {
					return locations[base].Add(delta)
				},
				// s, find base
				func() image.Point {
					return locations[sName].Sub(delta)
				},
				// there is no b, so this is moot
				func() image.Point {
					return image.Point{}
				},
				[]string{base},
			}
			instructions[toks[0]] = inst
		}
	}

	shovelLoc := find("SHOVEL")
	fmt.Println(shovelLoc)
	var xLoc image.Point
	fmt.Println()
	fmt.Println()
	if _, ok := instructions["X"]; ok {
		xLoc = find("X")
	}

	return fmt.Sprintf("%v,%v", shovelLoc.X, shovelLoc.Y), fmt.Sprintf("%v,%v", xLoc.X, xLoc.Y), nil
}
