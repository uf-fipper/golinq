package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestInfiniteSequenceBasic(t *testing.T) {
	seq := linq.InfiniteSequence(1, 1)
	result := linq.Take(seq, 5).ToSlice()
	assert.Equal(t, []int{1, 2, 3, 4, 5}, result)
}

func TestInfiniteSequenceWithStep(t *testing.T) {
	seq := linq.InfiniteSequence(0, 2)
	result := linq.Take(seq, 5).ToSlice()
	assert.Equal(t, []int{0, 2, 4, 6, 8}, result)
}

func TestInfiniteSequenceNegative(t *testing.T) {
	seq := linq.InfiniteSequence(-5, 1)
	result := linq.Take(seq, 3).ToSlice()
	assert.Equal(t, []int{-5, -4, -3}, result)
}

func TestInfiniteSequenceUint(t *testing.T) {
	seq := linq.InfiniteSequence[uint](1, 1)
	result := linq.Take(seq, 5).ToSlice()
	assert.Equal(t, []uint{1, 2, 3, 4, 5}, result)
}

func TestInfiniteSequenceOverFlow(t *testing.T) {
	// 测试 uint8 类型的溢出情况
	seq := linq.InfiniteSequence[uint8](250, 2)
	result := linq.Take(seq, 10).ToSlice()
	assert.Equal(t, []uint8{250, 252, 254, 0, 2, 4, 6, 8, 10, 12}, result)
}
