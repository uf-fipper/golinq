package linq

// 返回最大值
// ifMax: 判断新值是否比旧值大
func Max[T any](en IEnumerable[T], ifMax func(new, old T) bool) (value T, ok bool) {
	return MaxBy(en, func(val T) T { return val }, ifMax)
}

// 返回最大值
// ifMax: 判断新值是否比旧值大
func (en *Enumerable[T]) Max(ifMax func(new, old T) bool) (value T, ok bool) {
	return Max(en, ifMax)
}
