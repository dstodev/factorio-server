package internal_test

import (
	"manage2/internal"
	"manage2/internal/test"
	"testing"
)

func TestSortedSet_Insert(t *testing.T) {
	testCases := []struct {
		name           string
		insertSequence []int
		expectSize     int
		expectKeys     []int
		expectOk       []bool
	}{
		{
			name:           "None",
			insertSequence: []int{},
			expectSize:     0,
			expectKeys:     []int{},
			expectOk:       []bool{},
		},
		{
			name:           "Single key",
			insertSequence: []int{0},
			expectSize:     1,
			expectKeys:     []int{0},
			expectOk:       []bool{true},
		},
		{
			name:           "Single key twice",
			insertSequence: []int{0, 0},
			expectSize:     1,
			expectKeys:     []int{0},
			expectOk:       []bool{true, false},
		},
		{
			name:           "Multiple key in ascending order",
			insertSequence: []int{0, 1, 2},
			expectSize:     3,
			expectKeys:     []int{0, 1, 2},
			expectOk:       []bool{true, true, true},
		},
		{
			name:           "Multiple key in descending order",
			insertSequence: []int{2, 1, 0},
			expectSize:     3,
			expectKeys:     []int{0, 1, 2},
			expectOk:       []bool{true, true, true},
		},
		{
			name:           "Multiple duplicate keys",
			insertSequence: []int{2, 2, 1, 0, 1, 2},
			expectSize:     3,
			expectKeys:     []int{0, 1, 2},
			expectOk:       []bool{true, false, true, true, false, false},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := internal.NewSortedSet(internal.DefaultCompareFn[int])
			for i, val := range tc.insertSequence {
				ok := s.Insert(val)
				test.AssertEqual(t, tc.expectOk[i], ok)
			}
			test.AssertEqual(t, tc.expectSize, s.Len())
			test.AssertEqual(t, tc.expectKeys, s.Keys())
		})
	}
}

func TestSortedSet_Contains(t *testing.T) {
	testCases := []struct {
		name    string
		setKeys []int
		input   []int
		expect  []bool
	}{
		{
			name:    "None",
			setKeys: []int{},
			input:   []int{},
			expect:  []bool{},
		},
		{
			name:    "Empty set",
			setKeys: []int{},
			input:   []int{0, 1, 2},
			expect:  []bool{false, false, false},
		},
		{
			name:    "Single key",
			setKeys: []int{1},
			input:   []int{0, 1, 2},
			expect:  []bool{false, true, false},
		},
		{
			name:    "Multiple keys",
			setKeys: []int{0, 2, 4},
			input:   []int{0, 1, 2, 3, 4, 5},
			expect:  []bool{true, false, true, false, true, false},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := internal.NewSortedSet(internal.DefaultCompareFn[int])
			for _, val := range tc.setKeys {
				s.Insert(val)
			}
			for i, val := range tc.input {
				result := s.Contains(val)
				test.AssertEqual(t, tc.expect[i], result)
			}
		})
	}
}

func TestSortedSet_Remove(t *testing.T) {
	testCases := []struct {
		name       string
		setKeys    []int
		input      []int
		expectOk   []bool
		expectKeys []int
		expectSize int
	}{
		{
			name:       "None",
			setKeys:    []int{},
			input:      []int{},
			expectOk:   []bool{},
			expectKeys: []int{},
			expectSize: 0,
		},
		{
			name:       "Empty set",
			setKeys:    []int{},
			input:      []int{0, 1},
			expectOk:   []bool{false, false},
			expectKeys: []int{},
			expectSize: 0,
		},
		{
			name:       "Remove first key",
			setKeys:    []int{3, 4, 5},
			input:      []int{3},
			expectOk:   []bool{true},
			expectKeys: []int{4, 5},
			expectSize: 2,
		},
		{
			name:       "Remove middle key",
			setKeys:    []int{3, 4, 5},
			input:      []int{4},
			expectOk:   []bool{true},
			expectKeys: []int{3, 5},
			expectSize: 2,
		},
		{
			name:       "Remove last key",
			setKeys:    []int{3, 4, 5},
			input:      []int{5},
			expectOk:   []bool{true},
			expectKeys: []int{3, 4},
			expectSize: 2,
		},
		{
			name:       "Non-existent key",
			setKeys:    []int{0, 1, 2},
			input:      []int{3, 4},
			expectOk:   []bool{false, false},
			expectKeys: []int{0, 1, 2},
			expectSize: 3,
		},
		{
			name:       "Remove multiple maintaining order",
			setKeys:    []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
			input:      []int{2, 4, 6, 8, 10},
			expectOk:   []bool{true, true, true, true, false},
			expectKeys: []int{0, 1, 3, 5, 7, 9},
			expectSize: 6,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := internal.NewSortedSet(internal.DefaultCompareFn[int])
			for _, val := range tc.setKeys {
				s.Insert(val)
			}
			for i, val := range tc.input {
				result := s.Remove(val)
				test.AssertEqual(t, tc.expectOk[i], result)
			}
			test.AssertEqual(t, tc.expectSize, s.Len())
			test.AssertEqual(t, tc.expectKeys, s.Keys())
		})
	}
}

