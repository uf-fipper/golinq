package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

// 交集，同时存在于两个集合中的元素
func (en1 *EnumerableComparable[T]) Intersect(en2 linq.IEnumerable[T]) *EnumerableComparable[T] {
	return AsComparable(linq.Intersect(en1, en2))
}
