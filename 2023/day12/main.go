package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"

	"github.com/nikklassen/advent-of-code/shared/utils/memo"
)

//go:embed input.txt
var input string

func decrementPattern(pattern string) string {
	if len(pattern) == 1 || pattern[1] == ',' {
		return string(pattern[0]-1) + pattern[1:]
	}
	if pattern[:2] == "10" {
		return "9" + pattern[2:]
	}
	return "1" + string(pattern[1]-1) + pattern[2:]
}

var countArrangements func(string, string, bool) int

func init() {
	countArrangements = memo.Memo3x1(func(line string, pattern string, inPattern bool) int {
		var skipNext bool
		if len(pattern) > 0 && pattern[0] == '0' {
			if len(pattern) == 1 {
				pattern = ""
			} else {
				pattern = pattern[2:]
			}
			inPattern = false
			skipNext = true
		}
		if line == "" {
			if len(pattern) == 0 {
				return 1
			}
			return 0
		}
		var tot int
		if line[0] == '.' || line[0] == '?' {
			if !inPattern {
				tot += countArrangements(line[1:], pattern, false)
			}
		}
		if line[0] == '#' || line[0] == '?' {
			if !skipNext && len(pattern) != 0 {
				newPattern := decrementPattern(pattern)
				tot += countArrangements(line[1:], newPattern, true)
			}
		}
		return tot
	})
}

func part1(input string) int {
	lines := slices.Collect(strings.Lines(input))
	var tot int
	for _, line := range lines {
		line, pattern, _ := strings.Cut(line, " ")
		tot += countArrangements(line, pattern, false)
	}
	return tot
}

func part2(input string) int {
	lines := slices.Collect(strings.Lines(input))
	var tot int
	for _, line := range lines {
		line, pattern, _ := strings.Cut(line, " ")
		line = strings.Join(slices.Repeat([]string{line}, 5), "?")
		pattern = strings.Join(slices.Repeat([]string{pattern}, 5), ",")
		tot += countArrangements(line, pattern, false)
	}
	return tot
}

func main() {
	fmt.Printf("part 1: %d\n", part1(input))
	fmt.Printf("part 2: %d\n", part2(input))
}
