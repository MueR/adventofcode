// Package search has graph searches over implicit graphs: you describe a node's
// neighbours with a function, and nodes can be anything comparable (a Point, a
// geom.Pose, a struct of state).
package search

import (
	"iter"
	"slices"

	"github.com/MueR/adventofcode/pkg/heap"
)

// Result holds what a search learned. When a goal was given and reached, OK is
// true and Goal is the first goal node found (the nearest one).
type Result[N comparable] struct {
	Dist  map[N]int // cost from the start to every node that was settled
	Prev  map[N]N   // predecessor on a shortest path, for Path
	Order []N       // nodes in the order they got their Dist (BFS: discovery order)
	Goal  N
	OK    bool
}

// Cost returns the cost to the goal, or -1 when it was not reached.
func (r Result[N]) Cost() int {
	if !r.OK {
		return -1
	}
	return r.Dist[r.Goal]
}

// Path returns the nodes from the start to `to` inclusive, or nil when `to`
// was not reached.
func (r Result[N]) Path(to N) []N {
	if _, ok := r.Dist[to]; !ok {
		return nil
	}
	path := []N{to}
	for {
		prev, ok := r.Prev[path[len(path)-1]]
		if !ok {
			break
		}
		path = append(path, prev)
	}
	slices.Reverse(path)
	return path
}

// BFS explores an unweighted graph breadth-first from start. With a nil goal it
// floods everything reachable, which makes Dist a distance map.
func BFS[N comparable](start N, next func(N) iter.Seq[N], goal func(N) bool) Result[N] {
	return BFSMulti([]N{start}, next, goal)
}

// BFSMulti is BFS from several starting nodes at once (all at distance 0).
func BFSMulti[N comparable](starts []N, next func(N) iter.Seq[N], goal func(N) bool) Result[N] {
	f := NewFrontier(starts...)
	for n := range f.All() {
		if goal != nil && goal(n) {
			r := f.Result()
			r.Goal, r.OK = n, true
			return r
		}
		for m := range next(n) {
			f.Add(n, m)
		}
	}
	return f.Result()
}

// Frontier is a breadth-first search the caller drives, for when BFS's
// neighbour function is not enough: capping the depth, reacting to each edge
// (new node or already seen), or watching the search as it goes.
//
//	f := search.NewFrontier(start)
//	for n, depth := range f.All() {
//		if depth == maxDepth {
//			continue // reached, but not expanded
//		}
//		for _, m := range neighbours(n) {
//			if f.Add(n, m) { /* m is new */ }
//		}
//	}
type Frontier[N comparable] struct {
	order []N // every node discovered, in order; order[head:] is the queue
	dist  map[N]int
	prev  map[N]N
	head  int
}

// NewFrontier starts a search from starts, all at distance 0. Duplicate
// starts are kept once.
func NewFrontier[N comparable](starts ...N) *Frontier[N] {
	f := &Frontier[N]{dist: make(map[N]int, len(starts)), prev: map[N]N{}}
	for _, s := range starts {
		if _, seen := f.dist[s]; !seen {
			f.dist[s] = 0
			f.order = append(f.order, s)
		}
	}
	return f
}

// All yields every discovered node once, nearest first, with its distance,
// including nodes Added while iterating. Stopping early leaves the rest
// queued for a later All.
func (f *Frontier[N]) All() iter.Seq2[N, int] {
	return func(yield func(N, int) bool) {
		for f.head < len(f.order) {
			n := f.order[f.head]
			f.head++
			if !yield(n, f.dist[n]) {
				return
			}
		}
	}
}

// Add discovers m one step beyond from, which must already be discovered. It
// reports whether m is new; a node seen before keeps its distance.
func (f *Frontier[N]) Add(from, m N) bool {
	if _, seen := f.dist[m]; seen {
		return false
	}
	f.dist[m] = f.dist[from] + 1
	f.prev[m] = from
	f.order = append(f.order, m)
	return true
}

// Seen reports whether n has been discovered.
func (f *Frontier[N]) Seen(n N) bool { _, ok := f.dist[n]; return ok }

// Dist returns n's distance from the starts, and whether n was discovered.
func (f *Frontier[N]) Dist(n N) (int, bool) { d, ok := f.dist[n]; return d, ok }

// Order returns every node discovered so far, in discovery order (so sorted
// by distance). Later Adds never change it: a visualization can keep it
// without copying.
func (f *Frontier[N]) Order() []N { return f.order[:len(f.order):len(f.order)] }

// Pending returns how many discovered nodes All has not yielded yet.
func (f *Frontier[N]) Pending() int { return len(f.order) - f.head }

// Result returns what the search has learned so far, for Path. Goal is unset.
func (f *Frontier[N]) Result() Result[N] {
	return Result[N]{Dist: f.dist, Prev: f.prev, Order: f.Order()}
}

// Dijkstra finds cheapest paths when edges have non-negative costs. next
// yields (neighbour, edge cost) pairs. With a nil goal it settles everything reachable.
func Dijkstra[N comparable](start N, next func(N) iter.Seq2[N, int], goal func(N) bool) Result[N] {
	return AStar(start, next, goal, nil)
}

// AStar is Dijkstra guided by heuristic h, which must never overestimate the
// remaining cost (e.g. Manhattan distance on a grid with step cost >= 1).
// A nil h makes it plain Dijkstra.
func AStar[N comparable](start N, next func(N) iter.Seq2[N, int], goal func(N) bool, h func(N) int) Result[N] {
	type item struct {
		node     N
		cost, fh int
	}
	r := Result[N]{Dist: map[N]int{}, Prev: map[N]N{}}
	best := map[N]int{start: 0}
	pq := heap.New(func(a, b item) bool { return a.fh < b.fh })
	pq.Push(item{start, 0, 0})

	for pq.Len() > 0 {
		it := pq.Pop()
		if _, done := r.Dist[it.node]; done {
			continue
		}
		r.Dist[it.node] = it.cost
		r.Order = append(r.Order, it.node)
		if goal != nil && goal(it.node) {
			r.Goal, r.OK = it.node, true
			return r
		}
		for m, c := range next(it.node) {
			if _, done := r.Dist[m]; done {
				continue
			}
			nc := it.cost + c
			if old, ok := best[m]; ok && old <= nc {
				continue
			}
			best[m] = nc
			r.Prev[m] = it.node
			est := nc
			if h != nil {
				est += h(m)
			}
			pq.Push(item{m, nc, est})
		}
	}
	return r
}

// Unweighted adapts an unweighted neighbour function for Dijkstra/AStar,
// giving every edge cost 1.
func Unweighted[N any](next func(N) iter.Seq[N]) func(N) iter.Seq2[N, int] {
	return func(n N) iter.Seq2[N, int] {
		return func(yield func(N, int) bool) {
			for m := range next(n) {
				if !yield(m, 1) {
					return
				}
			}
		}
	}
}
