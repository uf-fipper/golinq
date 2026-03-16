package enumerablecomparabletests

import (
	"iter"
	"testing"

	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestContains(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			slice := []int{1, 2, 3, 4, 5}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	assert.True(t, en.Contains(3))
	assert.False(t, en.Contains(6))
}

func TestContainsEmpty(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	assert.False(t, en.Contains(1))
}

func TestContainsString(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[string] {
		return func(yield func(string) bool) {
			slice := []string{"a", "b", "c"}
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
	assert.True(t, en.Contains("b"))
	assert.False(t, en.Contains("d"))
}

func TestContainsDuplicate(t *testing.T) {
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
	assert.True(t, en.Contains(2))
}
