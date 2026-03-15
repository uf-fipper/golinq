package linq

import "iter"

type Lookup[K comparable, V any] struct {
	innerMap map[K][]V // 分组字典
	keys     []K       // keys的顺序
}

func newLookup[K comparable, V any]() *Lookup[K, V] {
	return &Lookup[K, V]{
		innerMap: make(map[K][]V),
		keys:     make([]K, 0),
	}
}

func newLookupWithCap[K comparable, V any](cap int) *Lookup[K, V] {
	return &Lookup[K, V]{
		innerMap: make(map[K][]V, cap),
		keys:     make([]K, 0, cap),
	}
}

func (l *Lookup[K, V]) GetGrouping(key K) (group *Grouping[K, V], ok bool) {
	g, ok := l.innerMap[key]
	return newGrouping(key, g), ok
}

func (l *Lookup[K, V]) GetGroupingOrDefault(key K) *Grouping[K, V] {
	g, _ := l.GetGrouping(key)
	return g
}

func (l *Lookup[K, V]) Keys() *Enumerable[K] {
	return NewEnumerableFromSlice(l.keys)
}

func (l *Lookup[K, V]) GetIter() iter.Seq[*Grouping[K, V]] {
	return func(yield func(*Grouping[K, V]) bool) {
		for _, key := range l.keys {
			if !yield(newGrouping(key, l.innerMap[key])) {
				return
			}
		}
	}
}

func (l *Lookup[K, V]) add(key K, value V) {
	seq, ok := l.innerMap[key]
	if !ok {
		seq = make([]V, 0, 1)
		l.keys = append(l.keys, key)
	}
	seq = append(seq, value)
	l.innerMap[key] = seq
}

// Contains 判断 Lookup 中是否包含指定的键
func (l *Lookup[K, V]) Contains(key K) bool {
	_, ok := l.innerMap[key]
	return ok
}

// Count 返回 Lookup 中的分组数量
func (l *Lookup[K, V]) Count() int {
	return len(l.keys)
}

// Len 返回 Lookup 中的分组数量（实现 ICollection 接口）
func (l *Lookup[K, V]) Len() int {
	return len(l.keys)
}

// CountBy 返回指定键对应的元素数量
func (l *Lookup[K, V]) CountBy(key K) int {
	if vals, ok := l.innerMap[key]; ok {
		return len(vals)
	}
	return 0
}

