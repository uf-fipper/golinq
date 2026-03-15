package linq

import "iter"

func Zip[T1 any, T2 any, T3 any](
	en1 IEnumerable[T1],
	en2 IEnumerable[T2],
	selector func(T1, T2) T3,
) *Enumerable[T3] {
	return NewEnumerable(func() iter.Seq[T3] {
		return func(yield func(T3) bool) {
			next1, stop1 := iter.Pull(en1.GetIter())
			defer stop1()
			next2, stop2 := iter.Pull(en2.GetIter())
			defer stop2()
			for {
				v1, ok1 := next1()
				v2, ok2 := next2()
				if !ok1 && !ok2 {
					return
				}
				if !ok1 || !ok2 {
					return
				}
				v := selector(v1, v2)
				if !yield(v) {
					return
				}
			}
		}
	})
}

func ZipToSeq2[T1 any, T2 any](en1 IEnumerable[T1], en2 IEnumerable[T2]) *Enumerable2[T1, T2] {
	seq := Zip(en1, en2, ToTuple2)
	return NewEnumerable2(seq.GetIter)
}

func WithIndex[T any](en IEnumerable[T]) *Enumerable2[int, T] {
	return ZipToSeq2(InfiniteSequence(0, 1), en)
}
