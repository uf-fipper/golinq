package linq

// 返回最小值
// ifMin: 判断新值是否比旧值小
func MinBy[T any, K any](
	en IEnumerable[T],
	selector func(val T) K,
	ifMin func(new, old K) bool,
) (value T, ok bool) {
	var oldKey K
	for v := range en.GetIter() {
		if !ok {
			value = v
			oldKey = selector(v)
			ok = true
			continue
		}
		newKey := selector(v)
		if ifMin(newKey, oldKey) {
			value = v
			oldKey = newKey
		}
	}
	return
}
