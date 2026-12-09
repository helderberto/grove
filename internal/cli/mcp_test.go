package cli

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/charmbracelet/x/term"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestMCPHelp(t *testing.T) {
	t.Parallel()
	for _, flag := range []string{"--help", "-h"} {
		t.Run(flag, func(t *testing.T) {
			t.Parallel()
			h := newHarness()
			served := false
			h.env.MCP = func(context.Context) error {
				served = true
				return nil
			}
			require.Equal(t, 0, Run(t.Context(), []string{"mcp", flag}, h.env))
			assert.False(t, served)
			assert.Empty(t, h.errOut.String())
			assertSetupSteps(t, h.out.String())
		})
	}
}

func TestMCPTerminalStdinPrintsSetup(t *testing.T) {
	t.Parallel()
	h := newHarness()
	served := false
	h.env.MCP = func(context.Context) error {
		served = true
		return nil
	}
	h.env.StdinIsTerminal = func() bool { return true }
	require.Equal(t, 0, Run(t.Context(), []string{"mcp"}, h.env))
	assert.False(t, served)
	assert.Empty(t, h.out.String())
	assertSetupSteps(t, h.errOut.String())
}

func TestMCPPipedStdinServes(t *testing.T) {
	t.Parallel()
	h := newHarness()
	served := false
	h.env.MCP = func(context.Context) error {
		served = true
		return nil
	}
	h.env.StdinIsTerminal = func() bool { return false }
	require.Equal(t, 0, Run(t.Context(), []string{"mcp"}, h.env))
	assert.True(t, served)
	assert.Empty(t, h.errOut.String())
}

func TestUsagePointsToMCPHelp(t *testing.T) {
	t.Parallel()
	h := newHarness()
	require.Equal(t, 0, Run(t.Context(), []string{"--help"}, h.env))
	assert.Contains(t, h.errOut.String(), "grove mcp --help")
}

func assertSetupSteps(t *testing.T, got string) {
	t.Helper()
	for _, want := range []string{
		"claude mcp add --scope user grove -- grove mcp",
		"claude mcp list",
		"claude_desktop_config.json",
		"~/.cursor/mcp.json",
		`{"mcpServers":{"grove":{"command":"grove","args":["mcp"]}}}`,
		"which grove",
		"search_sessions",
		"read_session",
		"sessions_for_file",
		"hotspots",
		"https://grove-cli.vercel.app/docs/#mcp",
	} {
		assert.Contains(t, got, want)
	}
}

func TestStdinIsTerminal(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		env  Env
		want bool
	}{
		{"injected true", Env{StdinIsTerminal: func() bool { return true }}, true},
		{"injected false", Env{StdinIsTerminal: func() bool { return false }}, false},
		{"defaults to the real stdin", Env{}, term.IsTerminal(os.Stdin.Fd())},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, c.want, stdinIsTerminal(c.env))
		})
	}
}
