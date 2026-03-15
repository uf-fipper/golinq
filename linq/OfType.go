package linq

import "iter"

// 只迭代符合类型R的元素
func OfType[T any, R any](en IEnumerable[T]) *Enumerable[R] {
	return NewEnumerable(func() iter.Seq[R] {
		return func(yield func(R) bool) {
			for v, ok := range Cast[T, R](en).GetIter2() {
				if !ok {
					continue
				}
				if !yield(v) {
					return
				}
			}
		}
	})
}
