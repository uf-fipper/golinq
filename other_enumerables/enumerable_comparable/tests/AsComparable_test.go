package enumerablecomparabletests

import (
	"iter"
	"testing"

	"github.com/uf-fipper/golinq/linq"
	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestAsComparable(t *testing.T) {
	en := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	en2 := enumerablecomparable.AsComparable(en)
	result := en2.ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestAsComparableAlreadyComparable(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := 1; i <= 3; i++ {
				if !yield(i) {
					return
				}
			}
		}
	})
	en2 := enumerablecomparable.AsComparable(en)
	assert.Same(t, en, en2)
}

func TestAsComparableMethod(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := 1; i <= 3; i++ {
				if !yield(i) {
					return
				}
			}
		}
	})
	en2 := en.AsComparable()
	assert.Same(t, en, en2)
}
