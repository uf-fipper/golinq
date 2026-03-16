package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestAnyBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Any(nums, func(n int) bool { return n > 3 })
	assert.True(t, result)
}

func TestAnyFalse(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Any(nums, func(n int) bool { return n > 10 })
	assert.False(t, result)
}

func TestAnyEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Any(nums, func(n int) bool { return true })
	assert.False(t, result)
}

func TestAnyMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.Any(func(n int) bool { return n == 2 })
	assert.True(t, result)
}

func TestHasElement(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.HasElement(nums)
	assert.True(t, result)
}

func TestHasElementEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.HasElement(nums)
	assert.False(t, result)
}
