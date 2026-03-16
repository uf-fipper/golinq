package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestPrependBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{2, 3, 4})
	result := linq.Prepend(nums, 1).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}

func TestPrependEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Prepend(nums, 1).ToSlice()
	assert.Equal(t, []int{1}, result)
}

func TestPrependMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{2, 3})
	result := nums.Prepend(1).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestPrependMultiple(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{3, 4})
	result := linq.Prepend(linq.Prepend(nums, 2), 1).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}
