package enumerablecomparabletests

import "github.com/uf-fipper/golinq/linq"

type T2[K, V any] linq.Tuple2[K, V]

func ToT2[K, V any](k K, v V) T2[K, V] {
	return T2[K, V]{k, v}
}
