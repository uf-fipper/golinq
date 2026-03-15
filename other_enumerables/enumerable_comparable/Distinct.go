package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

func (en *EnumerableComparable[T]) Distinct() *EnumerableComparable[T] {
	return AsComparable(linq.Distinct(en))
}
