package cli_test

import (
	"manage2/internal/cli"
	"manage2/internal/test"
	"testing"
)

func TestSplitNextDelimiter(t *testing.T) {
	testCases := []struct {
		name            string
		input           []string
		expectNext      []string
		expectRemaining []string
	}{
		{
			name:            "NoArgs",
			input:           []string{},
			expectNext:      []string{},
			expectRemaining: nil,
		},
		{
			name:            "NoDelimiter",
			input:           []string{"a", "-a", "--a"},
			expectNext:      []string{"a", "-a", "--a", "--"},
			expectRemaining: nil,
		},
		{
			name:            "WithDelimiter",
			input:           []string{"a", "-a", "--a", "--"},
			expectNext:      []string{"a", "-a", "--a", "--"},
			expectRemaining: nil,
		},
		{
			name:            "WithDelimiterAndRemaining",
			input:           []string{"a", "-a", "--a", "--", "b", "-b", "--b"},
			expectNext:      []string{"a", "-a", "--a", "--"},
			expectRemaining: []string{"b", "-b", "--b"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			next, remaining := cli.SplitNextDelimiter(tc.input)
			test.AssertEqual(t, tc.expectNext, next)
			test.AssertEqual(t, tc.expectRemaining, remaining)
		})
	}
}

func TestDelimit(t *testing.T) {
	testCases := []struct {
		name   string
		input  []string
		expect []string
	}{
		{
			name:   "NoArgs",
			input:  []string{},
			expect: []string{},
		},
		{
			name:   "EmptyString",
			input:  []string{""},
			expect: []string{"", "--"},
		},
		{
			name:   "OneArg",
			input:  []string{"a"},
			expect: []string{"a", "--"},
		},
		{
			name:   "MultipleArgs",
			input:  []string{"a", "-a", "--a"},
			expect: []string{"a", "-a", "--a", "--"},
		},
		{
			name:   "AlreadyDelimited",
			input:  []string{"a", "-a", "--a", "--"},
			expect: []string{"a", "-a", "--a", "--"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			opts := cli.Delimit(tc.input)
			test.AssertEqual(t, tc.expect, opts)
		})
	}
}

func TestExpand(t *testing.T) {
	testCases := []struct {
		name   string
		input  string
		expect []string
	}{
		{
			name:   "EmptyString",
			input:  "",
			expect: []string{""},
		},
		{
			name:   "Positional",
			input:  "abc",
			expect: []string{"abc"},
		},
		{
			name:   "OneOpt",
			input:  "-a",
			expect: []string{"-a"},
		},
		{
			name:   "TwoOpts",
			input:  "-ab",
			expect: []string{"-a", "-b"},
		},
		{
			name:   "IgnoreLongOpts",
			input:  "--input",
			expect: []string{"--input"},
		},
		{
			name:   "SpaceInInput",
			input:  "-a b",
			expect: []string{"-a", "- ", "-b"},
		},
		{
			name:   "DashInInput",
			input:  "-a-b",
			expect: []string{"-a", "--", "-b"},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			opts := cli.Expand(tc.input)
			test.AssertEqual(t, tc.expect, opts)
		})
	}
}
