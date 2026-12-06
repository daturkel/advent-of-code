// boilerplate runner
// credit to claude for the idea
package aoc

import (
	"fmt"
	"log"
	"os"
	"strings"
	"testing"
	"time"
)

type Solver[P1, P2 any] func(lines []string) (P1, P2, error)

func ReadInput(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
}

func Run[P1, P2 any](solve Solver[P1, P2]) {
	path := "test.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	input := ReadInput(path)

	start := time.Now()
	part1, part2, err := solve(input)
	elapsed := time.Since(start)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("part 1: %v\npart 2: %v\n%v\n", part1, part2, elapsed)
}

type Example[P1, P2 comparable] struct {
	File  string
	Part1 P1
	Part2 P2
}

func TestExamples[P1, P2 comparable](t *testing.T, solve Solver[P1, P2], examples []Example[P1, P2]) {
	for _, tc := range examples {
		t.Run(tc.File, func(t *testing.T) {
			input := ReadInput(tc.File)
			p1, p2, err := solve(input)
			if err != nil || p1 != tc.Part1 || p2 != tc.Part2 {
				t.Errorf("%s: got %v, %v, %v; want %v, %v",
					tc.File, p1, p2, err, tc.Part1, tc.Part2)
			}
		})
	}
}
