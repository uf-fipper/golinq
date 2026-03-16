package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestConcatBasic(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{4, 5, 6})
	result := linq.Concat(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6}, result)
}

func TestConcatEmptyFirst(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Concat(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2}, result)
}

func TestConcatEmptySecond(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2})
	nums2 := linq.NewEnumerableFromSlice([]int{})
	result := linq.Concat(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2}, result)
}

func TestConcatBothEmpty(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{})
	result := linq.Concat(nums1, nums2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestConcatMethod(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2})
	nums2 := linq.NewEnumerableFromSlice([]int{3, 4})
	result := nums1.Concat(nums2).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}
