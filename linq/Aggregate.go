package linq

func Aggregate[T any, TAccumulate any](
	en IEnumerable[T],
	seed TAccumulate,
	accumulator func(acc TAccumulate, val T) TAccumulate,
) TAccumulate {
	acc := seed
	for v := range en.GetIter() {
		acc = accumulator(acc, v)
	}
	return acc
}

func (en *Enumerable[T]) Aggregate(seed T, accumulator func(T, T) T) T {
	return Aggregate(en, seed, accumulator)
}
