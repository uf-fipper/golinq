package linq

import "iter"

func GroupBy[T any, K comparable, V any](
	en IEnumerable[T],
	keySelector func(item T) K,
	valueSelector func(item T) V,
) *GroupEnumerable[T, K, V] {
	groupByEnumerable := &GroupEnumerable[T, K, V]{
		source:        en,
		keySelector:   keySelector,
		valueSelector: valueSelector,
	}
	sourceEnumerable := NewEnumerable(func() iter.Seq[*Grouping[K, V]] {
		return func(yield func(*Grouping[K, V]) bool) {
			lookup := groupByEnumerable.ToLookup()
			for v := range lookup.GetIter() {
				if !yield(v) {
					return
				}
			}
		}
	})
	groupByEnumerable.Enumerable = *sourceEnumerable
	return groupByEnumerable
}

type GroupEnumerable[T any, K comparable, V any] struct {
	Enumerable[*Grouping[K, V]]

	source        IEnumerable[T]
	keySelector   func(item T) K
	valueSelector func(item T) V
}

func (en *GroupEnumerable[T, K, V]) ToLookup() *Lookup[K, V] {
	precap := 0
	if c, ok := en.source.(ICollection[T]); ok {
		precap = c.Len()
	}
	return ToLookupWithCap(en.source, en.keySelector, en.valueSelector, precap)
}

func (en *GroupEnumerable[T, K, V]) ToEnumerable2() *Enumerable2[K, *Enumerable[V]] {
	return NewEnumerable2(func() iter.Seq[Tuple2[K, *Enumerable[V]]] {
		return func(yield func(Tuple2[K, *Enumerable[V]]) bool) {
			for item := range en.GetIter() {
				key := item.key
				if !yield(ToTuple2(key, item.AsEnumerable())) {
					return
				}
			}
		}
	})
}
