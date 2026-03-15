package enumerableslice

func (en *EnumerableSlice[T]) ToSlice() []T {
	cloned := CloneSlice(en.slice)
	return cloned
}
