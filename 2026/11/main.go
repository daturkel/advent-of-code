package main

import (
	"aoc2026/aoc"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

type instruction struct {
	op   func(int) int
	inv  func(int) int
	cond func(int) bool
}

func parseInst(toks []string) instruction {
	inst := instruction{}
	if len(toks) == 9 {
		cmp, _ := strconv.Atoi(toks[8])
		if toks[7] == ">" {
			inst.cond = func(x int) bool { return x > cmp }
		} else {
			inst.cond = func(x int) bool { return x < cmp }
		}
	} else {
		inst.cond = func(x int) bool { return true }
	}
	// acc = acc + x
	if toks[2] == "acc" {
		x, _ := strconv.Atoi(toks[4])
		inst.op = func(acc int) int { return acc + x }
		inst.inv = func(out int) int { return out - x }
	} else {
		// acc = x - acc
		x, _ := strconv.Atoi(toks[2])
		inst.op = func(acc int) int { return x - acc }
		inst.inv = inst.op
	}
	return inst
}

func solve(input []string) (int, int, error) {
	acc := 2026
	insts := []instruction{}
	for _, line := range input {
		toks := strings.Fields(line)
		inst := parseInst(toks)
		if inst.cond(acc) {
			acc = inst.op(acc)
		}
		insts = append(insts, inst)
	}
	part1 := acc

	slices.Reverse(insts)
	toTry := []int{2026}
	toTryNext := []int{}
	for _, inst := range insts {
		slices.Sort(toTry)
		fmt.Println(toTry)
		fmt.Println(len(toTry), toTry[len(toTry)-1]-toTry[0])
		for len(toTry) > 0 {
			out := toTry[0]
			toTry = toTry[1:]
			in := inst.inv(out)
			// if the current acc would fail the condition, then it passes through, so keep it
			if !inst.cond(out) {
				toTryNext = append(toTryNext, out)
			}
			// if the inverse of the current acc would pass the condition, then add it
			if inst.cond(in) {
				toTryNext = append(toTryNext, in)
			}
		}

		toTry = slices.Clone(toTryNext)
		toTryNext = []int{}

	}

	return part1, len(toTry), nil
}
