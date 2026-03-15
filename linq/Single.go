package linq

import (
	"errors"
	"iter"
)

//	 value：返回遍历到的第一个元素，没有返回默认值
//	 valueCount:
//		0: 没有元素
//		1: 只有一个元素
//		2: 多于一个元素
func tryGetSingle[T any](en IEnumerable[T]) (value T, valueCount int) {
	next, stop := iter.Pull(en.GetIter())
	defer stop()
	value, ok := next()
	if !ok {
		// 没有元素
		return value, 0
	}
	_, ok = next()
	if !ok {
		// 只有一个元素
		return value, 1
	}
	// 超过一个元素
	return value, 2
}

func Single[T any](en IEnumerable[T]) (value T, err error) {
	value, valueCount := tryGetSingle(en)
	if valueCount == 0 {
		return value, errors.New("enumerable is empty")
	}
	if valueCount == 2 {
		return value, errors.New("enumerable has more than one element")
	}
	return value, nil
}

func SingleOrDefault[T any](en IEnumerable[T], defaultValue T) (value T, err error) {
	value, valueCount := tryGetSingle(en)
	if valueCount == 0 {
		return defaultValue, nil
	}
	if valueCount == 2 {
		return value, errors.New("enumerable has more than one element")
	}
	return value, nil
}

func (en *Enumerable[T]) Single() (value T, err error) {
	return Single[T](en)
}

func (en *Enumerable[T]) SingleOrDefault(defaultValue T) (value T, err error) {
	return SingleOrDefault[T](en, defaultValue)
}
