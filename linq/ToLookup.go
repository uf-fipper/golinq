package linq

// ToLookup 根据指定的键选择器函数将元素分组到 Lookup 中
// 参考 C# LINQ 的 ToLookup 方法
func ToLookup[T any, K comparable, V any](
	en IEnumerable[T],
	keySelector func(T) K,
	valueSelector func(T) V,
) *Lookup[K, V] {
	precap := 0
	if c, ok := en.(ICollection[T]); ok {
		precap = c.Len()
	}
	return ToLookupWithCap(en, keySelector, valueSelector, precap)
}

// ToLookupWithCap 根据指定的键选择器函数将元素分组到 Lookup 中
// 使用指定容量预分配 map，提高性能
func ToLookupWithCap[T any, K comparable, V any](
	en IEnumerable[T],
	keySelector func(T) K,
	valueSelector func(T) V,
	cap int,
) *Lookup[K, V] {
	lookup := newLookupWithCap[K, V](cap)
	for v := range en.GetIter() {
		key := keySelector(v)
		val := valueSelector(v)
		lookup.add(key, val)
	}
	return lookup
}