func TestSortedSet_Clear(t *testing.T) {
	testCases := []struct {
		name    string
		setKeys []int
	}{
		{
			name:    "Empty set",
			setKeys: []int{},
		},
		{
			name:    "Single key",
			setKeys: []int{0},
		},
		{
			name:    "Multiple keys",
			setKeys: []int{0, 1, 2},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := internal.NewSortedSet(internal.DefaultCompareFn[int])
			for _, val := range tc.setKeys {
				s.Insert(val)
			}
			test.AssertEqual(t, len(tc.setKeys), s.Len())
			test.AssertEqual(t, tc.setKeys, s.Keys())
			s.Clear()
			test.AssertEqual(t, 0, s.Len())
			test.AssertEqual(t, []int{}, s.Keys())
			for _, val := range tc.setKeys {
				test.AssertEqual(t, false, s.Contains(val))
			}
		})
	}
}

func TestSortedSet_Len(t *testing.T) {
	testCases := []struct {
		name    string
		setKeys []int
		expect  int
	}{
		{
			name:    "Empty set",
			setKeys: []int{},
			expect:  0,
		},
		{
			name:    "Single insert",
			setKeys: []int{0},
			expect:  1,
		},
		{
			name:    "Duplicate inserts",
			setKeys: []int{2, 2, 1, 0, 1, 2},
			expect:  3,
		},
		{
			name:    "Sparse inserts",
			setKeys: []int{0, 10, 20, 30, 40},
			expect:  5,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := internal.NewSortedSet(internal.DefaultCompareFn[int])
			for _, val := range tc.setKeys {
				s.Insert(val)
			}
			test.AssertEqual(t, tc.expect, s.Len())
		})
	}
}

// TODO: Values are sorted on insertion, so a set may become unsorted if
// key fields are modified after insertion.
func TestSortedSet_StructType(t *testing.T) {
	type someType struct {
		id   int
		name string
	}
	compareStr := internal.DefaultCompareFn[string]
	sortByName := func(a, b someType) int {
		return compareStr(a.name, b.name)
	}
	s := internal.NewSortedSet(sortByName)
	keys := []someType{
		{id: 0, name: "zero"},
		{id: 1, name: "one"},
		{id: 2, name: "two"},
		{id: 3, name: "three"},
		{id: 4, name: "four"},
	}
	for _, k := range keys {
		s.Insert(k)
	}
	// expect sorted by name
	expectOrder := []someType{
		{id: 4, name: "four"},
		{id: 1, name: "one"},
		{id: 3, name: "three"},
		{id: 2, name: "two"},
		{id: 0, name: "zero"},
	}
	test.AssertEqual(t, expectOrder, s.Keys())
}

func TestSortedSet_Index(t *testing.T) {
	testCases := []struct {
		name      string
		setKeys   []int
		input     []int
		expectIdx []int
		expectOk  []bool
	}{
		{
			name:      "Empty set",
			setKeys:   []int{},
			input:     []int{0, 1, 2},
			expectIdx: []int{-1, -1, -1},
			expectOk:  []bool{false, false, false},
		},
		{
			name:      "Single key",
			setKeys:   []int{1},
			input:     []int{0, 1, 2},
			expectIdx: []int{-1, 0, -1},
			expectOk:  []bool{false, true, false},
		},
		{
			name:      "Multiple keys",
			setKeys:   []int{3, 4, 5},
			input:     []int{2, 3, 4, 5, 6},
			expectIdx: []int{-1, 0, 1, 2, -1},
			expectOk:  []bool{false, true, true, true, false},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := internal.NewSortedSet(internal.DefaultCompareFn[int])
			for _, val := range tc.setKeys {
				s.Insert(val)
			}
			for i, val := range tc.input {
				result, ok := s.Index(val)
				test.AssertEqual(t, tc.expectIdx[i], result)
				test.AssertEqual(t, tc.expectOk[i], ok)
			}
		})
	}
}
