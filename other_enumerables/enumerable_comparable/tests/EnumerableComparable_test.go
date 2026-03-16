package enumerablecomparabletests

import (
	"iter"
	"testing"

	enumerablecomparable "github.com/uf-fipper/golinq/other_enumerables/enumerable_comparable"

	"github.com/stretchr/testify/assert"
)

func TestNewEnumerableComparable(t *testing.T) {
	en := enumerablecomparable.NewEnumerableComparable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := 1; i <= 5; i++ {
				if !yield(i) {
					return
				}
			}
		}
	})
	result := en.ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
}
