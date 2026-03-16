package linq

import "iter"

// 集合
type HashSet[T comparable] map[T]struct{}

// 新建一个集合
func NewHashSet[T comparable]() HashSet[T] {
	return HashSet[T]{}
}

// 新建一个集合
func NewHashSetWithCap[T comparable](cap int) HashSet[T] {
	return make(HashSet[T], cap)
}

// 添加元素
func (s HashSet[T]) Add(v T) {
	s[v] = struct{}{}
}

// 移除元素
func (s HashSet[T]) Remove(v T) {
	delete(s, v)
}

// 判断元素是否存在
func (s HashSet[T]) Contains(v T) bool {
	_, ok := s[v]
	return ok
}

// 集合大小
func (s HashSet[T]) Len() int {
	return len(s)
}

// 清空集合
func (s HashSet[T]) Clear() {
	clear(s)
}

// 将other中的元素添加到当前集合中
func (s HashSet[T]) AddAll(other HashSet[T]) {
	for k := range other {
		s[k] = struct{}{}
	}
}

// 创建一个集合的副本
func (s HashSet[T]) Clone() HashSet[T] {
	newSet := NewHashSetWithCap[T](len(s))
	for k := range s {
		newSet.Add(k)
	}
	return newSet
}

// 判断两个集合中的元素是否相同
func (s HashSet[T]) Equals(other HashSet[T]) bool {
	if len(s) != len(other) {
		return false
	}
	for k := range s {
		if !other.Contains(k) {
			return false
		}
	}
	return true
}

// 求两个集合的并集
func (s HashSet[T]) Union(other HashSet[T]) HashSet[T] {
	newSet := s.Clone()
	newSet.AddAll(other)
	return newSet
}

// 求两个集合的交集
func (s HashSet[T]) Intersect(other HashSet[T]) HashSet[T] {
	if len(s) > len(other) {
		s, other = other, s
	}
	newSet := NewHashSetWithCap[T](len(s))
	for k := range s {
		if other.Contains(k) {
			newSet.Add(k)
		}
	}
	return newSet
}

// 求两个集合的差集
func (s HashSet[T]) Except(other HashSet[T]) HashSet[T] {
	newSet := NewHashSetWithCap[T](len(s))
	for k := range s {
		if !other.Contains(k) {
			newSet.Add(k)
		}
	}
	return newSet
}

// 将集合转换为切片
func (s HashSet[T]) ToSlice() []T {
	slice := make([]T, len(s))
	i := 0
	for k := range s {
		slice[i] = k
		i++
	}
	return slice
}

// IEnumerable
func (s HashSet[T]) GetIter() iter.Seq[T] {
	return func(yield func(T) bool) {
		for k := range s {
			if !yield(k) {
				return
			}
		}
	}
}

func (s HashSet[T]) AsEnumerable() *Enumerable[T] {
	return AsEnumerable(s)
}
