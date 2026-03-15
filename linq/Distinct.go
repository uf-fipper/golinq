package linq

func Distinct[T comparable](en IEnumerable[T]) *Enumerable[T] {
	return DistinctBy(en, GetSelf)
}
