package linq

import "iter"

func Skip[T any](en IEnumerable[T], count int) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			next, stop := iter.Pull(en.GetIter())
			defer stop()
			for range count {
				_, ok := next()
				if !ok {
					return
				}
			}
			for v, ok := next(); ok; v, ok = next() {
				if !yield(v) {
					return
				}
			}
		}
	})
}

func (en *Enumerable[T]) Skip(count int) *Enumerable[T] {
	return Skip(en, count)
}
