package linq

func Order[T any](
	en IEnumerable[T],
	compare Compare[T],
) *OrderEnumerable[T] {
	return orderByAny(
		en,
		func(t T) any { return t },
		func(left, right any) int { return compare(left.(T), right.(T)) },
	)
}

func OrderDescending[T any](
	en IEnumerable[T],
	compare Compare[T],
) *OrderEnumerable[T] {
	return orderByAny(
		en,
		func(t T) any { return t },
		func(left, right any) int { return compare(right.(T), left.(T)) },
	)
}

// 同 OrderBySelf
func (en *Enumerable[T]) Order(compare Compare[T]) *OrderEnumerable[T] {
	return Order(en, compare)
}
