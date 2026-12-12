package grid

import "manage2/internal"

// SparseNavigator traverses a sparse virtual grid of rows and columns.
type SparseNavigator struct {
	index Point

	// Track indices in both directions for easy sparse movement:
	rowToFilledColumns map[Row]*internal.SortedSet[Column] // to move left, right
	columnToFilledRows map[Column]*internal.SortedSet[Row] // to move up, down
}

var _ Cardinal = (*SparseNavigator)(nil) // assert *Navigator implements Cardinal

func NewSparseNavigator() *SparseNavigator {
	s := &SparseNavigator{
		rowToFilledColumns: make(map[Row]*internal.SortedSet[Column]),
		columnToFilledRows: make(map[Column]*internal.SortedSet[Row]),
	}
	return s
}

func (s *SparseNavigator) Insert(index Point) {
	row, col := index.RC()
	if _, exists := s.rowToFilledColumns[row]; !exists {
		s.rowToFilledColumns[row] = internal.NewSortedSet[Column](internal.DefaultCompareFn[Column])
	}
	if _, exists := s.columnToFilledRows[col]; !exists {
		s.columnToFilledRows[col] = internal.NewSortedSet[Row](internal.DefaultCompareFn[Row])
	}
	s.rowToFilledColumns[row].Insert(col)
	s.columnToFilledRows[col].Insert(row)
}

func (s *SparseNavigator) Remove(index Point) (found bool) {
	row, col := index.RC()
	var foundColInRows, foundRowInCols bool

	if currentRow, ok := s.rowToFilledColumns[row]; ok {
		foundColInRows = currentRow.Remove(col)
		if currentRow.Len() == 0 {
			delete(s.rowToFilledColumns, row)
		}
	}

	if currentCol, foundCol := s.columnToFilledRows[col]; foundCol {
		foundRowInCols = currentCol.Remove(row)
		if currentCol.Len() == 0 {
			delete(s.columnToFilledRows, col)
		}
	}

	if foundColInRows != foundRowInCols {
		panic("inconsistent state: row and column sets are not in sync")
	}

	found = foundColInRows && foundRowInCols
	return
}

func (s *SparseNavigator) North() (ok bool) {
	//row, col := s.index.Row, s.index.Column

	return
}

func (s *SparseNavigator) East() (ok bool) {
	return
}

func (s *SparseNavigator) South() (ok bool) {
	return
}

func (s *SparseNavigator) West() (ok bool) {
	return
}

func (s *SparseNavigator) Position() Point {
	//indexPoint := s.navigator.Position()
	//item, ok = s.positionKeys[indexPoint]
	return Point{}
}
