package linq

import "iter"

func Chunk[T any](en IEnumerable[T], chunkSize int) *Enumerable[[]T] {
	return NewEnumerable(func() iter.Seq[[]T] {
		return func(yield func([]T) bool) {
			next, stop := iter.Pull(en.GetIter())
			defer stop()
			for {
				chunk := make([]T, 0, chunkSize)
				for range chunkSize {
					v, ok := next()
					if !ok {
						if len(chunk) > 0 {
							yield(chunk)
						}
						return
					}
					chunk = append(chunk, v)
				}
				if !yield(chunk) {
					return
				}
			}
		}
	})
}
