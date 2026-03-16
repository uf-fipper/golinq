package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestMaxBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{5, 3, 8, 1, 9})
	value, ok := linq.Max(nums, func(new, old int) bool { return new > old })
	assert.True(t, ok)
	assert.Equal(t, 9, value)
}

func TestMaxEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	_, ok := linq.Max(nums, func(new, old int) bool { return new > old })
	assert.False(t, ok)
}

func TestMaxMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{10, 5, 15})
	value, ok := nums.Max(func(new, old int) bool { return new > old })
	assert.True(t, ok)
	assert.Equal(t, 15, value)
}

func TestMaxByBasic(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
		{Name: "Charlie", Age: 35},
	})
	value, ok := linq.MaxBy(people, func(p Person) int { return p.Age }, func(new, old int) bool { return new > old })
	assert.True(t, ok)
	assert.Equal(t, "Charlie", value.Name)
}
