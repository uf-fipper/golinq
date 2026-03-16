package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestOrderByBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{3, 1, 4, 1, 5})
	result := linq.OrderBy(nums, func(n int) int { return n }, linq.DefaultOrderedCompare[int]).ToSlice()
	assert.Equal(t, []int{1, 1, 3, 4, 5}, result)
}

func TestOrderByDescending(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{3, 1, 4, 1, 5})
	result := linq.OrderByDescending(nums, func(n int) int { return n }, linq.DefaultOrderedCompare[int]).ToSlice()
	assert.Equal(t, []int{5, 4, 3, 1, 1}, result)
}

func TestOrderMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{5, 2, 8, 1})
	result := nums.Order(linq.DefaultOrderedCompare[int]).ToSlice()
	assert.Equal(t, []int{1, 2, 5, 8}, result)
}

func TestOrderDescendingMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{5, 2, 8, 1})
	result := linq.OrderDescending(nums, linq.DefaultOrderedCompare[int]).ToSlice()
	assert.Equal(t, []int{8, 5, 2, 1}, result)
}

func TestOrderByStruct(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Charlie", Age: 35},
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
	})
	result := linq.OrderBy(people, func(p Person) int { return p.Age }, linq.DefaultOrderedCompare[int]).ToSlice()
	assert.Equal(t, 25, result[0].Age)
	assert.Equal(t, 30, result[1].Age)
	assert.Equal(t, 35, result[2].Age)
}

func TestThenBy(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Charlie", Age: 30},
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 25},
	})
	ordered := linq.OrderBy(people, func(p Person) int { return p.Age }, linq.DefaultOrderedCompare[int])
	result := linq.ThenBy(ordered, func(p Person) string { return p.Name }, linq.DefaultOrderedCompare[string]).ToSlice()
	assert.Equal(t, "Alice", result[0].Name)
	assert.Equal(t, "Bob", result[1].Name)
	assert.Equal(t, "Charlie", result[2].Name)
}

func TestThenByDescending(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Charlie", Age: 30},
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 25},
	})
	ordered := linq.OrderBy(people, func(p Person) int { return p.Age }, linq.DefaultOrderedCompare[int])
	result := linq.ThenByDescending(ordered, func(p Person) string { return p.Name }, linq.DefaultOrderedCompare[string]).ToSlice()
	assert.Equal(t, "Bob", result[0].Name)
	assert.Equal(t, "Alice", result[1].Name)
	assert.Equal(t, "Charlie", result[2].Name)
}
