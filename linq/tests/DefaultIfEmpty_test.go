package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestDefaultIfEmptyBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.DefaultIfEmpty(nums, 0).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestDefaultIfEmptyEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.DefaultIfEmpty(nums, 0).ToSlice()
	assert.Equal(t, []int{0}, result)
}

func TestDefaultIfEmptyString(t *testing.T) {
	strs := linq.NewEnumerableFromSlice([]string{})
	result := linq.DefaultIfEmpty(strs, "default").ToSlice()
	assert.Equal(t, []string{"default"}, result)
}
