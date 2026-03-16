package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestSumBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Sum(nums)
	assert.Equal(t, 15, result)
}

func TestSumEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Sum(nums)
	assert.Equal(t, 0, result)
}

func TestSumSingle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{42})
	result := linq.Sum(nums)
	assert.Equal(t, 42, result)
}

func TestSumNegative(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{-1, -2, -3})
	result := linq.Sum(nums)
	assert.Equal(t, -6, result)
}

func TestSumFloat(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]float64{1.5, 2.5, 3.0})
	result := linq.Sum(nums)
	assert.Equal(t, 7.0, result)
}
