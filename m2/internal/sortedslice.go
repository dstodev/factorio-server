package internal

import (
	"cmp"
	"slices"
)

// SortedSlice is a slice that keeps values in sorted order.
type SortedSlice[E any] struct {
	values    []E
	compareFn CompareFn[E]
}

// CompareFn implementations shall return:
//   - negative if a < b
//   - zero if a == b
//   - positive if a > b
type CompareFn[E any] func(a, b E) int

// NewSortedSlice creates a new sorted set with the given CompareFn.
func NewSortedSlice[E any](cmp CompareFn[E]) *SortedSlice[E] {
	return &SortedSlice[E]{
		values:    make([]E, 0),
		compareFn: cmp,
	}
}

// DefaultCompareFn implements CompareFn for built-in ordered types.
// See cmp.Ordered for supported types.
func DefaultCompareFn[E cmp.Ordered](a, b E) int {
	if a < b {
		return -1
	} else if a > b {
		return 1
	}
	return 0
}

// Index returns (index, True) if found in this slice, else (-1, False).
func (s *SortedSlice[E]) Index(value E) (index int, found bool) {
	index, found = slices.BinarySearchFunc(s.values, value, s.compareFn)
	if !found {
		index = -1
		return
	}
	return
}

// Insert a value into its sorted position in this slice.
func (s *SortedSlice[E]) Insert(value E) {
	index, _ := slices.BinarySearchFunc(s.values, value, s.compareFn)
	s.values = slices.Insert(s.values, index, value)
}

// Contains returns true if the provided value is contained in this slice.
func (s *SortedSlice[E]) Contains(value E) (found bool) {
	_, found = slices.BinarySearchFunc(s.values, value, s.compareFn)
	return
}

// Remove a value from this slice.
// Returns true if the value was removed, false otherwise.
func (s *SortedSlice[E]) Remove(value E) (found bool) {
	index, found := slices.BinarySearchFunc(s.values, value, s.compareFn)
	if !found {
		return
	}
	s.values = slices.Delete(s.values, index, index+1)
	return
}

// Values copies and returns all values in sorted order.
func (s *SortedSlice[E]) Values() (valuesCopy []E) {
	valuesCopy = slices.Clone(s.values)
	return
}

// Data returns a reference to the underlying value slice.
func (s *SortedSlice[E]) Data() (valuesRef []E) {
	valuesRef = s.values
	return
}

// Len returns the number of values in this slice.
func (s *SortedSlice[E]) Len() (numValues int) {
	numValues = len(s.values)
	return
}

// Clear removes all values from this slice.
func (s *SortedSlice[E]) Clear() {
	s.values = slices.DeleteFunc(s.values, func(E) bool { return true })
}
