package linq

import "iter"

func Concat[T any](en1, en2 IEnumerable[T]) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			// 先走第一个
			for v := range en1.GetIter() {
				if !yield(v) {
					return
				}
			}
			// 再走第二个
			for v := range en2.GetIter() {
				if !yield(v) {
					return
				}
			}
		}
	})
}

func (en *Enumerable[T]) Concat(en2 IEnumerable[T]) *Enumerable[T] {
	return Concat(en, en2)
}
