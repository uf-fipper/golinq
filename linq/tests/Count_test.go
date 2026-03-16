package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestCountBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	count := linq.Count(nums)
	assert.Equal(t, 5, count)
}

func TestCountEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	count := linq.Count(nums)
	assert.Equal(t, 0, count)
}

func TestCountSingle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1})
	count := linq.Count(nums)
	assert.Equal(t, 1, count)
}

func TestCountMethod(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	count := nums.Count()
	assert.Equal(t, 3, count)
}
