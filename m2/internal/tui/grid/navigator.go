package grid

// Navigator traverses a virtual grid of rows and columns defined dynamically by
// a provided bounds function. Bounds are checked before each Cardinal movement
// and Position(), so the "grid" can have different counts of rows and columns at
// different times (Navigator) or even for different indices (SparseNavigator).
// The grid origin is considered its top-left corner.
type Navigator struct {
	boundsFn BoundsFn
	index    Point
}

// NewNavigator creates a new Navigator with the provided bounds function.
func NewNavigator(boundsFn BoundsFn, args ...any) *Navigator {
	origin := Point{}

	if len(args) > 0 {
		if index, ok := args[0].(Point); ok {
			origin = index
		}
	}

	return &Navigator{
		boundsFn: boundsFn,
		index:    origin,
	}
}

// SetBounds sets the bounds function for the navigator.
func (n *Navigator) SetBounds(boundsFn BoundsFn) {
	n.boundsFn = boundsFn
}

// North moves the navigator up if possible. Returns a navigator in the new
// position and True if successful, else a navigator in the original position and
// False if the move would be out of bounds.
func (n *Navigator) North() (ok bool) {
	index := n.Position()
	if index.Row() > 0 {
		n.index.SetRow(index.Row() - 1)
		ok = true
	}
	return
}

// East moves the navigator right if possible. Returns a navigator in the new
// position and True if successful, else a navigator in the original position and
// False if the move would be out of bounds.
func (n *Navigator) East() (ok bool) {
	// No need to call Position(). If the current column is out of bounds, then
	// moving right is also out of bounds.
	_, maxCols := n.boundsFn()
	if n.index.Column() < maxCols-1 {
		n.index.SetColumn(n.index.Column() + 1)
		ok = true
	}
	return
}

// South moves the navigator down if possible. Returns a navigator in the new
// position and True if successful, else a navigator in the original position and
// False if the move would be out of bounds.
func (n *Navigator) South() (ok bool) {
	// No need to call Position(). If the current row is out of bounds, then moving
	// down is also out of bounds.
	maxRows, _ := n.boundsFn()
	if n.index.Row() < maxRows-1 {
		n.index.SetRow(n.index.Row() + 1)
		ok = true
	}
	return
}

// West moves the navigator left if possible. Returns a navigator in the new
// position and True if successful, else a navigator in the original position and
// False if the move would be out of bounds.
func (n *Navigator) West() (ok bool) {
	index := n.Position()
	if index.Column() > 0 {
		n.index.SetColumn(index.Column() - 1)
		ok = true
	}
	return
}

// Position returns the current position of the navigator. Returned position is
// within bounds as defined by the bounds function when called for this query.
func (n *Navigator) Position() Point {
	maxRows, maxCols := n.boundsFn()
	if n.index.Row() >= maxRows {
		n.index.SetRow(max(maxRows-1, 0))
	}
	if n.index.Column() >= maxCols {
		n.index.SetColumn(max(maxCols-1, 0))
	}
	return n.index
}
