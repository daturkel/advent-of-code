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
	fmt.Println("part 1: ", part1(input), time.Since(start))

	start = time.Now()
	fmt.Println("part 2: ", part2(input), time.Since(start))
}

func part1(input []string) int {
	return 0
}

func part2(input []string) int {
	return 0
}
