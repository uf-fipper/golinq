package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

func (en *EnumerableComparable[T]) Union(en2 linq.IEnumerable[T]) *EnumerableComparable[T] {
	return AsComparable(linq.Union(en, en2))
}
