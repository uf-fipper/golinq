package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestIntersectBasic(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4})
	nums2 := linq.NewEnumerableFromSlice([]int{3, 4, 5, 6})
	result := linq.Intersect(nums1, nums2).ToSlice()
	assert.Equal(t, []int{3, 4}, result)
}

func TestIntersectEmpty(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{4, 5, 6})
	result := linq.Intersect(nums1, nums2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestIntersectEmptyFirst(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Intersect(nums1, nums2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestIntersectAllOverlap(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Intersect(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2}, result)
}
