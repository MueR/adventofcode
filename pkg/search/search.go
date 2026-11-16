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
	Dist map[N]int // cost from the start to every node that was settled
	Prev map[N]N   // predecessor on a shortest path, for Path
	Goal N
	OK   bool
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
	r := Result[N]{Dist: map[N]int{}, Prev: map[N]N{}}
	queue := make([]N, 0, len(starts))
	for _, s := range starts {
		if _, seen := r.Dist[s]; !seen {
			r.Dist[s] = 0
			queue = append(queue, s)
		}
	}
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		if goal != nil && goal(n) {
			r.Goal, r.OK = n, true
			return r
		}
		for m := range next(n) {
			if _, seen := r.Dist[m]; !seen {
				r.Dist[m] = r.Dist[n] + 1
				r.Prev[m] = n
				queue = append(queue, m)
			}
		}
	}
	return r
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
