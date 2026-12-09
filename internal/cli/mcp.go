package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"
)

func runMCP(ctx context.Context, env Env) int {
	if stdinIsTerminal(env) {
		fmt.Fprint(env.Stderr, mcpSetup)
		return 0
	}
	if env.MCP == nil {
		fmt.Fprintln(env.Stderr, "grove: mcp is not available")
		return 1
	}
	if err := env.MCP(ctx); err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	return 0
}

func stdinIsTerminal(env Env) bool {
	if env.StdinIsTerminal != nil {
		return env.StdinIsTerminal()
	}
	return term.IsTerminal(os.Stdin.Fd())
}
