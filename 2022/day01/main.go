package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"

	"github.com/nikklassen/advent-of-code/shared/utils"
	"github.com/nikklassen/advent-of-code/shared/utils/aocslices"

	"golang.org/x/exp/slices"
)

//go:embed input.txt
var input string

func computeSumsAsc(input string) []int {
	var sums []int
	var sum int
	for line := range strings.Lines(input) {
		if line == "" {
			sums = append(sums, sum)
			sum = 0
			continue
		}
		sum += utils.Must(strconv.Atoi(line))
	}
	slices.Sort(sums)
	return sums
}

func part1(input string) int {
	sums := computeSumsAsc(input)
	return sums[len(sums)-1]
}

func part2(input string) int {
	sums := computeSumsAsc(input)

	return aocslices.Sum(sums[len(sums)-3:])
}

func main() {
	fmt.Printf("part 1: %d\n", part1(input))
	fmt.Printf("part 2: %d\n", part2(input))
}
