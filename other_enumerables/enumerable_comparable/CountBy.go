package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

func (en *EnumerableComparable[T]) CountBySelf() *linq.Enumerable2[T, int] {
	return linq.CountBy(en, linq.GetSelf)
}
