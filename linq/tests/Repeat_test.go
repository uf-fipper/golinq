package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestRepeat(t *testing.T) {
	en := linq.Repeat(42, 5)
	result := en.ToSlice()
	assert.Equal(t, []int{42, 42, 42, 42, 42}, result)
}

func TestRepeatZero(t *testing.T) {
	en := linq.Repeat(42, 0)
	result := en.ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestRepeatString(t *testing.T) {
	en := linq.Repeat("hello", 3)
	result := en.ToSlice()
	assert.Equal(t, []string{"hello", "hello", "hello"}, result)
}

func TestRepeatNegative(t *testing.T) {
	en := linq.Repeat(42, -1)
	result := en.ToSlice()
	assert.Equal(t, []int{}, result)
}

func TestRepeatSingle(t *testing.T) {
	en := linq.Repeat(1, 1)
	result := en.ToSlice()
	assert.Equal(t, []int{1}, result)
}
