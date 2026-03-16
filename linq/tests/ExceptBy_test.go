package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestExceptByBasic(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people1 := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
		{Name: "Charlie", Age: 28},
	})
	people2 := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 35},
		{Name: "David", Age: 40},
	})
	result := linq.ExceptBy(people1, people2, func(p Person) string { return p.Name }).ToSlice()
	assert.Equal(t, 2, len(result))
}

func TestExceptByInt(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4})
	nums2 := linq.NewEnumerableFromSlice([]int{2, 3})
	result := linq.ExceptBy(nums1, nums2, func(n int) int { return n }).ToSlice()
	assert.Equal(t, []int{1, 4}, result)
}
