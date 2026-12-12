package internal

import (
	"manage2/internal/test"
	"testing"
)

func TestSortedSlice_Insert(t *testing.T) {
	testCases := []struct {
		name           string
		insertSequence []int
		expectSize     int
		expectValues   []int
	}{
		{
			name:           "None",
			insertSequence: []int{},
			expectSize:     0,
			expectValues:   []int{},
		},
		{
			name:           "Single value",
			insertSequence: []int{0},
			expectSize:     1,
			expectValues:   []int{0},
		},
		{
			name:           "Single value twice",
			insertSequence: []int{0, 0},
			expectSize:     2,
			expectValues:   []int{0, 0},
		},
		{
			name:           "Multiple values in ascending order",
			insertSequence: []int{0, 1, 2},
			expectSize:     3,
			expectValues:   []int{0, 1, 2},
		},
		{
			name:           "Multiple values in descending order",
			insertSequence: []int{2, 1, 0},
			expectSize:     3,
			expectValues:   []int{0, 1, 2},
		},
		{
			name:           "Multiple duplicate values",
			insertSequence: []int{2, 2, 1, 0, 1, 2},
			expectSize:     6,
			expectValues:   []int{0, 1, 1, 2, 2, 2},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.insertSequence {
				s.Insert(val)
			}
			test.AssertEqual(t, tc.expectSize, s.Len())
			test.AssertEqual(t, tc.expectValues, s.Values())
		})
	}
}

func TestSortedSlice_Contains(t *testing.T) {
	testCases := []struct {
		name   string
		values []int
		input  []int
		expect []bool
	}{
		{
			name:   "None",
			values: []int{},
			input:  []int{},
			expect: []bool{},
		},
		{
			name:   "Empty slice",
			values: []int{},
			input:  []int{0, 1, 2},
			expect: []bool{false, false, false},
		},
		{
			name:   "Single value",
			values: []int{1},
			input:  []int{0, 1, 2},
			expect: []bool{false, true, false},
		},
		{
			name:   "Multiple values",
			values: []int{0, 2, 4},
			input:  []int{0, 1, 2, 3, 4, 5},
			expect: []bool{true, false, true, false, true, false},
		},
		{
			name:   "With duplicate values",
			values: []int{1, 1, 2, 2, 3},
			input:  []int{0, 1, 2, 3, 4},
			expect: []bool{false, true, true, true, false},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			for i, val := range tc.input {
				result := s.Contains(val)
				test.AssertEqual(t, tc.expect[i], result)
			}
		})
	}
}

func TestSortedSlice_Remove(t *testing.T) {
	testCases := []struct {
		name         string
		values       []int
		input        []int
		expectOk     []bool
		expectValues []int
		expectSize   int
	}{
		{
			name:         "None",
			values:       []int{},
			input:        []int{},
			expectOk:     []bool{},
			expectValues: []int{},
			expectSize:   0,
		},
		{
			name:         "Empty slice",
			values:       []int{},
			input:        []int{0, 1},
			expectOk:     []bool{false, false},
			expectValues: []int{},
			expectSize:   0,
		},
		{
			name:         "Remove first value",
			values:       []int{3, 4, 5},
			input:        []int{3},
			expectOk:     []bool{true},
			expectValues: []int{4, 5},
			expectSize:   2,
		},
		{
			name:         "Remove middle value",
			values:       []int{3, 4, 5},
			input:        []int{4},
			expectOk:     []bool{true},
			expectValues: []int{3, 5},
			expectSize:   2,
		},
		{
			name:         "Remove last value",
			values:       []int{3, 4, 5},
			input:        []int{5},
			expectOk:     []bool{true},
			expectValues: []int{3, 4},
			expectSize:   2,
		},
		{
			name:         "Non-existent value",
			values:       []int{0, 1, 2},
			input:        []int{3, 4},
			expectOk:     []bool{false, false},
			expectValues: []int{0, 1, 2},
			expectSize:   3,
		},
		{
			name:         "Remove multiple maintaining order",
			values:       []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
			input:        []int{2, 4, 6, 8, 10},
			expectOk:     []bool{true, true, true, true, false},
			expectValues: []int{0, 1, 3, 5, 7, 9},
			expectSize:   6,
		},
		{
			name:         "Remove first duplicate",
			values:       []int{1, 1, 2},
			input:        []int{1},
			expectOk:     []bool{true},
			expectValues: []int{1, 2},
			expectSize:   2,
		},
		{
			name:         "Remove multiple duplicates",
			values:       []int{1, 1, 2},
			input:        []int{1, 1},
			expectOk:     []bool{true, true},
			expectValues: []int{2},
			expectSize:   1,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			for i, val := range tc.input {
				result := s.Remove(val)
				test.AssertEqual(t, tc.expectOk[i], result)
			}
			test.AssertEqual(t, tc.expectSize, s.Len())
			test.AssertEqual(t, tc.expectValues, s.Values())
		})
	}
}

