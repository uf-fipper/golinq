package linq

func Union[T comparable](en1, en2 IEnumerable[T]) *Enumerable[T] {
	return UnionBy(en1, en2, GetSelf)
}
