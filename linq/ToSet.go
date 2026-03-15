package linq

// 导出为 HashSet
func ToHashSet[T any, K comparable](en IEnumerable[T], selector func(T) K) HashSet[K] {
	return ToMap(en, selector, func(T) struct{} { return struct{}{} })
}

// 导出为 HashSet
func ToHashSetWithCap[T any, K comparable](en IEnumerable[T], selector func(T) K, cap int) HashSet[K] {
	return ToMapWithCap(en, selector, func(T) struct{} { return struct{}{} }, cap)
}
