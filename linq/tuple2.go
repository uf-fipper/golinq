package linq

type Tuple2[T1 any, T2 any] struct {
	Item1 T1
	Item2 T2
}

func ToTuple2[T1 any, T2 any](v1 T1, v2 T2) Tuple2[T1, T2] {
	return Tuple2[T1, T2]{v1, v2}
}
