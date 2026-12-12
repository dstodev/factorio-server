package opt_test

import (
	"manage2/internal/cli/opt"
	"manage2/internal/test"
	"testing"
)

func TestMatch(t *testing.T) {
	testCases := []struct {
		name            string
		inputOption     opt.Option
		inputArgs       []string
		expectMatch     []string
		expectRemaining []string
	}{
		{
			name:            "None",
			inputOption:     opt.Option{},
			inputArgs:       nil,
			expectMatch:     nil,
			expectRemaining: nil,
		},
		{
			name:            "Match Single Short No Values",
			inputOption:     opt.Option{Short: 'a'},
			inputArgs:       []string{"-a"},
			expectMatch:     []string{"-a"},
			expectRemaining: nil,
		},
		{
			name:            "Match Single Short No Values; With Remaining",
			inputOption:     opt.Option{Short: 'a'},
			inputArgs:       []string{"-a", "b"},
			expectMatch:     []string{"-a"},
			expectRemaining: []string{"b"},
		},
		{
			name:            "Match Double Short No Values",
			inputOption:     opt.Option{Short: 'a'},
			inputArgs:       []string{"-ab"},
			expectMatch:     []string{"-a"},
			expectRemaining: []string{"-b"},
		},
		{
			name:            "Match Short With Value",
			inputOption:     opt.Option{Short: 'a', MaxValues: 1},
			inputArgs:       []string{"-a", "a1"},
			expectMatch:     []string{"-a", "a1"},
			expectRemaining: nil,
		},
		{
			name:            "Match Short With Value; With Remaining",
			inputOption:     opt.Option{Short: 'a', MaxValues: 1},
			inputArgs:       []string{"-a", "a1", "b"},
			expectMatch:     []string{"-a", "a1"},
			expectRemaining: []string{"b"},
		},
		{
			name:            "Match Double Short With Value",
			inputOption:     opt.Option{Short: 'a', MaxValues: 1},
			inputArgs:       []string{"-ab", "a1"},
			expectMatch:     []string{"-a", "a1"},
			expectRemaining: []string{"-b"},
		},
		{
			name:            "Match Short Not First",
			inputOption:     opt.Option{Short: 'a', MaxValues: 1},
			inputArgs:       []string{"-ba", "a1"},
			expectMatch:     nil,
			expectRemaining: []string{"-ba", "a1"},
		},
		{
			name:            "Short Does Not Match Long",
			inputOption:     opt.Option{Short: 'a', MaxValues: 1},
			inputArgs:       []string{"--a", "b"},
			expectMatch:     nil,
			expectRemaining: []string{"--a", "b"},
		},
		{
			name:            "Short Missing Value",
			inputOption:     opt.Option{Short: 'a', MaxValues: 1},
			inputArgs:       []string{"-a"},
			expectMatch:     []string{"-a"},
			expectRemaining: nil,
		},
		{
			name:            "Match Long No Values",
			inputOption:     opt.Option{Long: "a"},
			inputArgs:       []string{"--a"},
			expectMatch:     []string{"--a"},
			expectRemaining: nil,
		},
		{
			name:            "Match Long No Values; With Remaining",
			inputOption:     opt.Option{Long: "a"},
			inputArgs:       []string{"--a", "b"},
			expectMatch:     []string{"--a"},
			expectRemaining: []string{"b"},
		},
		{
			name:            "Match Long With Value",
			inputOption:     opt.Option{Long: "a", MaxValues: 1},
			inputArgs:       []string{"--a", "a1"},
			expectMatch:     []string{"--a", "a1"},
			expectRemaining: nil,
		},
		{
			name:            "Match Long With Value; With Remaining",
			inputOption:     opt.Option{Long: "a", MaxValues: 1},
			inputArgs:       []string{"--a", "a1", "b"},
			expectMatch:     []string{"--a", "a1"},
			expectRemaining: []string{"b"},
		},
		{
			name:            "Long Does Not Match Short",
			inputOption:     opt.Option{Long: "a", MaxValues: 1},
			inputArgs:       []string{"-a", "b"},
			expectMatch:     nil,
			expectRemaining: []string{"-a", "b"},
		},
		{
			name:            "Long Missing Value",
			inputOption:     opt.Option{Long: "a", MaxValues: 1},
			inputArgs:       []string{"--a"},
			expectMatch:     []string{"--a"},
			expectRemaining: nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			matched, remaining := tc.inputOption.Match(tc.inputArgs)
			initialArgs := make([]string, len(tc.inputArgs))
			copy(initialArgs, tc.inputArgs)

			test.AssertEqual(t, tc.expectMatch, matched)
			test.AssertEqual(t, tc.expectRemaining, remaining)

			if tc.inputArgs != nil {
				test.AssertEqual(t, initialArgs, tc.inputArgs)
			}
		})
	}
}
