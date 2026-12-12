package grid

// Cardinal movement functions: North, East, South, and West. Each returns a
// boolean indicating whether the movement succeeded (position has changed).
type Cardinal interface {
	North() (ok bool)
	East() (ok bool)
	South() (ok bool)
	West() (ok bool)
	Position() (p Point)
}
