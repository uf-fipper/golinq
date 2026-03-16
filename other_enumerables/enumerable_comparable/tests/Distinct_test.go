package enumerablecomparabletests

import (
	"iter"
	"testing"

	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestDistinct(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 2, 3, 3, 3}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	result := en.Distinct().ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestDistinctEmpty(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	result := en.Distinct().ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestDistinctString(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[string] {
		return func(yield func(string) bool) {
			slice := []string{"a", "b", "a", "c", "b"}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	result := en.Distinct().ToSlice()
	assert.Equal(t, []string{"a", "b", "c"}, result)
}

func TestDistinctAllSame(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{5, 5, 5, 5}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	result := en.Distinct().ToSlice()
	assert.Equal(t, []int{5}, result)
}
