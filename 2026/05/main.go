package main

import (
	"aoc2026/aoc"
	"fmt"
	"log"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

type instruction struct {
	call func(x int) int
	name string
}

var digit = regexp.MustCompile(`\[\d\]`)
var mult = regexp.MustCompile(`\[\*\d\]`)
var div = regexp.MustCompile(`\[\/\d\]`)
var replace = regexp.MustCompile(`\[\d->\d\]`)

func parse(inst string) instruction {
	var fn instruction
	switch {
	case digit.MatchString(inst):
		fn = instruction{func(x int) int {
			return x*10 + int(inst[1]-'0')
		}, inst}
	case mult.MatchString(inst):
		fn = instruction{func(x int) int {
			return x * int(inst[2]-'0')
		}, inst}
	case div.MatchString(inst):
		fn = instruction{func(x int) int {
			return x / int(inst[2]-'0')
		}, inst}
	case replace.MatchString(inst):
		fn = instruction{func(x int) int {
			y, _ := strconv.Atoi(strings.ReplaceAll(fmt.Sprint(x), string(inst[1]), string(inst[4])))
			return y
		}, inst}
	case inst == "[oct]":
		fn = instruction{func(x int) int {
			y, _ := strconv.Atoi(strconv.FormatInt(int64(x), 8))
			return y
		}, inst}
	case inst == "[bksp]":
		fn = instruction{func(x int) int {
			return x / 10
		}, inst}
	default:
		log.Fatalf("invalid instruction: %v", inst)
	}
	return fn
}

func getCombos(insts []instruction, n int) [][]instruction {
	if n == 0 {
		return [][]instruction{{}}
	}
	combos := [][]instruction{}
	for _, prefix := range getCombos(insts, n-1) {
		for _, inst := range insts {
			subList := append(slices.Clone(prefix), inst)
			combos = append(combos, subList)
		}
	}
	return combos
}

func solve(input []string) (int, int, error) {
	instructions := []instruction{}

	for inst := range strings.FieldsSeq(input[0]) {
		instructions = append(instructions, parse(inst))
	}

	values := map[int]bool{}
	for steps := 0; steps <= 3; steps++ {
		combos := getCombos(instructions, steps)
		for _, combo := range combos {
			num := 0
			for _, inst := range combo {
				num = inst.call(num)
			}
			values[num] = true
		}
	}

	part1 := 0
	for val := range values {
		part1 += val
	}

	return part1, 0, nil
}
