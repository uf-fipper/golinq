package enumerableslice

func (en *EnumerableSlice[T]) Count() int {
	return len(en.slice)
}
