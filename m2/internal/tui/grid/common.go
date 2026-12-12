package grid

// BoundsFn returns the current number of rows and columns in a grid. Normally,
// both numRows and numColumns should return >= 1 (at least one row, and at least
// one column)
type BoundsFn func() (numRows, numColumns int)
