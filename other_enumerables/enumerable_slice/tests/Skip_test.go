package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestSkip(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3, 4, 5})
	result := en.Skip(2).ToSlice()
	assert.Equal(t, []int{3, 4, 5}, result)
}

func TestSkipZero(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Skip(0).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestSkipAll(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Skip(3).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSkipMoreThanCount(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Skip(5).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSkipEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	result := en.Skip(1).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestSkipNegative(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.Skip(-1).ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}
