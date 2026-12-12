package internal

// SortedSet is a set that keeps keys in sorted order.
type SortedSet[K any] struct {
	keys *SortedSlice[K]
}

// NewSortedSet creates a new sorted set with the given CompareFn.
func NewSortedSet[K any](cmp CompareFn[K]) *SortedSet[K] {
	return &SortedSet[K]{
		keys: NewSortedSlice(cmp),
	}
}

// Insert a key if not present in this set.
// Returns true if the key was added, false otherwise.
func (s *SortedSet[K]) Insert(key K) (inserted bool) {
	if s.Contains(key) {
		return false
	}
	s.keys.Insert(key)
	return true
}

// Contains returns true if the provided key is in this set.
func (s *SortedSet[K]) Contains(key K) (found bool) {
	return s.keys.Contains(key)
}

// Index returns (index, True) if found in this slice, else (-1, False).
func (s *SortedSet[K]) Index(key K) (index int, found bool) {
	index, found = s.keys.Index(key)
	return
}

// Remove a key from this set.
// Returns true if the key was removed, false otherwise.
func (s *SortedSet[K]) Remove(key K) (removed bool) {
	return s.keys.Remove(key)
}

// Keys copies and returns all keys in sorted order.
func (s *SortedSet[K]) Keys() (valuesCopy []K) {
	return s.keys.Values()
}

// Len returns the number of keys in this set.
func (s *SortedSet[K]) Len() (numKeys int) {
	return s.keys.Len()
}

// Clear removes all keys from this set.
func (s *SortedSet[K]) Clear() {
	s.keys.Clear()
}
