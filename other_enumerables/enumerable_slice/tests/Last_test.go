package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestLast(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	value, ok := en.Last()
	assert.True(t, ok)
	assert.Equal(t, 3, value)
}

func TestLastEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	value, ok := en.Last()
	assert.False(t, ok)
	assert.Equal(t, 0, value)
}

func TestLastNil(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice[int](nil)
	value, ok := en.Last()
	assert.False(t, ok)
	assert.Equal(t, 0, value)
}

func TestLastOrDefault(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	value := en.LastOrDefault(999)
	assert.Equal(t, 3, value)
}

func TestLastOrDefaultEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	value := en.LastOrDefault(999)
	assert.Equal(t, 999, value)
}

func TestLastOrDefaultWithString(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]string{"a", "b", "c"})
	value := en.LastOrDefault("default")
	assert.Equal(t, "c", value)
}

func TestLastOrDefaultEmptyString(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]string{})
	value := en.LastOrDefault("default")
	assert.Equal(t, "default", value)
}
