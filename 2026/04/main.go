package main

import (
	"aoc2026/aoc"
	"strings"
)

func main() { aoc.Run(solve) }

const numLetters = 6

// count number of distinct characters in s
func distinctChars(s string) int {
	counter := map[rune]bool{}
	for _, c := range s {
		if c == '?' {
			continue
		}
		counter[c] = true
		// short circuit if we have every character already
		if len(counter) == numLetters {
			return numLetters
		}
	}
	return len(counter)
}

// see if line can be solved with any pattern of length n
func canSolveInN(line string, n int) bool {
	// for each position in the pattern
	for i := range n {
		mustBe := byte('?')
		// check every nth character of the string
		// if there is more than one non-? character, then it can't be solved
		for j := i; j < len(line); j += n {
			testChar := line[j]
			if testChar == '?' {
				continue
			}
			if mustBe == '?' {
				mustBe = testChar
			} else if mustBe != testChar {
				return false
			}
		}
	}
	return true
}

func getMinPatternLen(line string) int {
	patternLen := distinctChars(line)

	// any line with only ?s can be solved with a single arbitrary character
	if patternLen == 0 {
		return 1
	}

	// find smallest n such that line can be solved with pattern of length n
	for patternLen < len(line) {
		if canSolveInN(line, patternLen) {
			break
		}
		patternLen++
	}
	return patternLen
}

func solve(input []string) (int, int, error) {
	part1 := 0
	for _, line := range input {
		part1 += getMinPatternLen(line)
	}

	part2 := getMinPatternLen(strings.Join(input, ""))

	return part1, part2, nil
}
