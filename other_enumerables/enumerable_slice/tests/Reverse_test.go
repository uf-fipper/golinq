package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestReverse(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3, 4, 5})
	result := en.Reverse().ToSlice()
	assert.Equal(t, []int{5, 4, 3, 2, 1}, result)
}

func TestReverseEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	result := en.Reverse().ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestReverseSingle(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{42})
	result := en.Reverse().ToSlice()
	assert.Equal(t, []int{42}, result)
}

func TestReverseString(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]string{"a", "b", "c"})
	result := en.Reverse().ToSlice()
	assert.Equal(t, []string{"c", "b", "a"}, result)
}

func TestReverseDuplicateElements(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 2, 3})
	result := en.Reverse().ToSlice()
	assert.Equal(t, []int{3, 2, 2, 1}, result)
}
