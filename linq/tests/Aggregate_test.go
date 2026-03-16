package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestAggregateBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Aggregate(nums, 0, func(acc, val int) int { return acc + val })
	assert.Equal(t, 15, result)
}

func TestAggregateProduct(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4})
	result := linq.Aggregate(nums, 1, func(acc, val int) int { return acc * val })
	assert.Equal(t, 24, result)
}

func TestAggregateEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Aggregate(nums, 10, func(acc, val int) int { return acc + val })
	assert.Equal(t, 10, result)
}

func TestAggregateStringConcat(t *testing.T) {
	strs := linq.NewEnumerableFromSlice([]string{"Hello", " ", "World"})
	result := linq.Aggregate(strs, "", func(acc, val string) string { return acc + val })
	assert.Equal(t, "Hello World", result)
}

func TestAggregateMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := nums.Aggregate(0, func(acc, val int) int { return acc + val })
	assert.Equal(t, 6, result)
}
