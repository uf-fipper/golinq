package enumerablecomparable

import "golinq/linq"

func (en *EnumerableComparable[T]) SequenceEqual(other linq.IEnumerable[T]) bool {
	return linq.SequenceEqual(en, other)
}
