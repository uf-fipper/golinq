package enumerablecomparable

import (
	"iter"

	"github.com/uf-fipper/golinq/linq"
)

// 泛型为可比较对象的可迭代对象协议
type IEnumerableComparable[T comparable] interface {
	linq.IEnumerable[T]
}

// 泛型为可比较对象的可迭代对象
type EnumerableComparable[T comparable] struct {
	linq.Enumerable[T]
}

// 创建一个泛型为可比较对象的可迭代对象
func NewEnumerableComparable[T comparable](getIter func() iter.Seq[T]) *EnumerableComparable[T] {
	return &EnumerableComparable[T]{
		*linq.NewEnumerable(getIter),
	}
}

// 转换成comparable的可迭代对象
func AsComparable[T comparable](en linq.IEnumerable[T]) *EnumerableComparable[T] {
	if val, ok := en.(*EnumerableComparable[T]); ok {
		return val
	}
	return NewEnumerableComparable(en.GetIter)
}

// 转换成comparable的可迭代对象
func (en *EnumerableComparable[T]) AsComparable() *EnumerableComparable[T] {
	return en
}
