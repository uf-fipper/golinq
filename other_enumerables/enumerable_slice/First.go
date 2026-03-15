package enumerableslice

func (en *EnumerableSlice[T]) First() (value T, ok bool) {
	if len(en.slice) == 0 {
		return
	}
	return en.slice[0], true
}

func (en *EnumerableSlice[T]) FirstOrDefault(defaultValue T) (value T) {
	if len(en.slice) > 0 {
		return en.slice[0]
	}
	return defaultValue
}
