package enumerablecomparabletests

import (
	"iter"
	"testing"

	"github.com/uf-fipper/golinq/linq"
	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestUnion(t *testing.T) {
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
	en2 := linq.NewEnumerableFromSlice([]int{3, 4, 5})
	result := en1.Union(en2).ToSlice()
	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5}, result)
}

func TestUnionNoOverlap(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	en2 := linq.NewEnumerableFromSlice([]int{3, 4})
	result := en1.Union(en2).ToSlice()
	assert.ElementsMatch(t, []int{1, 2, 3, 4}, result)
}

func TestUnionEmptyFirst(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	en2 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := en1.Union(en2).ToSlice()
	assert.ElementsMatch(t, []int{1, 2, 3}, result)
}

func TestUnionBothEmpty(t *testing.T) {
	en1 := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	en2 := linq.NewEnumerableFromSlice([]int{})
	result := en1.Union(en2).ToSlice()
	assert.Equal(t, []int{}, result)
}
