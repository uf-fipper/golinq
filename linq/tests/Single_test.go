package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestSingle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{42})
	value, err := linq.Single(nums)
	assert.NoError(t, err)
	assert.Equal(t, 42, value)
}

func TestSingleEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	value, err := linq.Single(nums)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "enumerable is empty")
	assert.Equal(t, 0, value)
}

func TestSingleMultipleElements(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	value, err := linq.Single(nums)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "enumerable has more than one element")
	assert.Equal(t, 1, value)
}

func TestSingleOrDefault(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{42})
	value, err := linq.SingleOrDefault(nums, 999)
	assert.NoError(t, err)
	assert.Equal(t, 42, value)
}

func TestSingleOrDefaultEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	value, err := linq.SingleOrDefault(nums, 999)
	assert.NoError(t, err)
	assert.Equal(t, 999, value)
}

func TestSingleOrDefaultMultipleElements(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	value, err := linq.SingleOrDefault(nums, 999)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "enumerable has more than one element")
	assert.Equal(t, 1, value)
}

func TestSingleWithString(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]string{"hello"})
	value, err := linq.Single(nums)
	assert.NoError(t, err)
	assert.Equal(t, "hello", value)
}

func TestSingleOrDefaultWithString(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]string{})
	value, err := linq.SingleOrDefault(nums, "default")
	assert.NoError(t, err)
	assert.Equal(t, "default", value)
}
