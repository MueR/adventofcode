package heap

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func drain[T any](h *Heap[T]) (out []T) {
	for h.Len() > 0 {
		out = append(out, h.Pop())
	}
	return out
}

func TestMinMax(t *testing.T) {
	values := rand.Perm(200)
	sorted := slices.Sorted(slices.Values(values))

	minH, maxH := NewMin[int](), NewMax[int]()
	for _, v := range values {
		minH.Push(v)
		maxH.Push(v)
	}
	require.Equal(t, 200, minH.Len())
	assert.Equal(t, 0, minH.Peek())
	assert.Equal(t, sorted, drain(minH))

	slices.Reverse(sorted)
	assert.Equal(t, sorted, drain(maxH))
}

func TestCustomLess(t *testing.T) {
	type job struct {
		name string
		prio int
	}
	h := New(func(a, b job) bool { return a.prio > b.prio })
	h.Push(job{"low", 1})
	h.Push(job{"high", 9})
	h.Push(job{"mid", 5})
	assert.Equal(t, "high", h.Pop().name)
	assert.Equal(t, "mid", h.Pop().name)
	assert.Equal(t, "low", h.Pop().name)
	assert.Panics(t, func() { h.Pop() })
}
