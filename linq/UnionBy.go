package linq

import "iter"

func UnionBy[T any, K comparable](
	en1, en2 IEnumerable[T],
	keySelector KeySelector[T, K],
) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			set := NewHashSet[K]()

			// 辅助函数：尝试输出唯一值
			outputUnique := func(en IEnumerable[T]) bool {
				for v := range en.GetIter() {
					key := keySelector(v)
					if !set.Contains(key) {
						set.Add(key)
						if !yield(v) {
							return false
						}
					}
				}
				return true
			}

			if !outputUnique(en1) {
				return
			}
			outputUnique(en2)
		}
	})
}
