package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestRange0(t *testing.T) {
	r := linq.Range(0, 4)
	assert.Equal(t, r.ToSlice(), []int{0, 1, 2, 3})
}

func TestRange1(t *testing.T) {
	r := linq.Range(1, 4)
	assert.Equal(t, r.ToSlice(), []int{1, 2, 3, 4})
}

func TestRangeNegative(t *testing.T) {
	r := linq.Range(-1, 4)
	assert.Equal(t, r.ToSlice(), []int{-1, 0, 1, 2})
}

func TestRangeZeroCount(t *testing.T) {
	r := linq.Range(1, 0)
	assert.Equal(t, r.ToSlice(), []int{})
}

func TestRangeNegativeCount(t *testing.T) {
	r := linq.Range(1, -4)
	assert.Equal(t, r.ToSlice(), []int{})
}

func TestRangeUnsigned(t *testing.T) {
	r := linq.Range[uint](1, 4)
	assert.Equal(t, r.ToSlice(), []uint{1, 2, 3, 4})
}

func TestRangeUnsignedOverFlow(t *testing.T) {
	r := linq.Range[uint8](250, 10)
	assert.Equal(t, r.ToSlice(), []uint8{250, 251, 252, 253, 254, 255, 0, 1, 2, 3})
}
