// Package aocmaps provides utility functions that build on maps.
package aocmaps

import (
	"iter"
	"slices"
)

func Pop[M ~map[K]V, K comparable, V any](m M) (K, V, M) {
	var k K
	var v V
	for k, v = range m {
	}
	delete(m, k)
	return k, v, m
}

// Equals returns true if a and b have the same elements.
func Equals[M ~map[K]V, K, V comparable](a, b M) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v1 := range a {
		if v2, ok := b[k]; !ok || v1 != v2 {
			return false
		}
	}
	return true
}

// Difference is a set that contains the elements of a that are not in b.
func Difference[M ~map[K]V, K, V comparable](a, b M) M {
	ret := M{}
	for k, v := range a {
		if _, ok := b[k]; !ok {
			ret[k] = v
		}
	}
	return ret
}

// FromSliceFunc creates a map from a slice, using the provided key function to generate keys.
func FromSliceFunc[S ~[]V, K comparable, V any](s S, key func(V) K) map[K]V {
	return FromIterFunc(slices.Values(s), key)
}

// FromIterFunc creates a map from an iterator, using the provided key function to generate keys.
func FromIterFunc[S iter.Seq[V], K comparable, V any](s S, key func(V) K) map[K]V {
	ret := map[K]V{}
	for e := range s {
		ret[key(e)] = e
	}
	return ret
}
