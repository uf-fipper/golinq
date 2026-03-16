package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestAggregateByBasic(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.AggregateBy(nums,
		func(n int) int { return n % 2 },                // key selector
		func(k int) int { return 0 },                    // seed selector
		func(acc int, val int) int { return acc + val }, // accumulator
	)
	var kvs []T2[int, int]
	for key, val := range result.GetIter2() {
		kvs = append(kvs, ToT2(key, val))
	}
	// 遍历顺序按首次出现的 key：1 (奇数), 0 (偶数)
	assert.Equal(t, []T2[int, int]{
		{1, 9}, // 1 + 3 + 5 = 9
		{0, 6}, // 2 + 4 = 6
	}, kvs)
}

func TestAggregateByCount(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{1, 2, 3, 4, 5})
	result := linq.AggregateBy(nums,
		func(n int) int { return n % 2 },
		func(k int) int { return 0 },
		func(acc int, val int) int { return acc + 1 },
	)
	var kvs []T2[int, int]
	for key, val := range result.GetIter2() {
		kvs = append(kvs, ToT2(key, val))
	}
	// 遍历顺序按首次出现的 key：1 (奇数), 0 (偶数)
	assert.Equal(t, []T2[int, int]{
		{1, 3}, // 3个奇数
		{0, 2}, // 2个偶数
	}, kvs)
}

func TestAggregateByEmpty(t *testing.T) {
	nums := linq.NewEnumerableFromSlice([]int{})
	result := linq.AggregateBy(nums,
		func(n int) int { return n % 2 },
		func(k int) int { return 0 },
		func(acc int, val int) int { return acc + val },
	)
	count := 0
	for range result.GetIter2() {
		count++
	}
	assert.Equal(t, 0, count)
}
