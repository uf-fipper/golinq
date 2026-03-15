package linq

import "iter"

func Range[T Integer](start T, count T) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			// 为了保证start+count溢出时也能正常获取，这里每次都使用start+i
			for i := T(0); i < count; i++ {
				if !yield(start + i) {
					break
				}
			}
		}
	})
}
