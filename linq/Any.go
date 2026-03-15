package linq

// 只要有一个判断为true，就返回true
func Any[T any](en IEnumerable[T], predicate func(T) bool) bool {
	for v := range en.GetIter() {
		if predicate(v) {
			return true
		}
	}
	return false
}

// 判断集合是否存在元素，等同于linq中的Any()
func HasElement[T any](en IEnumerable[T]) bool {
	for range en.GetIter() {
		return true
	}
	return false
}

// 只要有一个判断为true，就返回true
func (en *Enumerable[T]) Any(predicate func(T) bool) bool {
	return Any(en, predicate)
}
