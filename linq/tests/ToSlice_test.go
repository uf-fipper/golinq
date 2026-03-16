package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestToSliceBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.ToSlice(nums)
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestToSliceEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.ToSlice(nums)
	assert.Equal(t, []int{}, result)
}

func TestToSliceWithCap(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.ToSliceWithCap(nums, 10)
	assert.Equal(t, []int{1, 2, 3}, result)
	assert.Equal(t, 10, cap(result))
}

func TestToSliceMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestToSliceWithCapMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.ToSliceWithCap(5)
	assert.Equal(t, []int{1, 2, 3}, result)
	assert.Equal(t, 5, cap(result))
}
