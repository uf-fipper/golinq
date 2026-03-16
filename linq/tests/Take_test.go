package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestTakeBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Take(nums, 3).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestTakeZero(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Take(nums, 0).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestTakeMoreThanCount(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Take(nums, 10).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestTakeNegative(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Take(nums, -1).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestTakeEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Take(nums, 5).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestTakeMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4})
	result := nums.Take(2).ToSlice()
	assert.Equal(t, []int{1, 2}, result)
}
