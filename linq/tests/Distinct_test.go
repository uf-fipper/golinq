package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestDistinctBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 2, 3, 3, 3})
	result := linq.Distinct(nums).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestDistinctNoDuplicates(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Distinct(nums).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestDistinctEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Distinct(nums).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestDistinctString(t *testing.T) {
	strs := linq.NewEnumerableFromSlice([]string{"a", "b", "a", "c", "b"})
	result := linq.Distinct(strs).ToSlice()
	assert.Equal(t, []string{"a", "b", "c"}, result)
}
