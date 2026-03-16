package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestChunk(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	result := linq.Chunk(nums, 3).ToSlice()
	assert.Equal(t, 4, len(result))
	assert.Equal(t, []int{1, 2, 3}, result[0])
	assert.Equal(t, []int{4, 5, 6}, result[1])
	assert.Equal(t, []int{7, 8, 9}, result[2])
	assert.Equal(t, []int{10}, result[3])
}

func TestChunkExactMultiple(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5, 6})
	result := linq.Chunk(nums, 3).ToSlice()
	assert.Equal(t, 2, len(result))
	assert.Equal(t, []int{1, 2, 3}, result[0])
	assert.Equal(t, []int{4, 5, 6}, result[1])
}

func TestChunkEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.Chunk(nums, 3).ToSlice()
	assert.Equal(t, 0, len(result))
}

func TestChunkSizeOne(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.Chunk(nums, 1).ToSlice()
	assert.Equal(t, 5, len(result))
	assert.Equal(t, []int{1}, result[0])
	assert.Equal(t, []int{2}, result[1])
	assert.Equal(t, []int{3}, result[2])
	assert.Equal(t, []int{4}, result[3])
	assert.Equal(t, []int{5}, result[4])
}

func TestChunkLargerThanCount(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	result := linq.Chunk(nums, 10).ToSlice()
	assert.Equal(t, 1, len(result))
	assert.Equal(t, []int{1, 2, 3}, result[0])
}

func TestChunkString(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]string{"a", "b", "c", "d", "e"})
	result := linq.Chunk(nums, 2).ToSlice()
	assert.Equal(t, 3, len(result))
	assert.Equal(t, []string{"a", "b"}, result[0])
	assert.Equal(t, []string{"c", "d"}, result[1])
	assert.Equal(t, []string{"e"}, result[2])
}

func TestChunkSingleElement(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{42})
	result := linq.Chunk(nums, 3).ToSlice()
	assert.Equal(t, 1, len(result))
	assert.Equal(t, []int{42}, result[0])
}

func TestChunkLargeSize(t *testing.T) {
	nums := linq.Range(1, 100)
	result := linq.Chunk(nums, 20).ToSlice()
	assert.Equal(t, 5, len(result))
	assert.Equal(t, 20, len(result[0]))
	assert.Equal(t, 20, len(result[1]))
	assert.Equal(t, 20, len(result[2]))
	assert.Equal(t, 20, len(result[3]))
	assert.Equal(t, 20, len(result[4]))
}
