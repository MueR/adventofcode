// Package heap is a generic binary heap / priority queue.
package heap

import "cmp"

// Heap is a priority queue ordered by less: Pop returns the element for which
// less is true against all others. The zero value is not usable: use New.
type Heap[T any] struct {
	items []T
	less  func(a, b T) bool
}

// New returns an empty heap ordered by less.
func New[T any](less func(a, b T) bool) *Heap[T] {
	return &Heap[T]{less: less}
}

// NewMin returns a heap that pops the smallest value first.
func NewMin[T cmp.Ordered]() *Heap[T] { return New(cmp.Less[T]) }

// NewMax returns a heap that pops the largest value first.
func NewMax[T cmp.Ordered]() *Heap[T] {
	return New(func(a, b T) bool { return cmp.Less(b, a) })
}

func (h *Heap[T]) Len() int { return len(h.items) }

// Push adds v.
func (h *Heap[T]) Push(v T) {
	h.items = append(h.items, v)
	h.up(len(h.items) - 1)
}

// Pop removes and returns the top element. It panics on an empty heap.
func (h *Heap[T]) Pop() T {
	n := len(h.items) - 1
	top := h.items[0]
	h.items[0] = h.items[n]
	var zero T
	h.items[n] = zero // let the GC have it
	h.items = h.items[:n]
	h.down(0)
	return top
}

// Peek returns the top element without removing it. It panics on an empty heap.
func (h *Heap[T]) Peek() T { return h.items[0] }

func (h *Heap[T]) up(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if !h.less(h.items[i], h.items[parent]) {
			return
		}
		h.items[i], h.items[parent] = h.items[parent], h.items[i]
		i = parent
	}
}

func (h *Heap[T]) down(i int) {
	n := len(h.items)
	for {
		best := i
		for _, c := range [2]int{2*i + 1, 2*i + 2} {
			if c < n && h.less(h.items[c], h.items[best]) {
				best = c
			}
		}
		if best == i {
			return
		}
		h.items[i], h.items[best] = h.items[best], h.items[i]
		i = best
	}
}
