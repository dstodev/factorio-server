package grid_test

import (
	"manage2/internal/test"
	"manage2/internal/tui/grid"
	"strconv"
	"strings"
	"testing"
)

// actionSequence returns a function that applies a sequence of actions to a
// Navigator or SparseNavigator.
//
// Represent actions by space-delimited string of:
//
//   - u = Move up
//   - d = Move down
//   - l = Move left
//   - r = Move right
//   - arN = Assert current row is N
//   - acN = Assert current column is N
//
// Navigator only:
//
//   - sbRxC = Set bounds to R rows, C columns
//
// Returned function consecutively performs each action, asserting success unless
// the action starts with a '!' character: e.g. '!u' = Assert moving up fails
//
// Example:
//
//	actionSequence("sb2x2 !l !u ar0 ac0 r ar1 d ar1 l ar0 u ar0")(navigator)
func actionSequence(t *testing.T, seq string) func(n any) {
	t.Helper()

	if seq == "" {
		return func(n any) {
			t.Helper()
		}
	}

	actionTokens := strings.Split(seq, " ")
	var actions []func(n any)

	for _, action := range actionTokens {
		assertOk := true

		if strings.HasPrefix(action, "!") {
			assertOk = false
			action = strings.TrimPrefix(action, "!")
		}

		t.Logf("Preparing action: %s, assertOk: %v", action, assertOk)

		assertMove := func(t *testing.T, from, to grid.Point) {
			t.Helper()
			if assertOk {
				test.AssertNotEqual(t, from, to)
			} else {
				test.AssertEqual(t, from, to)
			}
		}

		asCardinal := func(n any) grid.Cardinal {
			cardinal, ok := n.(grid.Cardinal)
			if !ok {
				t.Fatalf("expected type to implement grid.Cardinal, got %T", n)
			}
			return cardinal
		}

		switch {
		default:
			t.Fatalf("invalid action: %q", action)

		// move
		case len(action) == 1 && strings.ContainsAny(action, "udlr"):
			var moveFn func(c grid.Cardinal) func() bool

			switch {
			case action == "u":
				moveFn = func(n grid.Cardinal) func() bool {
					return asCardinal(n).North
				}
			case action == "d":
				moveFn = func(n grid.Cardinal) func() bool {
					return asCardinal(n).South
				}
			case action == "l":
				moveFn = func(n grid.Cardinal) func() bool {
					return asCardinal(n).West
				}
			case action == "r":
				moveFn = func(n grid.Cardinal) func() bool {
					return asCardinal(n).East
				}
			}
			actions = append(actions, func(n any) {
				t.Helper()
				c := asCardinal(n)
				from := c.Position()
				ok := moveFn(c)()
				to := c.Position()
				test.AssertEqual(t, assertOk, ok)
				assertMove(t, from, to)
			})

		// assert row
		case strings.HasPrefix(action, "ar"):
			row, err := strconv.Atoi(action[2:])
			if err != nil {
				t.Fatalf("invalid action: %q", action)
			}
			actions = append(actions, func(n any) {
				t.Helper()
				index := asCardinal(n).Position()
				test.AssertEqual(t, row, index.Row())
			})

		// assert column
		case strings.HasPrefix(action, "ac"):
			col, err := strconv.Atoi(action[2:])
			if err != nil {
				t.Fatalf("invalid action: %q", action)
			}
			actions = append(actions, func(n any) {
				t.Helper()
				index := asCardinal(n).Position()
				test.AssertEqual(t, col, index.Column())
			})

		// set bounds
		case strings.HasPrefix(action, "sb"):
			dimensions := strings.SplitN(action[2:], "x", 2)
			if len(dimensions) != 2 {
				t.Fatalf("invalid action: %q", action)
			}
			rows, err := strconv.Atoi(dimensions[0])
			if err != nil {
				t.Fatalf("invalid action: %q", action)
			}
			cols, err := strconv.Atoi(dimensions[1])
			if err != nil {
				t.Fatalf("invalid action: %q", action)
			}
			actions = append(actions, func(n any) {
				t.Helper()
				if navigator, ok := n.(*grid.Navigator); ok {
					navigator.SetBounds(func() (int, int) {
						return rows, cols
					})
				}
			})
		}
	}

	return func(n any) {
		t.Helper()
		for i, action := range actions {
			t.Logf("Performing action: %s", actionTokens[i])
			action(n)
		}
	}
}
