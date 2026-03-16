package enumerablecomparabletests

import (
	"iter"
	"testing"

	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestToHashSet(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 2, 3}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	hashset := en.ToHashSet()
	assert.Equal(t, 3, len(hashset))
}

func TestToHashSetWithCap(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 2, 3}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	hashset := en.ToHashSetWithCap(10)
	assert.Equal(t, 3, len(hashset))
}

func TestToHashSetEmpty(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	hashset := en.ToHashSet()
	assert.Equal(t, 0, len(hashset))
}
