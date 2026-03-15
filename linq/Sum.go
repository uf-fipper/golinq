package linq

func Sum[T Number](en IEnumerable[T]) T {
	return Aggregate(en, 0, func(acc T, val T) T { return acc + val })
}