func TestSortedSlice_Clear(t *testing.T) {
	testCases := []struct {
		name   string
		values []int
	}{
		{
			name:   "Empty slice",
			values: []int{},
		},
		{
			name:   "Single value",
			values: []int{0},
		},
		{
			name:   "Multiple values",
			values: []int{0, 1, 2},
		},
		{
			name:   "Duplicate values",
			values: []int{1, 1, 2, 2, 3},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			test.AssertEqual(t, len(tc.values), s.Len())
			test.AssertEqual(t, tc.values, s.Values())
			s.Clear()
			test.AssertEqual(t, 0, s.Len())
			test.AssertEqual(t, []int{}, s.Values())
			for _, val := range tc.values {
				test.AssertEqual(t, false, s.Contains(val))
			}
		})
	}
}

func TestSortedSlice_Len(t *testing.T) {
	testCases := []struct {
		name   string
		values []int
		expect int
	}{
		{
			name:   "Empty slice",
			values: []int{},
			expect: 0,
		},
		{
			name:   "Single insert",
			values: []int{0},
			expect: 1,
		},
		{
			name:   "Duplicate inserts",
			values: []int{2, 2, 1, 0, 1, 2},
			expect: 6,
		},
		{
			name:   "Sparse inserts",
			values: []int{0, 10, 20, 30, 40},
			expect: 5,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			test.AssertEqual(t, tc.expect, s.Len())
		})
	}
}

func TestSortedSlice_Index(t *testing.T) {
	testCases := []struct {
		name        string
		values      []int
		input       []int
		expectIdx   []int
		expectFound []bool
	}{
		{
			name:        "Empty slice",
			values:      []int{},
			input:       []int{0, 1, 2},
			expectIdx:   []int{-1, -1, -1},
			expectFound: []bool{false, false, false},
		},
		{
			name:        "Single value",
			values:      []int{1},
			input:       []int{0, 1, 2},
			expectIdx:   []int{-1, 0, -1},
			expectFound: []bool{false, true, false},
		},
		{
			name:        "Multiple values",
			values:      []int{3, 4, 5},
			input:       []int{2, 3, 4, 5, 6},
			expectIdx:   []int{-1, 0, 1, 2, -1},
			expectFound: []bool{false, true, true, true, false},
		},
		{
			name:        "Duplicate values (returns first occurrence)",
			values:      []int{1, 2, 2, 3},
			input:       []int{1, 2, 3},
			expectIdx:   []int{0, 1, 3},
			expectFound: []bool{true, true, true},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			for i, val := range tc.input {
				idx, found := s.Index(val)
				test.AssertEqual(t, tc.expectIdx[i], idx)
				test.AssertEqual(t, tc.expectFound[i], found)
			}
		})
	}
}

