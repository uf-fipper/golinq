package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestToMapBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.ToMap(nums, func(n int) int { return n }, func(n int) string { return "num-" + string(rune('0'+n)) })
	assert.Equal(t, 3, len(result))
}

func TestToMapWithCustomKey(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.ToMap(nums, func(n int) int { return n * 10 }, func(n int) int { return n })
	assert.Equal(t, 3, len(result))
	assert.Equal(t, 1, result[10])
	assert.Equal(t, 2, result[20])
	assert.Equal(t, 3, result[30])
}

func TestToMapWithCap(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.ToMapWithCap(nums, func(n int) int { return n }, func(n int) int { return n }, 10)
	assert.Equal(t, 3, len(result))
}

func TestToMapWithStruct(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
	})
	result := linq.ToMap(people, func(p Person) string { return p.Name }, func(p Person) int { return p.Age })
	assert.Equal(t, 2, len(result))
	assert.Equal(t, 30, result["Alice"])
	assert.Equal(t, 25, result["Bob"])
}
