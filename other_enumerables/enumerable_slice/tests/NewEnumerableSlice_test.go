package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestNewEnumerableSlice(t *testing.T) {
	slice := []int{1, 2, 3, 4, 5}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
}

func TestNewEnumerableSliceEmpty(t *testing.T) {
	slice := []int{}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestNewEnumerableSliceString(t *testing.T) {
	slice := []string{"a", "b", "c"}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()
	assert.Equal(t, []string{"a", "b", "c"}, result)
}

func TestNewEnumerableSliceSingleElement(t *testing.T) {
	slice := []int{42}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()
	assert.Equal(t, []int{42}, result)
}
