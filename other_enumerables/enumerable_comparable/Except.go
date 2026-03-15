package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

// 差集，只存在于 en1 中，但不存在于 en2 中
func (en1 *EnumerableComparable[T]) Except(en2 linq.IEnumerable[T]) *EnumerableComparable[T] {
	return AsComparable(linq.Except(en1, en2))
}
