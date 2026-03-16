package linqtests

import (
	"testing"

	"github.com/uf-fipper/golinq/linq"

	"github.com/stretchr/testify/assert"
)

func TestGroupJoinBasic(t *testing.T) {
	type Person struct {
		ID   int
		Name string
	}
	type Order struct {
		ID       int
		PersonID int
		Amount   float64
	}

	people := linq.NewEnumerableFromSlice([]Person{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	})
	orders := linq.NewEnumerableFromSlice([]Order{
		{ID: 1, PersonID: 1, Amount: 100},
		{ID: 2, PersonID: 2, Amount: 200},
		{ID: 3, PersonID: 1, Amount: 150},
	})

	result := linq.GroupJoin(people, orders,
		func(p Person) int { return p.ID },
		func(o Order) int { return o.PersonID },
		func(p Person, o *linq.Enumerable[Order]) string { return p.Name + ": " + string(rune('0'+o.Count())) }).ToSlice()

	assert.Equal(t, 2, len(result))
}

func TestGroupJoinNoMatches(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{1, 2})
	nums2 := linq.NewEnumerableFromSlice([]int{3, 4})
	result := linq.GroupJoin(nums1, nums2,
		func(n int) int { return n },
		func(n int) int { return n },
		func(n1 int, n2 *linq.Enumerable[int]) int { return n1 + n2.Count() }).ToSlice()
	assert.Equal(t, 2, len(result))
}

func TestGroupJoinEmpty(t *testing.T) {
	nums1 := linq.NewEnumerableFromSlice([]int{})
	nums2 := linq.NewEnumerableFromSlice([]int{1, 2})
	result := linq.GroupJoin(nums1, nums2,
		func(n int) int { return n },
		func(n int) int { return n },
		func(n1 int, n2 *linq.Enumerable[int]) int { return n1 + n2.Count() }).ToSlice()
	assert.Equal(t, 0, len(result))
}
