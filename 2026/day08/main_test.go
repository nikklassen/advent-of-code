package main

import "testing"

func BenchmarkPart1(b *testing.B) {
	for b.Loop() {
		want := "ftqkwftssqccqspt"
		got := part1(input)
		if got != want {
			b.Fatalf("part1 got %s, want %s", got, want)
		}
	}
}

func BenchmarkPart2(b *testing.B) {
	for b.Loop() {
		want := "qspfwkfcqspkwtfc"
		got := part2(input)
		if got != want {
			b.Fatalf("part2 got %s, want %s", got, want)
		}
	}
}
