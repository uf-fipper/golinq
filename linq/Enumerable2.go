package linq

import "iter"

// 适配 iter.Seq2 的可迭代对象协议
type IEnumerable2[T1 any, T2 any] interface {
	IEnumerable[Tuple2[T1, T2]]
}

// 适配 iter.Seq2 的可迭代对象
type Enumerable2[T1 any, T2 any] struct {
	Enumerable[Tuple2[T1, T2]]
}

// 创建一个适配 iter.Seq2 可迭代对象
func NewEnumerable2[T1 any, T2 any](getIter func() iter.Seq[Tuple2[T1, T2]]) *Enumerable2[T1, T2] {
	return &Enumerable2[T1, T2]{
		Enumerable: Enumerable[Tuple2[T1, T2]]{getIter: getIter},
	}
}

// 获取适配 iter.Seq2 的可迭代对象
func GetIter2[T1 any, T2 any](en IEnumerable2[T1, T2]) iter.Seq2[T1, T2] {
	return func(yield func(T1, T2) bool) {
		for item := range en.GetIter() {
			if !yield(item.Item1, item.Item2) {
				return
			}
		}
	}
}

// 获取适配 iter.Seq2 的可迭代对象
func (en *Enumerable2[T1, T2]) GetIter2() iter.Seq2[T1, T2] {
	return func(yield func(T1, T2) bool) {
		for item := range en.GetIter() {
			if !yield(item.Item1, item.Item2) {
				return
			}
		}
	}
}

// 遍历适配 iter.Seq2 的可迭代对象
func ForEach2[T1 any, T2 any](en IEnumerable2[T1, T2], fn func(value1 T1, value2 T2)) {
	for v := range en.GetIter() {
		fn(v.Item1, v.Item2)
	}
}

// 遍历适配 iter.Seq2 的可迭代对象
func (en *Enumerable2[T1, T2]) ForEach2(fn func(value1 T1, value2 T2)) {
	ForEach2(en, fn)
}

// 转换为适配 iter.Seq2 的可迭代对象
func AsEnumerable2[T1 any, T2 any](en IEnumerable[Tuple2[T1, T2]]) *Enumerable2[T1, T2] {
	return NewEnumerable2(en.GetIter)
}
