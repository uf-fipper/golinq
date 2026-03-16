package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestDistinctByBasic(t *testing.T) {
	type Person struct {
		Name string
		Age  int
	}
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
		{Name: "Alice", Age: 35},
	})
	result := linq.DistinctBy(people, func(p Person) string { return p.Name }).ToSlice()
	assert.Equal(t, 2, len(result))
	assert.Equal(t, "Alice", result[0].Name)
	assert.Equal(t, "Bob", result[1].Name)
}

func TestDistinctByInt(t *testing.T) {
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 30},
		{Name: "Charlie", Age: 25},
	})
	result := linq.DistinctBy(people, func(p Person) int { return p.Age }).ToSlice()
	assert.Equal(t, 2, len(result))
}
