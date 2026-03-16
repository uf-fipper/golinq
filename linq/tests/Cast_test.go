package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestCastBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]any{1, 2, 3})
	result := linq.Cast[any, int](nums)
	count := 0
	for v, ok := range result.GetIter2() {
		count++
		assert.True(t, ok)
		_ = v
	}
	assert.Equal(t, 3, count)
}

func TestCastMixed(t *testing.T) {
	mixed := linq.NewEnumerableFromSlice([]any{1, "hello", 3})
	result := linq.Cast[any, int](mixed)
	var successCount, failCount int
	for _, ok := range result.GetIter2() {
		if ok {
			successCount++
		} else {
			failCount++
		}
	}
	assert.Greater(t, failCount, 0)
}
