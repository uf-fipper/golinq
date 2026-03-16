package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestFirstBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	value, ok := linq.First(nums)
	assert.True(t, ok)
	assert.Equal(t, 1, value)
}

func TestFirstEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	value, ok := linq.First(nums)
	assert.False(t, ok)
	assert.Equal(t, 0, value)
}

func TestFirstOrDefault(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	value := linq.FirstOrDefault(nums, -1)
	assert.Equal(t, 1, value)
}

func TestFirstOrDefaultWithEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	value := linq.FirstOrDefault(nums, -1)
	assert.Equal(t, -1, value)
}

func TestFirstMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{5, 6, 7})
	value, ok := nums.First()
	assert.True(t, ok)
	assert.Equal(t, 5, value)
}

func TestFirstOrDefaultMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{5, 6, 7})
	value := nums.FirstOrDefault(-1)
	assert.Equal(t, 5, value)
}
