package linq

// 判断集合中是否包含某个元素
func Contains[T comparable](en IEnumerable[T], value T) bool {
	return Any(en, func(v T) bool {
		return v == value
	})
}
