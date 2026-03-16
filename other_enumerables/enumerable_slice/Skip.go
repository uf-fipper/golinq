package enumerableslice

func (en *EnumerableSlice[T]) Skip(count int) *EnumerableSlice[T] {
	if count <= 0 {
		return en
	}
	if len(en.slice) < count {
		return NewEnumerableSlice[T](nil)
	}
	subSlice := en.slice[count:]
	return NewEnumerableSlice(subSlice)
}
