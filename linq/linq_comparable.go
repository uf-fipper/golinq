package linq

type LinqComparable[T any] interface {
	// left 如果小于 right，则返回负数
	// left 如果大于 right，则返回正数
	// left 如果等于 right，则返回0
	Compare(left, right T) int
}

// 比较函数
// left 如果小于 right，则返回负数
// left 如果大于 right，则返回正数
// left 如果等于 right，则返回0
type Compare[T any] func(left, right T) int

func DefaultOrderedCompare[T Ordered](left, right T) int {
	if left < right {
		return -1
	}
	if left > right {
		return 1
	}
	return 0
}
