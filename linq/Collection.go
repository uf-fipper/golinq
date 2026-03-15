package linq

type ICollection[T any] interface {
	IEnumerable[T]

	Len() int
}
