package main

import "aoc2026/aoc"

const numLetters = 6

var charToNum = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() { aoc.Run(solve) }

func solve(input []string) (int, int, error) {
	inputLine := input[0]
	var part1 int
	var pos int // start at red
	var newPos int
	var counts = [numLetters]int{} // track how many moves we have to each pos

	for _, r := range inputLine {
		newPos = charToNum[r]
		counts[newPos] += 1 // we'll need this for part 2
		part1 += distance(pos, newPos)
		pos = newPos
	}

	var part2 int
	pos = 0    // start at red again
	newPos = 0 // target red as first move

	for range len(inputLine) {
		// find longest next move based on remaining move inventory
		for {
			if counts[newPos] > 0 {
				counts[newPos]--
				break
			}
			// if we don't have any newPos moves left, shift nextPos backwards by 1 and try again
			newPos = (newPos + numLetters - 1) % numLetters
		}
		part2 += distance(pos, newPos)
		pos = newPos
	}
	return part1, part2, nil
}

// avoid negatives *and* handle dist(x,x) = 6, not 0
func distance(pos, newPos int) int {
	if newPos <= pos {
		newPos += numLetters
	}
	return newPos - pos
}
