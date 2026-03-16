package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestToHashSetBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 2, 1})
	result := linq.ToHashSet(nums, func(n int) int { return n })
	assert.Equal(t, 3, len(result))
}

func TestToHashSetEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.ToHashSet(nums, func(n int) int { return n })
	assert.Equal(t, 0, len(result))
}

func TestToHashSetWithCap(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.ToHashSetWithCap(nums, func(n int) int { return n }, 10)
	assert.Equal(t, 3, len(result))
}

func TestToHashSetWithSelector(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
		{Name: "Charlie", Age: 30},
	})
	result := linq.ToHashSet(people, func(p Person) int { return p.Age })
	assert.Equal(t, 2, len(result))
}
