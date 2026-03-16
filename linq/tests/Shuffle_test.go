package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestShuffle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Shuffle(nums).ToSlice()
	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5}, result)
	assert.Len(t, result, 5)
}

func TestShuffleEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Shuffle(nums).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestShuffleSingle(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{42})
	result := linq.Shuffle(nums).ToSlice()
	assert.Equal(t, []int{42}, result)
}

func TestShuffleString(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]string{"a", "b", "c"})
	result := linq.Shuffle(nums).ToSlice()
	assert.ElementsMatch(t, []string{"a", "b", "c"}, result)
	assert.Len(t, result, 3)
}

func TestShuffleDuplicateElements(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 1, 2, 2, 3, 3})
	result := linq.Shuffle(nums).ToSlice()
	assert.ElementsMatch(t, []int{1, 1, 2, 2, 3, 3}, result)
	assert.Len(t, result, 6)
}
