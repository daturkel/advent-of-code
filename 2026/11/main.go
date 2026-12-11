package main

import (
	"aoc2026/aoc"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

func solve(input []string) (int, int, error) {
	acc := 2026
	for _, line := range input {
		toks := strings.Fields(line)
		// check condition
		if len(toks) == 9 {
			cmp, _ := strconv.Atoi(toks[8])
			if toks[7] == ">" && acc <= cmp {
				continue
			} else if toks[7] == "<" && acc >= cmp {
				continue
			}
		}
		// acc = acc + x
		if toks[2] == "acc" {
			x, _ := strconv.Atoi(toks[4])
			acc += x
		} else {
			// acc = x - acc
			x, _ := strconv.Atoi(toks[2])
			acc = x - acc
		}
	}
	return acc, 0, nil
}
