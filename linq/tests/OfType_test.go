package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestOfTypeBasic(t *testing.T) {
	mixed := linq.NewEnumerableFromSlice([]any{1, "hello", 3, "world"})
	result := linq.OfType[any, int](mixed).ToSlice()
	assert.Equal(t, []int{1, 3}, result)
}

func TestOfTypeString(t *testing.T) {
	mixed := linq.NewEnumerableFromSlice([]any{1, "hello", 3, "world"})
	result := linq.OfType[any, string](mixed).ToSlice()
	assert.Equal(t, []string{"hello", "world"}, result)
}

func TestOfTypeEmpty(t *testing.T) {
	mixed := linq.NewEnumerableFromSlice([]any{})
	result := linq.OfType[any, int](mixed).ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestOfTypeNoMatch(t *testing.T) {
	mixed := linq.NewEnumerableFromSlice([]any{"hello", "world"})
	result := linq.OfType[any, int](mixed).ToSlice()
	assert.Equal(t, []int{}, result)
}
