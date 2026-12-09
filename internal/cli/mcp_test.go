package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRunMCP(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mcp    func(context.Context) error
		code   int
		stderr string
	}{
		{"served", func(context.Context) error { return nil }, 0, ""},
		{"fails", func(context.Context) error { return errors.New("boom") }, 1, "grove: boom\n"},
		{"unavailable", nil, 1, "grove: mcp is not available\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			h := newHarness()
			h.env.MCP = tc.mcp
			assert.Equal(t, tc.code, Run(t.Context(), []string{"mcp"}, h.env))
			assert.Equal(t, tc.stderr, h.errOut.String())
			assert.Empty(t, h.out.String())
			assert.False(t, h.picked.ran)
		})
	}
}
