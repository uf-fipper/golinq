package enumerablecomparabletests

import (
	"iter"
	"testing"

	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestAggregateBySelfT(t *testing.T) {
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
	result := en.AggregateBySelfT(
		func(n int) int { return n % 2 },
		func(k int) int { return 0 },
		func(acc int, val int) int { return acc + val },
	)
	var kvs []T2[int, int]
	for item := range result.GetIter() {
		kvs = append(kvs, T2[int, int](item))
	}
	assert.ElementsMatch(t, []T2[int, int]{
		{1, 9}, // 1 + 3 + 5 = 9
		{0, 6}, // 2 + 4 = 6
	}, kvs)
}
