// Package set is a generic hash set.
package set

import (
	"iter"
	"maps"
)

// Set is a hash set. The zero value is not usable: use New or Of, or make(Set[T]).
type Set[T comparable] map[T]struct{}

// New returns an empty set.
func New[T comparable]() Set[T] { return Set[T]{} }

// Of returns a set holding the given values.
func Of[T comparable](values ...T) Set[T] {
	s := make(Set[T], len(values))
	for _, v := range values {
		s[v] = struct{}{}
	}
	return s
}

// Collect builds a set from an iterator.
func Collect[T comparable](seq iter.Seq[T]) Set[T] {
	s := Set[T]{}
	for v := range seq {
		s[v] = struct{}{}
	}
	return s
}

// Add inserts v and reports whether it was new. That makes the BFS idiom
// `if seen.Add(n) { queue = append(queue, n) }` a one-liner.
func (s Set[T]) Add(v T) bool {
	if _, ok := s[v]; ok {
		return false
	}
	s[v] = struct{}{}
	return true
}

// AddAll inserts every value.
func (s Set[T]) AddAll(values ...T) {
	for _, v := range values {
		s[v] = struct{}{}
	}
}

// Remove deletes v and reports whether it was present.
func (s Set[T]) Remove(v T) bool {
	if _, ok := s[v]; !ok {
		return false
	}
	delete(s, v)
	return true
}

func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }
func (s Set[T]) Len() int     { return len(s) }

// All iterates the values in unspecified order.
func (s Set[T]) All() iter.Seq[T] { return maps.Keys(s) }

// Slice returns the values in unspecified order.
func (s Set[T]) Slice() []T {
	out := make([]T, 0, len(s))
	for v := range s {
		out = append(out, v)
	}
	return out
}

func (s Set[T]) Clone() Set[T] { return maps.Clone(s) }

// Union returns a new set with the values of s and all others.
func (s Set[T]) Union(others ...Set[T]) Set[T] {
	out := s.Clone()
	for _, o := range others {
		maps.Copy(out, o)
	}
	return out
}

// Intersect returns a new set with the values present in s and every other.
func (s Set[T]) Intersect(others ...Set[T]) Set[T] {
	out := Set[T]{}
outer:
	for v := range s {
		for _, o := range others {
			if !o.Has(v) {
				continue outer
			}
		}
		out[v] = struct{}{}
	}
	return out
}

// Difference returns a new set with the values of s not present in o.
func (s Set[T]) Difference(o Set[T]) Set[T] {
	out := Set[T]{}
	for v := range s {
		if !o.Has(v) {
			out[v] = struct{}{}
		}
	}
	return out
}

// SubsetOf reports whether every value of s is in o.
func (s Set[T]) SubsetOf(o Set[T]) bool {
	if len(s) > len(o) {
		return false
	}
	for v := range s {
		if !o.Has(v) {
			return false
		}
	}
	return true
}

// Equal reports whether s and o hold the same values.
func (s Set[T]) Equal(o Set[T]) bool { return len(s) == len(o) && s.SubsetOf(o) }
