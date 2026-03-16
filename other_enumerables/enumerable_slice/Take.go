package enumerableslice

func (en *EnumerableSlice[T]) Take(count int) *EnumerableSlice[T] {
	if count <= 0 {
		return NewEnumerableSlice[T](nil)
	}
	if len(en.slice) < count {
		return en
	}
	subSlice := en.slice[0:count]
	return NewEnumerableSlice(subSlice)
}
