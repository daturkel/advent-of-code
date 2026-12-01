package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

const dialMod = 100

func main() {
	path := "test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")

	start := time.Now()
	part1, part2, err := solve(input)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("part 1: %v\npart 2: %v\n%v\n", part1, part2, time.Since(start))
}

func solve(input []string) (int, int, error) {
	dial := 50
	part1 := 0
	part2 := 0
	for _, inst := range input {
		var sign int
		amt, err := strconv.Atoi(inst[1:])
		if err != nil {
			return 0, 0, fmt.Errorf("invalid instruction: %q: %w", inst, err)
		}
		part2 += amt / dialMod
		amtLeft := amt % dialMod

		switch inst[0] {
		case 'L':
			sign = -1
			if (amtLeft >= dial) && (dial != 0) {
				part2++
			}
		case 'R':
			sign = 1
			if amtLeft >= dialMod-dial {
				part2++
			}
		default:
			return 0, 0, fmt.Errorf("invalid instruction: %q", inst)
		}

		dial = (dial + sign*amt) % dialMod
		if dial < 0 {
			dial += dialMod
		} else if dial == 0 {
			part1++
		}
	}
	return part1, part2, nil
}
