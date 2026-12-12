package opt_test

import (
	"manage2/internal/cli/opt"
	"manage2/internal/test"
	"testing"
)

func TestIsOpts(t *testing.T) {
	testCases := []struct {
		name        string
		input       string
		expectShort bool
		expectLong  bool
	}{
		{name: "ShortOpt", input: "-a", expectShort: true, expectLong: false},
		{name: "ShortOptWithValue", input: "-a=b", expectShort: true, expectLong: false},
		{name: "ShortOptsWithDash", input: "-a-b", expectShort: true, expectLong: false},
		{name: "ShortOptsWithSpace", input: "-a b", expectShort: true, expectLong: false},
		{name: "MultipleShortOpts", input: "-abc", expectShort: true, expectLong: false},
		{name: "LongOpt", input: "--a", expectShort: false, expectLong: true},
		{name: "LongOptWithValue", input: "--a=b", expectShort: false, expectLong: true},
		{name: "LongOptWithDash", input: "--a-b", expectShort: false, expectLong: true},
		{name: "LongOptWithSpace", input: "--a b", expectShort: false, expectLong: true},
		{name: "EmptyString", input: "", expectShort: false, expectLong: false},
		{name: "OneDash", input: "-", expectShort: false, expectLong: false},
		{name: "TwoDash", input: "--", expectShort: false, expectLong: false},
		{name: "Positional", input: "a", expectShort: false, expectLong: false},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			isShortOpts := opt.ArgIsShortOpts(tc.input)
			isLongOpt := opt.ArgIsLongOpt(tc.input)
			test.AssertEqual(t, tc.expectShort, isShortOpts)
			test.AssertEqual(t, tc.expectLong, isLongOpt)
		})
	}
}
