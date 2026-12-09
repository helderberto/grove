package cli

import (
	"context"
	"fmt"
)

func runMCP(ctx context.Context, env Env) int {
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
