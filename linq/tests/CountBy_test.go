package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

type Person struct {
	Name string
	Age  int
}

func TestCountByBasic(t *testing.T) {
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 30},
		{Name: "Charlie", Age: 25},
		{Name: "David", Age: 30},
	})
	result := linq.CountBy(people, func(p Person) int { return p.Age })
	var kvs []T2[int, int]
	for key, val := range result.GetIter2() {
		kvs = append(kvs, ToT2(key, val))
	}
	// 遍历顺序按首次出现的 key：25, 30
	assert.Equal(t, []T2[int, int]{
		{25, 2}, // Alice, Charlie
		{30, 2}, // Bob, David
	}, kvs)
}

func TestCountByString(t *testing.T) {
	people := linq.NewEnumerableFromSlice([]Person{
		{Name: "Alice", Age: 25},
		{Name: "Alice", Age: 30},
		{Name: "Bob", Age: 25},
	})
	result := linq.CountBy(people, func(p Person) string { return p.Name })
	var kvs []T2[string, int]
	for key, val := range result.GetIter2() {
		kvs = append(kvs, ToT2(key, val))
	}
	// 遍历顺序按首次出现的 key：Alice, Bob
	assert.Equal(t, []T2[string, int]{
		{"Alice", 2},
		{"Bob", 1},
	}, kvs)
}

func TestCountByEmpty(t *testing.T) {
	people := linq.NewEnumerableFromSlice([]Person{})
	result := linq.CountBy(people, func(p Person) int { return p.Age })
	count := 0
	for range result.GetIter2() {
		count++
	}
	assert.Equal(t, 0, count)
}
