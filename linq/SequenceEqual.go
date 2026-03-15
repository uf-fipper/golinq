package linq

import "iter"

func SequenceEqual[T comparable](en1, en2 IEnumerable[T]) bool {
	// 如果都实现了 ICollection，可以先快速比较长度
	c1, ok1 := en1.(ICollection[T])
	c2, ok2 := en2.(ICollection[T])
	if ok1 && ok2 {
		if c1.Len() != c2.Len() {
			return false
		}
	}

	next1, stop1 := iter.Pull(en1.GetIter())
	defer stop1()
	next2, stop2 := iter.Pull(en2.GetIter())
	defer stop2()

	for {
		v1, ok1 := next1()
		v2, ok2 := next2()
		if !ok1 && !ok2 {
			// 两边都结束了，序列相等
			return true
		}
		if !ok1 || !ok2 {
			// 只有一边还没结束，长度不同
			return false
		}
		if v1 != v2 {
			return false
		}
	}
}
