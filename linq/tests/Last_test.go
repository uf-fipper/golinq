package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestLastBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	value, ok := linq.Last(nums)
	assert.True(t, ok)
	assert.Equal(t, 3, value)
}

func TestLastEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	value, ok := linq.Last(nums)
	assert.False(t, ok)
	assert.Equal(t, 0, value)
}

func TestLastSingle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{5})
	value, ok := linq.Last(nums)
	assert.True(t, ok)
	assert.Equal(t, 5, value)
}

func TestLastOrDefault(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	value := linq.LastOrDefault(nums, -1)
	assert.Equal(t, 3, value)
}

func TestLastOrDefaultWithEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	value := linq.LastOrDefault(nums, -1)
	assert.Equal(t, -1, value)
}
