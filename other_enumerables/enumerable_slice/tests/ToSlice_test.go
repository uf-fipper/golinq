package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestToSlice(t *testing.T) {
	slice := []int{1, 2, 3}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()

	assert.Equal(t, []int{1, 2, 3}, result)
	assert.NotSame(t, &slice[0], &result[0])
}

func TestToSliceEmpty(t *testing.T) {
	slice := []int{}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()

	assert.Equal(t, []int{}, result)
	assert.NotSame(t, &slice, &result)
}

func TestToSliceString(t *testing.T) {
	slice := []string{"a", "b", "c"}
	en := enumerableslice.NewEnumerableSlice(slice)
	result := en.ToSlice()

	assert.Equal(t, []string{"a", "b", "c"}, result)
	assert.NotSame(t, &slice[0], &result[0])
}

func TestToSliceCloneIndependence(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	result := en.ToSlice()

	result[0] = 999
	original := en.ToSlice()
	assert.Equal(t, []int{1, 2, 3}, original)
}