func TestSortedSlice_Values(t *testing.T) {
	testCases := []struct {
		name   string
		values []int
	}{
		{
			name:   "Empty slice",
			values: []int{},
		},
		{
			name:   "Single value",
			values: []int{42},
		},
		{
			name:   "Multiple values",
			values: []int{0, 1, 2, 3, 4},
		},
		{
			name:   "Duplicate values",
			values: []int{1, 1, 2, 2, 3, 3},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			result := s.Values()
			// Verify it's a copy
			test.AssertEqual(t, tc.values, result)
			// Verify modification doesn't affect internal state
			if len(result) > 0 {
				result[0] = -1
				test.AssertEqual(t, tc.values, s.Values())
			}
		})
	}
}

func TestSortedSlice_Data(t *testing.T) {
	testCases := []struct {
		name   string
		values []int
	}{
		{
			name:   "Empty slice",
			values: []int{},
		},
		{
			name:   "Single value",
			values: []int{42},
		},
		{
			name:   "Multiple values",
			values: []int{0, 1, 2, 3, 4},
		},
		{
			name:   "Duplicate values",
			values: []int{1, 1, 2, 2, 3, 3},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewSortedSlice(DefaultCompareFn[int])
			for _, val := range tc.values {
				s.Insert(val)
			}
			result := s.Data()
			test.AssertEqual(t, tc.values, result)
			// Verify internal state changes
			if len(result) > 0 {
				result[0] = -1
				test.AssertEqual(t, -1, s.Values()[0])
			}
		})
	}
}

// TODO: Values are sorted on insertion, so a slice may become unsorted if
// value fields are modified after insertion.
func TestSortedSlice_StructType(t *testing.T) {
	type someType struct {
		id   int
		name string
	}
	sortByName := func(a, b someType) int {
		result := DefaultCompareFn[string](a.name, b.name)
		if result != 0 {
			return result
		}
		result = DefaultCompareFn[int](a.id, b.id)
		return result
	}
	s := NewSortedSlice(sortByName)
	values := []someType{
		{id: 0, name: "zero"},
		{id: 1, name: "one"},
		{id: 2, name: "two"},
		{id: 3, name: "three"},
		{id: 4, name: "four"},
		{id: 5, name: "one"}, // duplicate name
	}
	for _, v := range values {
		s.Insert(v)
	}
	// expect sorted by name
	expectOrder := []someType{
		{id: 4, name: "four"},
		{id: 1, name: "one"},
		{id: 5, name: "one"},
		{id: 3, name: "three"},
		{id: 2, name: "two"},
		{id: 0, name: "zero"},
	}
	test.AssertEqual(t, expectOrder, s.Values())
}

func TestSortedSlice_StringValues(t *testing.T) {
	s := NewSortedSlice(DefaultCompareFn[string])

	values := []string{"zebra", "apple", "banana", "apple", "cherry"}
	for _, v := range values {
		s.Insert(v)
	}

	expected := []string{"apple", "apple", "banana", "cherry", "zebra"}
	test.AssertEqual(t, expected, s.Values())
	test.AssertEqual(t, 5, s.Len())

	// Test Contains
	test.AssertEqual(t, true, s.Contains("apple"))
	test.AssertEqual(t, true, s.Contains("banana"))
	test.AssertEqual(t, false, s.Contains("dog"))

	// Test Index
	idx, found := s.Index("apple")
	test.AssertEqual(t, true, found)
	test.AssertEqual(t, 0, idx)

	idx, found = s.Index("cherry")
	test.AssertEqual(t, true, found)
	test.AssertEqual(t, 3, idx)

	idx, found = s.Index("dog")
	test.AssertEqual(t, false, found)
	test.AssertEqual(t, -1, idx)

	// Test Remove
	removed := s.Remove("apple")
	test.AssertEqual(t, true, removed)
	test.AssertEqual(t, []string{"apple", "banana", "cherry", "zebra"}, s.Values())
}
