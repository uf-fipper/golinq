package linq

import (
	"iter"
	"math/rand/v2"
)

func Shuffle[T any](en IEnumerable[T]) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			slice := ToSlice(en)
			// 使用 rand.Shuffle
			rand.Shuffle(len(slice), func(i, j int) {
				slice[i], slice[j] = slice[j], slice[i]
			})
			for _, v := range slice {
				if !yield(v) {
					return
				}
			}
		}
	})
}

func (en *Enumerable[T]) Shuffle() *Enumerable[T] {
	return Shuffle(en)
}
