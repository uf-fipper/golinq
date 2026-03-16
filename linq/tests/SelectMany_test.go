package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestSelectManyBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.SelectMany(nums, func(n int) linq.IEnumerable[int] {
		return linq.NewEnumerableFromSlice([]int{n, n * 10})
	}).ToSlice()
	assert.Equal(t, []int{1, 10, 2, 20, 3, 30}, result)
}

func TestSelectManyEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.SelectMany(nums, func(n int) linq.IEnumerable[int] {
		return linq.NewEnumerableFromSlice([]int{n})
	}).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSelectManyWithEmptyInner(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.SelectMany(nums, func(n int) linq.IEnumerable[int] {
		if n == 1 {
			return linq.NewEnumerableFromSlice([]int{})
		}
		return linq.NewEnumerableFromSlice([]int{n})
	}).ToSlice()
	assert.Equal(t, []int{2}, result)
}
