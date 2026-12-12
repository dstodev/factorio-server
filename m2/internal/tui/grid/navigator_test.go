package grid_test

import (
	"manage2/internal/test"
	"manage2/internal/tui/grid"
	"testing"
)

var _ grid.Cardinal = (*grid.Navigator)(nil) // assert *Navigator implements Cardinal

func TestNavigator(t *testing.T) {
	testCases := []struct {
		name      string
		boundsFn  grid.BoundsFn
		actionSeq string
		endRow    int
		endCol    int
	}{
		{
			name: "None",
			boundsFn: func() (int, int) {
				return 0, 0
			},
			actionSeq: "",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Cannot move 0x0",
			boundsFn: func() (int, int) {
				return 0, 0
			},
			actionSeq: "!u ar0 !d ar0 !l ac0 !r ac0",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Cannot move 1x1",
			boundsFn: func() (int, int) {
				return 1, 1
			},
			actionSeq: "!u ar0 !d ar0 !l ac0 !r ac0",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Move 2x2",
			boundsFn: func() (int, int) {
				return 2, 2
			},
			actionSeq: "ac0 r ac1 ar0 d ar1 l ac0 u ar0",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Increase Bounds",
			boundsFn: func() (int, int) {
				return 1, 1
			},
			actionSeq: "!r ac0 !d ar0 sb2x2 r ac1 d ar1",
			endRow:    1,
			endCol:    1,
		},
		{
			name: "Decrease Bounds 2R to 1R",
			boundsFn: func() (int, int) {
				return 2, 2
			},
			actionSeq: "r d ar1 ac1 sb1x2 ar0 ac1 !d l",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Decrease Bounds 2C to 1C",
			boundsFn: func() (int, int) {
				return 2, 2
			},
			actionSeq: "r d ar1 ac1 sb2x1 ar1 ac0 !r u",
			endRow:    0,
			endCol:    0,
		},
		// Allow usable dimensions independently of another invalid dimension
		{
			name: "Move Rows 2x0",
			boundsFn: func() (int, int) {
				return 2, 0
			},
			actionSeq: "d !d ar1 u !u ar0",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Move Columns 0x2",
			boundsFn: func() (int, int) {
				return 0, 2
			},
			actionSeq: "r !r ac1 l !l ac0",
			endRow:    0,
			endCol:    0,
		},
		{
			name: "Moves Are Bounds Checked",
			boundsFn: func() (int, int) {
				return 4, 4
			},
			actionSeq: "d d d !d ar3 !l ac0 r r r !r ac3 sb2x2 ar1 ac1",
			endRow:    1,
			endCol:    1,
		},
		{
			name: "actionSequence example",
			boundsFn: func() (int, int) {
				return 0, 0
			},
			actionSeq: "sb2x2 !l !u ar0 ac0 r ac1 d ar1 l ac0 u ar0",
			endRow:    0,
			endCol:    0,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			n := grid.NewNavigator(tc.boundsFn)
			actionSequence(t, tc.actionSeq)(n)
			index := n.Position()
			test.AssertEqual(t, tc.endRow, index.Row())
			test.AssertEqual(t, tc.endCol, index.Column())
		})
	}
}
