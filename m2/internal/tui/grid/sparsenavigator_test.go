package grid_test

import "manage2/internal/tui/grid"

var _ grid.Cardinal = (*grid.SparseNavigator)(nil) // assert *SparseNavigator implements Cardinal
