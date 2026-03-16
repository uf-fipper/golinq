package linq

// 导出为map
func ToMap[T any, K comparable, V any](
	en IEnumerable[T],
	keySelector func(obj T) K,
	valueSelector func(obj T) V,
) map[K]V {
	if c, ok := en.(ICollection[T]); ok {
		return ToMapWithCap(en, keySelector, valueSelector, c.Len())
	}
	return ToMapWithCap(en, keySelector, valueSelector, 0)
}

func ToMapWithCap[T any, K comparable, V any](
	en IEnumerable[T],
	keySelector func(T) K,
	valueSelector func(T) V,
	cap int,
) map[K]V {
	result := make(map[K]V, cap)
	for t := range en.GetIter() {
		k := keySelector(t)
		v := valueSelector(t)
		result[k] = v
	}
	return result
}
