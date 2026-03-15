package linq

type IGrouping[TKey comparable, TValue any] interface {
	IEnumerable[TValue]

	Key() TKey
}

type Grouping[TKey comparable, TValue any] struct {
	Enumerable[TValue]

	key TKey
}

func newGrouping[TKey comparable, TValue any](key TKey, values []TValue) *Grouping[TKey, TValue] {
	return &Grouping[TKey, TValue]{
		Enumerable: *NewEnumerableFromSlice(values),
		key:        key,
	}
}

func (g *Grouping[TKey, TValue]) Key() TKey {
	return g.key
}
