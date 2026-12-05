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

type instruction func(x int) int

var digit = regexp.MustCompile(`\[\d\]`)
var mult = regexp.MustCompile(`\[\*\d\]`)
var div = regexp.MustCompile(`\[\/\d\]`)
var replace = regexp.MustCompile(`\[\d->\d\]`)

func parse(inst string) instruction {
	var fn instruction
	switch {
	case digit.MatchString(inst):
		fn = func(x int) int {
			return x*10 + int(inst[1]-'0')
		}
	case mult.MatchString(inst):
		fn = func(x int) int {
			return x * int(inst[2]-'0')
		}
	case div.MatchString(inst):
		fn = func(x int) int {
			return x / int(inst[2]-'0')
		}
	case replace.MatchString(inst):
		fn = func(x int) int {
			y, _ := strconv.Atoi(strings.ReplaceAll(fmt.Sprint(x), string(inst[1]), string(inst[4])))
			return y
		}
	case inst == "[oct]":
		fn = func(x int) int {
			// there's maybe a better way to do this but who cares
			y, _ := strconv.Atoi(strconv.FormatInt(int64(x), 8))
			return y
		}
	case inst == "[bksp]":
		fn = func(x int) int {
			return x / 10
		}
	default:
		log.Fatalf("invalid instruction: %v", inst)
	}
	return fn
}

// all ordered combinations of insts of length n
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

func part1(instructions []instruction) int {
	values := map[int]bool{}
	for steps := 0; steps <= 3; steps++ {
		combos := getCombos(instructions, steps)
		for _, combo := range combos {
			num := 0
			for _, inst := range combo {
				num = inst(num)
			}
			values[num] = true
		}
	}

	total := 0
	for val := range values {
		total += val
	}
	return total
}

// index a cache by current number and index of the instruction we're calling next
type key struct {
	num     int
	instIdx int
}

func part2(instructions []instruction) int {
	values := map[int]bool{}
	cache := map[key]bool{}

	journeyLength := map[key]int{}
	toExplore := []key{}

	// seed the list of keys to explore
	for idx := range instructions {
		toExplore = append(toExplore, key{0, idx})
		journeyLength[key{0, idx}] = 1
	}

	for len(toExplore) > 0 {
		curKey := toExplore[0]
		toExplore = toExplore[1:]
		newNum := instructions[curKey.instIdx](curKey.num)
		// stop if we won't change the number
		if (newNum > 9999) || (newNum == curKey.num) {
			continue
		}
		cache[curKey] = true
		values[newNum] = true
		// add to our explore list any unseen keys (i.e. current num x some instruction)
		for idx := range instructions {
			if newKey := (key{newNum, idx}); (cache[key{newNum, idx}] == false) {
				toExplore = append(toExplore, newKey)
			}
		}
	}

	total := 0
	for val := range values {
		total += val
	}
	return total

}

func solve(input []string) (int, int, error) {
	instructions := []instruction{}

	for inst := range strings.FieldsSeq(input[0]) {
		instructions = append(instructions, parse(inst))
	}

	return part1(instructions), part2(instructions), nil
}
