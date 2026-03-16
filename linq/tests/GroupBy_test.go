package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestGroupByBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5, 6})
	groups := linq.GroupBy(nums, func(n int) int { return n % 2 }, func(n int) int { return n })
	result := groups.ToSlice()
	assert.Equal(t, 2, len(result))
}

func TestGroupByAge(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 30},
		{Name: "Charlie", Age: 25},
		{Name: "David", Age: 30},
	})
	groups := linq.GroupBy(people, func(p Person) int { return p.Age }, func(p Person) string { return p.Name })
	result := groups.ToSlice()
	assert.Equal(t, 2, len(result))
}

func TestGroupByToLookup(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5, 6})
	groups := linq.GroupBy(nums, func(n int) int { return n % 2 }, func(n int) int { return n })
	lookup := groups.ToLookup()
	assert.Equal(t, 2, len(lookup.Keys().ToSlice()))
}

func TestGroupByToEnumerable2(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5, 6})
	groups := linq.GroupBy(nums, func(n int) int { return n % 2 }, func(n int) int { return n })
	result := groups.ToEnumerable2()
	count := 0
	for key, values := range result.GetIter2() {
		count++
		_ = key
		_ = values
	}
	assert.Equal(t, 2, count)
}
