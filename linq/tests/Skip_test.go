package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestSkipBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Skip(nums, 2).ToSlice()
	assert.Equal(t, []int{3, 4, 5}, result)
}

func TestSkipZero(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Skip(nums, 0).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestSkipAll(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Skip(nums, 3).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSkipMoreThanCount(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Skip(nums, 10).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSkipEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Skip(nums, 5).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSkipMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4})
	result := nums.Skip(1).ToSlice()
	assert.Equal(t, []int{2, 3, 4}, result)
}
