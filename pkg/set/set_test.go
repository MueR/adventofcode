package set

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSet(t *testing.T) {
	s := Of(1, 2, 3)
	assert.True(t, s.Has(2))
	assert.False(t, s.Add(2), "re-adding reports false")
	assert.True(t, s.Add(4))
	assert.True(t, s.Remove(4))
	assert.False(t, s.Remove(4))
	assert.Equal(t, 3, s.Len())

	got := s.Slice()
	slices.Sort(got)
	assert.Equal(t, []int{1, 2, 3}, got)
	assert.ElementsMatch(t, []int{1, 2, 3}, slices.Collect(s.All()))
}

func TestSetAlgebra(t *testing.T) {
	a, b, c := Of("a", "b", "c"), Of("b", "c", "d"), Of("c", "x")
	assert.Equal(t, Of("a", "b", "c", "d", "x"), a.Union(b, c))
	assert.Equal(t, Of("c"), a.Intersect(b, c))
	assert.Equal(t, Of("a"), a.Difference(b))
	assert.True(t, Of("b", "c").SubsetOf(a))
	assert.False(t, a.SubsetOf(b))
	assert.True(t, a.Equal(Collect(slices.Values([]string{"c", "a", "b"}))))

	clone := a.Clone()
	clone.Add("z")
	assert.False(t, a.Has("z"), "Clone must not share storage")
}
