package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed test_input.txt
var input string

func part1(input string) int {
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		_ = line
	}
	return 0
}

// func part2(input string) int {
// 	return 0
// }

func main() {
	fmt.Printf("part 1: %d\n", part1(input))
	// fmt.Printf("part 2: %d\n", part2(input))
}
