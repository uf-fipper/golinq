package linq

func ToSlice[T any](en IEnumerable[T]) []T {
	if c, ok := en.(ICollection[T]); ok {
		return ToSliceWithCap(en, c.Len())
	}
	return ToSliceWithCap(en, 0)
}

func ToSliceWithCap[T any](en IEnumerable[T], cap int) []T {
	result := make([]T, 0, cap)
	for v := range en.GetIter() {
		result = append(result, v)
	}
	return result
}

func (en *Enumerable[T]) ToSlice() []T {
	return ToSlice(en)
}

func (en *Enumerable[T]) ToSliceWithCap(cap int) []T {
	return ToSliceWithCap(en, cap)
}
