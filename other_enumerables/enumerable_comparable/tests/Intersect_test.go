package enumerablecomparabletests

import (
	"iter"
	"testing"

	"github.com/uf-fipper/golinq/linq"
	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestIntersect(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 3, 4, 5}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	en2 := linq.NewEnumerableFromSlice([]int{2, 4, 6})
	result := en1.Intersect(en2).ToSlice()
	assert.ElementsMatch(t, []int{2, 4}, result)
}

func TestIntersectNoMatches(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 3}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	en2 := linq.NewEnumerableFromSlice([]int{4, 5, 6})
	result := en1.Intersect(en2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestIntersectAllOverlap(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 3}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	en2 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := en1.Intersect(en2).ToSlice()
	assert.ElementsMatch(t, []int{1, 2, 3}, result)
}

func TestIntersectEmptyFirst(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	en2 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := en1.Intersect(en2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestIntersectEmptySecond(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 3}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	en2 := linq.NewEnumerableFromSlice([]int{})
	result := en1.Intersect(en2).ToSlice()
	assert.Equal(t, []int{}, result)
}
