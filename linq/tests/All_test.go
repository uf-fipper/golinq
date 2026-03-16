package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestAllBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{2, 4, 6, 8})
	result := linq.All(nums, func(n int) bool { return n%2 == 0 })
	assert.True(t, result)
}

func TestAllFalse(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{2, 3, 4})
	result := linq.All(nums, func(n int) bool { return n%2 == 0 })
	assert.False(t, result)
}

func TestAllEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.All(nums, func(n int) bool { return n > 10 })
	assert.True(t, result) // All on empty returns true
}

func TestAllMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.All(func(n int) bool { return n > 0 })
	assert.True(t, result)
}
