package enumerablecomparabletests

import (
	"iter"
	"testing"

	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestCountBySelf(t *testing.T) {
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
	result := en.CountBySelf()
	var kvs []T2[int, int]
	for item := range result.GetIter() {
		kvs = append(kvs, T2[int, int](item))
	}
	assert.ElementsMatch(t, []T2[int, int]{
		{1, 1},
		{2, 2},
		{3, 3},
	}, kvs)
}

func TestCountBySelfEmpty(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {}
	})
	result := en.CountBySelf()
	count := 0
	for range result.GetIter2() {
		count++
	}
	assert.Equal(t, 0, count)
}
