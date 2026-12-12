package grid

// Point represents a two-dimensional grid coordinate viewable from two
// perspectives: (X, Y) and (Row, Column). The X and Column values are stored in
// the same field, as are the Y and Row values. This allows for flexible usage of
// the Point struct in different contexts without needing to maintain separate
// fields for each perspective.
type Point struct {
	x, y int
}

// (X, Y) perspective

func (p *Point) XY() (x, y int) {
	return p.X(), p.Y()
}

func (p *Point) SetXY(x, y int) {
	p.SetX(x)
	p.SetY(y)
}

func (p *Point) X() int {
	return p.x
}

func (p *Point) SetX(x int) {
	p.x = x
}

func (p *Point) Y() int {
	return p.y
}

func (p *Point) SetY(y int) {
	p.y = y
}

// (Row, Column) perspective

type Row = int
type Column = int

func (p *Point) RC() (row Row, col Column) {
	row = p.Row()
	col = p.Column()
	return
}

func (p *Point) SetRC(row Row, col Column) {
	p.SetRow(row)
	p.SetColumn(col)
}

func (p *Point) Row() Row {
	return p.Y()
}

func (p *Point) SetRow(row Row) {
	p.SetY(row)
}

func (p *Point) Column() Column {
	return p.X()
}

func (p *Point) SetColumn(col Column) {
	p.SetX(col)
}
