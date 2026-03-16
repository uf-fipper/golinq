package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestZipBasic(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{4, 5, 6})
	result := linq.Zip(nums1, nums2, func(n1, n2 int) int { return n1 + n2 }).ToSlice()
	assert.Equal(t, []int{5, 7, 9}, result)
}

func TestZipDifferentLength(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{4, 5})
	result := linq.Zip(nums1, nums2, func(n1, n2 int) int { return n1 + n2 }).ToSlice()
	assert.Equal(t, 2, len(result))
}

func TestZipEmpty(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Zip(nums1, nums2, func(n1, n2 int) int { return n1 + n2 }).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestZipToSeq2(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{4, 5, 6})
	result := linq.ZipToSeq2(nums1, nums2)
	slice := result.ToSlice()
	assert.Equal(t, 3, len(slice))
}

func TestWithIndex(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]string{"a", "b", "c"})
	result := linq.WithIndex(nums)
	count := 0
	for i, s := range result.GetIter2() {
		count++
		assert.Equal(t, count-1, i)
		_ = s
	}
	assert.Equal(t, 3, count)
}
