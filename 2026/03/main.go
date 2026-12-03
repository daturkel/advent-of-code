package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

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
	yMax := len(input)
	xMax := len(input[0])
	part1 := 0
	part2 := 0

	topLefts := make([][2]int, 0, max(xMax, yMax))
	bottomRights := make([][2]int, 0, max(xMax, yMax))

	for y, line := range input {
		for x := range line {
			if input[y][x] != '#' {
				continue
			}
			if (x != xMax) && (y != yMax) {
				topLefts = append(topLefts, [2]int{x, y})
			}
			if (x != 0) && (y != 0) {
				bottomRights = append(bottomRights, [2]int{x, y})
			}
		}
	}

	for _, tl := range topLefts {
		for _, br := range bottomRights {
			dx := br[0] - tl[0]
			dy := br[1] - tl[1]

			// trad square
			if (dx == dy) &&
				(dx > 0) &&
				(input[tl[1]][br[0]] == '#') &&
				(input[br[1]][tl[0]] == '#') {
				part1++
				part2++
			}

			// diagonal square
			trx, try := br[0], tl[1]
			blx, bly := tl[0], br[1]
			if !(dx == 0 && dy == 0) &&
				(input[try][trx] == '#') &&
				(input[bly][blx] == '#') {
				part2++
				fmt.Println(tl, trx, try, blx, bly, br)
			}
		}
	}

	return part1, part2, nil
}
