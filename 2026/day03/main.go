package main

import (
	_ "embed"
	"fmt"

	"github.com/nikklassen/advent-of-code/shared/grid"
	"github.com/nikklassen/advent-of-code/shared/utils/aocstrings"
)

//go:embed input.txt
var input string

func part1(input string) int {
	count := 0
	g := grid.Grid[rune](aocstrings.RuneGrid(input))
	for y, row := range g {
		for x, c := range row {
			if c != '#' {
				continue
			}
			maxD := min(len(g)-y, len(row)-x)
			for d := 1; d < maxD; d++ {
				if g.Get(grid.I(x+d, y)) != '#' {
					continue
				}
				if g.Get(grid.I(x+d, y+d)) != '#' {
					continue
				}
				if g.Get(grid.I(x, y+d)) != '#' {
					continue
				}
				count++
			}
		}
	}
	return count
}

func part2(input string) int {
	count := 0
	g := grid.Grid[rune](aocstrings.RuneGrid(input))
	for y, row := range g {
		for x, c := range row {
			if c != '#' {
				continue
			}
			maxD := max(len(g)-y, len(row)-x)
			for d := 1; d < maxD; d++ {
				// For a rotation of 1
				// top right is x-1, y+1
				// bottom right is x-2, y
				// bottom left is x-1, y-1
				for r := 0; r < d; r++ {
					if g.Get(grid.I(x+d-r, y+r)) != '#' {
						continue
					}
					if g.Get(grid.I(x+d-2*r, y+d)) != '#' {
						continue
					}
					if g.Get(grid.I(x-r, y+d-r)) != '#' {
						continue
					}
					count++
				}
			}
		}
	}
	return count
}

func main() {
	fmt.Printf("part 1: %d\n", part1(input))
	fmt.Printf("part 2: %d\n", part2(input))
}
