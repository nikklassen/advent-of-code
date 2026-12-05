// Package aocstrings contains string utility functions to build on strings.
package aocstrings

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/nikklassen/advent-of-code/shared/utils"
	"github.com/nikklassen/advent-of-code/shared/utils/aociter"
)

// Paragraphs of the string.
func Paragraphs(input string) []string {
	return strings.Split(strings.TrimSpace(input), "\n\n")
}

func Reverse(s string) string {
	b := []byte(s)
	slices.Reverse(b)
	return string(b)
}

func MustAtoi(s string) int {
	return utils.Must(strconv.Atoi(s))
}

func RuneGrid(s string) [][]rune {
	var grid [][]rune
	for row := range strings.Lines(s) {
		grid = append(grid, []rune(row))
	}
	return grid
}

func SpaceSeparatedInts(s string) []int {
	return slices.Collect(aociter.Map(strings.FieldsSeq(s), MustAtoi))
}

// Set rune `i` of string `s` to `r`.
func Set(s string, i int, r rune) string {
	var ret string
	if i > 0 {
		ret = s[:i]
	}
	ret += string(r)
	if i < len(s) {
		ret += s[i+1:]
	}
	return ret
}

func PadLeft(s string, n int, c rune) string {
	return fmt.Sprintf("%"+string(c)+strconv.Itoa(n)+"s", s)
}

func PadRight(s string, n int, c rune) string {
	if len(s) < n {
		s += strings.Repeat(string(c), n-len(s))
	}
	return s
}
