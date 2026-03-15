package linq

// 必须所有条件都为true才返回true
func All[T any](en IEnumerable[T], predicate func(T) bool) bool {
	for v := range en.GetIter() {
		if !predicate(v) {
			return false
		}
	}
	return true
}

// 必须所有条件都为true才返回true
func (en *Enumerable[T]) All(predicate func(T) bool) bool {
	return All(en, predicate)
}
