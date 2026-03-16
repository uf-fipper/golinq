package enumerableslice

// 会返回一个新数组，不会返回原数组的引用
func (en *EnumerableSlice[T]) ToSlice() []T {
	if en.slice == nil {
		return []T{}
	}
	cloned := CloneSlice(en.slice)
	return cloned
}
