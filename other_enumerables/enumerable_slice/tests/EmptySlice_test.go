package enumerableslicetests

import (
	"testing"

	enumerableslice "github.com/uf-fipper/golinq/other_enumerables/enumerable_slice"
)

func TestEmptySlice_ToSlice(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice[int](nil)
	slice := en.ToSlice()
	if slice == nil {
		t.Errorf("Expected nil slice, got %v", slice)
	}
	if len(slice) != 0 {
		t.Errorf("Expected empty slice, got %v", slice)
	}
}

func TestEmptySlice_ForEach(t *testing.T) {
	en := enumerableslice.NewEnumerableSlice[int](nil)
	for each := range en.GetIter() {
		t.Errorf("Expected no elements, got %v", each)
	}
}
