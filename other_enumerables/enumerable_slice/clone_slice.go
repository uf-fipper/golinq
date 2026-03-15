package enumerableslice

func CloneSlice[T any](slice []T) []T {
	result := make([]T, len(slice))
	copy(result, slice)
	return result
}
