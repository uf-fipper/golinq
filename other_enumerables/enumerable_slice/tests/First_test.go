package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"

	"github.com/stretchr/testify/assert"
)

func TestFirst(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	value, ok := en.First()
	assert.True(t, ok)
	assert.Equal(t, 1, value)
}

func TestFirstEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	value, ok := en.First()
	assert.False(t, ok)
	assert.Equal(t, 0, value)
}

func TestFirstNil(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice[int](nil)
	value, ok := en.First()
	assert.False(t, ok)
	assert.Equal(t, 0, value)
}

func TestFirstOrDefault(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{1, 2, 3})
	value := en.FirstOrDefault(999)
	assert.Equal(t, 1, value)
}

func TestFirstOrDefaultEmpty(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]int{})
	value := en.FirstOrDefault(999)
	assert.Equal(t, 999, value)
}

func TestFirstOrDefaultWithString(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]string{"a", "b", "c"})
	value := en.FirstOrDefault("default")
	assert.Equal(t, "a", value)
}

func TestFirstOrDefaultEmptyString(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice([]string{})
	value := en.FirstOrDefault("default")
	assert.Equal(t, "default", value)
}
