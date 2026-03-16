package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestCount(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3, 4, 5})
	assert.Equal(t, 5, en.Count())

	en2 := enumerableslice.NewEnumerableSlice([]int{})
	assert.Equal(t, 0, en2.Count())

	en3 := enumerableslice.NewEnumerableSlice[int](nil)
	assert.Equal(t, 0, en3.Count())
}

func TestCountString(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]string{"a", "b", "c"})
	assert.Equal(t, 3, en.Count())
}

func TestCountSingleElement(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{42})
	assert.Equal(t, 1, en.Count())
}
