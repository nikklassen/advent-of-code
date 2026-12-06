package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

// hasCycle of length n
func hasCycle(s string, n int) bool {
	// for every position in the string
	for i := range n {
		opt := byte('?')
		// does it match all the characters n characters apart?
		// ? "turns into" the first concrete character it sees
		for j := i; j < len(s); j += n {
			if s[j] == '?' {
				continue
			}
			if opt == '?' {
				opt = s[j]
				continue
			}
			if s[j] != opt {
				return false
			}
		}
	}
	return true
}

func solve(s string) int {
	n := len(s)
	for i := 1; i < n; i++ {
		// Find the first n where all characters n apart form a valid cycle
		if !hasCycle(s, i) {
			continue
		}
		return i
	}
	return n
}

func part1(input string) int {
	tot := 0
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		insts := solve(line)
		tot += insts
	}
	return tot
}

func part2(input string) int {
	var joined strings.Builder
	for line := range strings.Lines(input) {
		joined.WriteString(strings.TrimSpace(line))
	}
	return solve(joined.String())
}

func main() {
	fmt.Printf("part 1: %d\n", part1(input))
	fmt.Printf("part 2: %d\n", part2(input))
}
