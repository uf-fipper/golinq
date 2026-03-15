package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

// 导出为 HashSet
func (en *EnumerableComparable[T]) ToHashSet() linq.HashSet[T] {
	return linq.ToHashSet(en, func(x T) T { return x })
}

// 导出为 HashSet
func (en *EnumerableComparable[T]) ToHashSetWithCap(cap int) linq.HashSet[T] {
	return linq.ToHashSetWithCap(en, func(x T) T { return x }, cap)
}
