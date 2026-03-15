package enumerablecomparable

import "golinq/linq"

func (en *EnumerableComparable[T]) Distinct() *EnumerableComparable[T] {
	return AsComparable(linq.Distinct(en))
}
