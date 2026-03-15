package linq

// 差集，只存在于 en1 中，但不存在于 en2 中
func Except[T comparable](en1 IEnumerable[T], en2 IEnumerable[T]) *Enumerable[T] {
	return ExceptBy(en1, en2, GetSelf)
}
