package enumerablecomparable

import "github.com/uf-fipper/golinq/linq"

func (en *EnumerableComparable[T]) AggregateBySelfT(
	selector func(T) T,
	seedSelector func(T) T,
	accumulator func(T, T) T,
) *linq.Enumerable2[T, T] {
	return linq.AggregateBy(en, selector, seedSelector, accumulator)
}
