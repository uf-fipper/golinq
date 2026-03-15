package linq

import "iter"

// 类型断言，将类型T转换成类型R
// 如果失败，可以使用result.GetIter2()的第二个参数判断
func Cast[T any, R any](en IEnumerable[T]) *Enumerable2[R, bool] {
	return NewEnumerable2(func() iter.Seq[Tuple2[R, bool]] {
		return func(yield func(Tuple2[R, bool]) bool) {
			for v := range en.GetIter() {
				r, ok := any(v).(R)
				if !yield(ToTuple2(r, ok)) {
					return
				}
			}
		}
	})
}
