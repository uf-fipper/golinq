package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestTake(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3, 4, 5})
	result := en.Take(3).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestTakeZero(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Take(0).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestTakeAll(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Take(3).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestTakeMoreThanCount(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Take(5).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestTakeEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	result := en.Take(1).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestTakeNegative(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Take(-1).ToSlice()
	assert.Equal(t, []int{}, result)
}
