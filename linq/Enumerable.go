package linq

import "iter"

// 可迭代对象协议
type IEnumerable[T any] interface {
	GetIter() iter.Seq[T]
}

// 可迭代对象
type Enumerable[T any] struct {
	getIter func() iter.Seq[T]
}

// 创建可迭代对象
func NewEnumerable[T any](getIter func() iter.Seq[T]) *Enumerable[T] {
	return &Enumerable[T]{
		getIter: getIter,
	}
}

// 从切片创建可迭代对象
func NewEnumerableFromSlice[T any](slice []T) *Enumerable[T] {
	return NewEnumerable(func() iter.Seq[T] {
		return func(yield func(T) bool) {
			for _, v := range slice {
				if !yield(v) {
					break
				}
			}
		}
	})
}

// 获取可迭代对象，可使用range迭代
func (en *Enumerable[T]) GetIter() iter.Seq[T] {
	return en.getIter()
}

// 迭代
func ForEach[T any](en IEnumerable[T], fn func(value T)) {
	for v := range en.GetIter() {
		fn(v)
	}
}

// 迭代
func (en *Enumerable[T]) ForEach(fn func(value T)) {
	ForEach(en, fn)
}

// 转换为可迭代对象
func AsEnumerable[T any](en IEnumerable[T]) *Enumerable[T] {
	if val, ok := en.(*Enumerable[T]); ok {
		return val
	}
	return NewEnumerable(en.GetIter)
}

func (en *Enumerable[T]) AsEnumerable() *Enumerable[T] {
	return en
}
