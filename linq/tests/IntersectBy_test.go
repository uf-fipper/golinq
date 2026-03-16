package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestIntersectByBasic(t *testing.T) {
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
	result := linq.IntersectBy(people1, people2, func(p Person) string { return p.Name }).ToSlice()
	assert.Equal(t, 1, len(result))
	assert.Equal(t, "Alice", result[0].Name)
}

func TestIntersectByInt(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{2, 3, 4})
	result := linq.IntersectBy(nums1, nums2, func(n int) int { return n }).ToSlice()
	assert.Equal(t, []int{2, 3}, result)
}
