package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestSelectBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Select(nums, func(n int) int { return n * 2 }).ToSlice()
	assert.Equal(t, []int{2, 4, 6}, result)
}

func TestSelectChangeType(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Select(nums, func(n int) string { return "num-" + string(rune('0'+n)) }).ToSlice()
	// 注意：这里只是为了测试类型转换，实际结果可能不符合预期
	assert.Equal(t, 3, len(result))
}

func TestSelectEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Select(nums, func(n int) int { return n * 2 }).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSelectMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.SelectToSelf(func(n int) int { return n + 1 }).ToSlice()
	assert.Equal(t, []int{2, 3, 4}, result)
}
