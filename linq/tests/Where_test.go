package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestWhereBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Where(nums, func(n int) bool { return n%2 == 0 }).ToSlice()
	assert.Equal(t, []int{2, 4}, result)
}

func TestWhereAllPass(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Where(nums, func(n int) bool { return true }).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestWhereNonePass(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Where(nums, func(n int) bool { return n > 10 }).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestWhereEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Where(nums, func(n int) bool { return true }).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestWhereMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := nums.Where(func(n int) bool { return n > 2 }).ToSlice()
	assert.Equal(t, []int{3, 4, 5}, result)
}
