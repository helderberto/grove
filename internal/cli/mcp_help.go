package cli

const mcpSetup = `grove mcp serves your sessions to AI apps over MCP: read-only, local, stdio.
grove never calls a model or opens a port.

Claude Code:
  claude mcp add --scope user grove -- grove mcp
  claude mcp list        # grove should show Connected
  then run /mcp in a new session

Claude Desktop (~/Library/Application Support/Claude/claude_desktop_config.json)
and Cursor (~/.cursor/mcp.json):
  {"mcpServers":{"grove":{"command":"grove","args":["mcp"]}}}
  If the app can't find grove, use the full path from: which grove

Tools: search_sessions, read_session, sessions_for_file, hotspots

Try: "Use grove to find my sessions about the release flow"

Docs: https://grove-cli.vercel.app/docs/#mcp
`
