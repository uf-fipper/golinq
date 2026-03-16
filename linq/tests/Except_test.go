package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestExceptBasic(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	nums2 := linq.NewEnumerableFromSlice([]int{2, 4})
	result := linq.Except(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 3, 5}, result)
}

func TestExceptNoOverlap(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{4, 5, 6})
	result := linq.Except(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestExceptAllOverlap(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Except(nums1, nums2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestExceptEmptyFirst(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.Except(nums1, nums2).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestExceptEmptySecond(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{})
	result := linq.Except(nums1, nums2).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}
