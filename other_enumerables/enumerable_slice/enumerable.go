package enumerableslice

import (
	"github.com/uf-fipper/golinq/linq"
	"iter"
)

type EnumerableSlice[T any] struct {
	linq.Enumerable[T]

	slice []T
}

// 请勿在外部再修改slice，否则可能导致迭代错误
func NewEnumerableSlice[T any](slice []T) *EnumerableSlice[T] {
	if slice == nil {
		slice = []T{}
	}
	result := &EnumerableSlice[T]{
		slice: slice,
	}
	result.Enumerable = *linq.NewEnumerable(result.GetIter)
	return result
}

func NewEnumerableSliceClone[T any](slice []T) *EnumerableSlice[T] {
	cloned := CloneSlice(slice)
	return NewEnumerableSlice(cloned)
}

func (en *EnumerableSlice[T]) GetIter() iter.Seq[T] {
	return func(yield func(T) bool) {
		for _, v := range en.slice {
			if !yield(v) {
				return
			}
		}
	}
}

// 如果传递的en不是EnumerableSlice，则调用该函数会立即执行ToSlice(en)
func AsEnumerableSlice[T any](en linq.IEnumerable[T]) *EnumerableSlice[T] {
	if val, ok := en.(*EnumerableSlice[T]); ok {
		return val
	}
	return NewEnumerableSlice(linq.ToSlice(en))
}

func (en *EnumerableSlice[T]) AsEnumerableSlice() *EnumerableSlice[T] {
	return en
}

// ICollection
func (en *EnumerableSlice[T]) Len() int {
	return len(en.slice)
}
