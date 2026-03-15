package enumerableslice

func (en *EnumerableSlice[T]) Last() (value T, ok bool) {
	if len(en.slice) == 0 {
		return
	}
	return en.slice[len(en.slice)-1], true
}

func (en *EnumerableSlice[T]) LastOrDefault(defaultValue T) (value T) {
	if len(en.slice) > 0 {
		return en.slice[len(en.slice)-1]
	}
	return defaultValue
}
