package enumerablecomparable

import "golinq/linq"

// 判断集合中是否包含某个元素
func (en *EnumerableComparable[T]) Contains(value T) bool {
	return linq.Any(en, func(v T) bool {
		return v == value
	})
}
