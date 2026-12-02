package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

const numLetters = 6

var charToNum = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func main() {
	path := "test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	input := strings.TrimRight(string(raw), "\n")

	start := time.Now()
	part1, part2 := solve(input)
	fmt.Printf("part 1: %v\npart 2: %v\n%v\n", part1, part2, time.Since(start))
}

func solve(input string) (int, int) {
	var part1 int
	var pos int // start at red
	var newPos int
	var counts = [numLetters]int{} // track how many moves we have to each pos

	for _, r := range input {
		newPos = charToNum[r]
		counts[newPos] += 1 // we'll need this for part 2
		part1 += distance(pos, newPos)
		pos = newPos
	}

	var part2 int
	pos = 0    // start at red again
	newPos = 0 // target red as first move

	for range len(input) {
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
	return part1, part2
}

// avoid negatives *and* handle dist(x,x) = 6, not 0
func distance(pos, newPos int) int {
	if newPos <= pos {
		newPos += numLetters
	}
	return newPos - pos
}
