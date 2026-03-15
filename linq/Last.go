package linq

func Last[T any](en IEnumerable[T]) (value T, ok bool) {
	for v := range en.GetIter() {
		value = v
		ok = true
	}
	return
}

func LastOrDefault[T any](en IEnumerable[T], defaultValue T) (value T) {
	value, ok := Last(en)
	if !ok {
		value = defaultValue
	}
	return
}
