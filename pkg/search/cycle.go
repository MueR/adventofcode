package search

// FindCycle runs step from start until a state repeats. It returns the index of
// the first state in the cycle (mu) and the cycle length (lambda): state i and
// state i+lambda are equal for every i >= mu.
//
// key maps a state to something comparable (e.g. grid.String() for a grid);
// pass an identity function when the state is comparable itself.
func FindCycle[S any, K comparable](start S, step func(S) S, key func(S) K) (mu, lambda int) {
	seen := map[K]int{}
	s := start
	for i := 0; ; i++ {
		k := key(s)
		if j, ok := seen[k]; ok {
			return j, i - j
		}
		seen[k] = i
		s = step(s)
	}
}

// Nth returns the state after n steps, using cycle detection to skip ahead, so
// "after 1000000000 cycles" stays cheap.
func Nth[S any, K comparable](start S, step func(S) S, key func(S) K, n int) S {
	seen := map[K]int{}
	var history []S
	s := start
	for i := range n {
		k := key(s)
		if j, ok := seen[k]; ok {
			return history[j+(n-j)%(i-j)]
		}
		seen[k] = i
		history = append(history, s)
		s = step(s)
	}
	return s
}
