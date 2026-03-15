package linq

// 返回最大值
// ifMax: 判断新值是否比旧值大
func MaxBy[T any, K any](
	en IEnumerable[T],
	selector func(val T) K,
	ifMax func(new, old K) bool,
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
		if ifMax(newKey, oldKey) {
			value = v
			oldKey = newKey
		}
	}
	return
}
