package linq

func Count[T any](en IEnumerable[T]) int {
	if c, ok := en.(ICollection[T]); ok {
		return c.Len()
	}
	result := 0
	for range en.GetIter() {
		result++
	}
	return result
}

func (en *Enumerable[T]) Count() int {
	return Count(en)
}
