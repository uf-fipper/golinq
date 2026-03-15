package linq

// 交集，同时存在于两个集合中的元素
func Intersect[T comparable](en1, en2 IEnumerable[T]) *Enumerable[T] {
	return IntersectBy(en1, en2, GetSelf)
}
