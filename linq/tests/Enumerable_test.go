package linqtests

import (
	"iter"
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestNewEnumerable(t *testing.T) {
	en := linq.NewEnumerable(func() iter.Seq[int] {
		return func(yield func(int) bool) {
			for i := 0; i < 3; i++ {
				if !yield(i) {
					break
				}
			}
		}
	})
	result := en.ToSlice()
	assert.Equal(t, []int{0, 1, 2}, result)
}

func TestNewEnumerableFromSlice(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	en := linq.NewEnumerableFromSlice(slice)
	result := en.ToSlice()
	assert.Equal(t, slice, result)
}

func TestForEach(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	sum := 0
	linq.ForEach(nums, func(n int) {
		sum += n
	})
	assert.Equal(t, 6, sum)
}

func TestForEachMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	sum := 0
	nums.ForEach(func(n int) {
		sum += n
	})
	assert.Equal(t, 6, sum)
}

func TestAsEnumerable(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.AsEnumerable(nums).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestAsEnumerableMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.AsEnumerable().ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}
