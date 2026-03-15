package linq

import "iter"

func First[T any](en IEnumerable[T]) (value T, ok bool) {
	next, stop := iter.Pull(en.GetIter())
	defer stop()
	return next()
}

func FirstOrDefault[T any](en IEnumerable[T], defaultValue T) (value T) {
	value, ok := First(en)
	if !ok {
		value = defaultValue
	}
	return
}

func (en *Enumerable[T]) First() (value T, ok bool) {
	return First(en)
}

func (en *Enumerable[T]) FirstOrDefault(defaultValue T) (value T) {
	return FirstOrDefault(en, defaultValue)
}
