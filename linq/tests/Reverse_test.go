package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestReverseBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Reverse(nums).ToSlice()
	assert.Equal(t, []int{5, 4, 3, 2, 1}, result)
}

func TestReverseSingle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1})
	result := linq.Reverse(nums).ToSlice()
	assert.Equal(t, []int{1}, result)
}

func TestReverseEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Reverse(nums).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestReverseMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.Reverse().ToSlice()
	assert.Equal(t, []int{3, 2, 1}, result)
}
