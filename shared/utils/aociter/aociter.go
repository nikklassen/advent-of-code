// Package aociter provides utility functions for working with iter.Seq types.
package aociter

import "iter"

func Map[E, R any](s iter.Seq[E], f func(E) R) iter.Seq[R] {
	return func(yield func(e R) bool) {
		for e := range s {
			if !yield(f(e)) {
				return
			}
		}
	}
}
