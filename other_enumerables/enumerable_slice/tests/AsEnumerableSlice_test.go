package enumerableslicetests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"
	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestAsEnumerableSlice(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	en2 := enumerableslice.AsEnumerableSlice(en)
	assert.Same(t, en, en2)
}

func TestAsEnumerableSliceFromEnumerable(t *testing.T) {
	en := linq.NewEnumerableFromSlice([]int{1, 2, 3})
	en2 := enumerableslice.AsEnumerableSlice(en)
	result := en2.ToSlice()
	assert.Equal(t, []int{1, 2, 3}, result)
}

func TestAsEnumerableSliceMethod(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	en2 := en.AsEnumerableSlice()
	assert.Same(t, en, en2)
}
