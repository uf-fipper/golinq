package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestUnionBasic(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{3, 4, 5})
	result := linq.Union(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
}

func TestUnionNoOverlap(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2})
	nums2 := linq.NewEnumerableFromSlice([]int{3, 4})
	result := linq.Union(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}

func TestUnionEmptyFirst(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Union(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2}, result)
}

func TestUnionBothEmpty(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{})
	result := linq.Union(nums1, nums2).ToSlice()
	assert.Equal(t, []int{}, result)
}
