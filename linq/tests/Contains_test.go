package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestContainsBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Contains(nums, 3)
	assert.True(t, result)
}

func TestContainsFalse(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Contains(nums, 10)
	assert.False(t, result)
}

func TestContainsEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Contains(nums, 1)
	assert.False(t, result)
}

func TestContainsString(t *testing.T) {
	strs := linq.NewEnumerableFromSlice([]string{"a", "b", "c"})
	result := linq.Contains(strs, "b")
	assert.True(t, result)
}
