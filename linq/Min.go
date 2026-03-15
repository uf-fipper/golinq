package linq

// 返回最小值
// ifMin: 判断新值是否比旧值小
func Min[T any](en IEnumerable[T], ifMin func(new, old T) bool) (value T, ok bool) {
	return MinBy(en, func(val T) T { return val }, ifMin)
}

// 返回最小值
// ifMin: 判断新值是否比旧值小
func (en *Enumerable[T]) Min(ifMin func(new, old T) bool) (value T, ok bool) {
	return Min(en, ifMin)
}
