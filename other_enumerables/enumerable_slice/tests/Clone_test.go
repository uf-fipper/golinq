package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestNewEnumerableSliceClone(t *testing.T) {
	slice := []int{1, 2, 3}
	en := enumerableslice.NewEnumerableSliceClone(slice)
	en2 := enumerableslice.NewEnumerableSlice(slice)

	slice[0] = 999
	result1 := en.ToSlice()
	result2 := en2.ToSlice()

	assert.Equal(t, []int{1, 2, 3}, result1)
	assert.Equal(t, []int{999, 2, 3}, result2)
}

func TestCloneSlice(t *testing.T) {
	slice := []int{1, 2, 3}
	cloned := enumerableslice.CloneSlice(slice)

	cloned[0] = 999
	assert.Equal(t, []int{1, 2, 3}, slice)
	assert.Equal(t, []int{999, 2, 3}, cloned)
}

func TestCloneSliceEmpty(t *testing.T) {
	slice := []int{}
	cloned := enumerableslice.CloneSlice(slice)
	assert.Equal(t, []int{}, slice)
	assert.Equal(t, []int{}, cloned)
}

func TestCloneSliceString(t *testing.T) {
	slice := []string{"a", "b", "c"}
	cloned := enumerableslice.CloneSlice(slice)

	cloned[0] = "x"
	assert.Equal(t, []string{"a", "b", "c"}, slice)
	assert.Equal(t, []string{"x", "b", "c"}, cloned)
}
