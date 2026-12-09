package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/nikklassen/advent-of-code/shared/utils/aocstrings"
)

//go:embed input.txt
var input string

type span struct {
	start, end int
}

var cache = map[int]span{}

type inputFields struct {
	seed   []byte
	start  int
	length int
}

func parseInputFields(input string) inputFields {
	lines := slices.Collect(strings.Lines(input))
	return inputFields{
		seed:   []byte(strings.Fields(lines[0])[1]),
		start:  aocstrings.MustAtoi(strings.Fields(lines[1])[2]),
		length: aocstrings.MustAtoi(strings.Fields(lines[2])[2]),
	}
}

func findUpper(seedLen, x int) (int, int) {
	if x <= seedLen {
		return 0, seedLen
	}
	for num, s := range cache {
		if x >= s.start && x <= s.end {
			return num, s.end
		}
	}

	j := 1
	for ; j*(j+1)/2+seedLen < x; j++ {
	}

	end := j*(j+1)/2 + seedLen
	start := (j-1)*j/2 + 1 + seedLen
	cache[j] = span{
		start: start,
		end:   end,
	}
	return j, end
}

func findPrevious(seedLen, x int) int {
	num, limit := findUpper(seedLen, x)
	return num + (limit - x)
}

func solve(input string, offset int) string {
	fields := parseInputFields(input)
	password := make([]byte, 0, fields.length)
	for i := range fields.length {
		p := fields.start + offset + i
		for p > len(fields.seed) {
			p = findPrevious(len(fields.seed), p)
		}
		password = append(password, fields.seed[p-1])
	}
	return string(password)
}

func part1(input string) string {
	return solve(input, 0)
}

func part2(input string) string {
	return solve(input, 100000000000000)
}

func main() {
	fmt.Printf("part 1: %s\n", part1(input))
	fmt.Printf("part 2: %s\n", part2(input))
}
