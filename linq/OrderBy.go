package linq

import (
	"iter"
	"sort"
)

func orderByAny[T any](
	en IEnumerable[T],
	keySelector func(obj T) any,
	compare Compare[any],
) *OrderEnumerable[T] {
	compares := []OrderCompare[T, any]{
		{
			keySelector: keySelector,
			compare:     compare,
		},
	}
	result := &OrderEnumerable[T]{
		source:   en,
		compares: compares,
	}
	result.Enumerable = *NewEnumerable(result.GetIter)
	return result
}

func thenByAny[T any](
	en *OrderEnumerable[T],
	keySelector func(obj T) any,
	compare Compare[any],
) *OrderEnumerable[T] {
	newEn := &OrderEnumerable[T]{
		source: en.source,
		compares: append(en.compares, OrderCompare[T, any]{
			keySelector: keySelector,
			compare:     compare,
		}),
	}
	newEn.Enumerable = *NewEnumerable(newEn.GetIter)
	return newEn
}

func OrderBy[T any, K any](
	en IEnumerable[T],
	keySelector func(obj T) K,
	compare Compare[K],
) *OrderEnumerable[T] {
	return orderByAny(
		en,
		func(t T) any { return keySelector(t) },
		func(left, right any) int { return compare(left.(K), right.(K)) },
	)
}

func OrderByDescending[T any, K any](
	en IEnumerable[T],
	keySelector func(obj T) K,
	compare Compare[K],
) *OrderEnumerable[T] {
	return orderByAny(
		en,
		func(t T) any { return keySelector(t) },
		func(left, right any) int { return compare(right.(K), left.(K)) },
	)
}

func ThenBy[T any, K any](
	en *OrderEnumerable[T],
	keySelector func(obj T) K,
	compare Compare[K],
) *OrderEnumerable[T] {
	return thenByAny(
		en,
		func(t T) any { return keySelector(t) },
		func(left, right any) int { return compare(left.(K), right.(K)) },
	)
}

func ThenByDescending[T any, K any](
	en *OrderEnumerable[T],
	keySelector func(obj T) K,
	compare Compare[K],
) *OrderEnumerable[T] {
	return thenByAny(
		en,
		func(t T) any { return keySelector(t) },
		func(left, right any) int { return compare(right.(K), left.(K)) },
	)
}

type OrderCompare[T any, K any] struct {
	keySelector func(T) K
	compare     Compare[K]
}

type OrderEnumerable[T any] struct {
	Enumerable[T]

	source   IEnumerable[T]
	compares []OrderCompare[T, any]
}

func (en *OrderEnumerable[T]) GetIter() iter.Seq[T] {
	return func(yield func(T) bool) {
		list := ToSlice(en.source)
		sort.SliceStable(list, func(i, j int) bool {
			for _, compare := range en.compares {
				leftKey := compare.keySelector(list[i])
				rightKey := compare.keySelector(list[j])
				if compare.compare(leftKey, rightKey) < 0 {
					return true
				}
				if compare.compare(leftKey, rightKey) > 0 {
					return false
				}
			}
			// 最后如果相等
			return true
		})
		for _, item := range list {
			if !yield(item) {
				return
			}
		}
	}
}

func (en *Enumerable[T]) OrderBySelf(compare Compare[T]) *OrderEnumerable[T] {
	return orderByAny(
		en,
		func(obj T) any { return obj },
		func(left, right any) int { return compare(left.(T), right.(T)) },
	)
}

func (en *OrderEnumerable[T]) ThenBySelf(compare Compare[T]) *OrderEnumerable[T] {
	return orderByAny(
		en,
		func(obj T) any { return obj },
		func(left, right any) int { return compare(left.(T), right.(T)) },
	)
}
