package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestAppendBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Append(nums, 4).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}

func TestAppendEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Append(nums, 1).ToSlice()
	assert.Equal(t, []int{1}, result)
}

func TestAppendMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2})
	result := nums.Append(3).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestAppendMultiple(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Append(linq.Append(nums, 3), 4).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}
