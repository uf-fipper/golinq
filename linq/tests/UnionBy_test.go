package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestUnionByBasic(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people1 := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
	})
	people2 := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 35},
		{Name: "Charlie", Age: 28},
	})
	result := linq.UnionBy(people1, people2, func(p Person) string { return p.Name }).ToSlice()
	assert.Equal(t, 3, len(result))
}

func TestUnionByInt(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	nums2 := linq.NewEnumerableFromSlice([]int{2, 3, 4})
	result := linq.UnionBy(nums1, nums2, func(n int) int { return n }).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4}, result)
}
