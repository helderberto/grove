package mcp

import (
	"context"
	"fmt"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/session"
)

type Options struct {
	Agents  []agent.Agent
	Version string
	Now     func() time.Time
}

type server struct {
	agents []agent.Agent
	now    func() time.Time
}

func Serve(ctx context.Context, opts Options) error {
	return newServer(opts).Run(ctx, &sdk.StdioTransport{})
}

func newServer(opts Options) *sdk.Server {
	s := &server{agents: opts.Agents, now: opts.Now}
	if s.now == nil {
		s.now = time.Now
	}
	srv := sdk.NewServer(&sdk.Implementation{Name: "grove", Version: opts.Version}, nil)
	s.register(srv)
	return srv
}

func (s *server) register(srv *sdk.Server) {
	readOnly := &sdk.ToolAnnotations{ReadOnlyHint: true}
	sdk.AddTool(srv, &sdk.Tool{
		Name:        "search_sessions",
		Description: "Search coding-agent sessions (Claude, Codex, Gemini, Copilot, Grok) on this machine. Matches on repo, branch, title or prompts come first, then transcript-only matches, each newest first. The query uses grove's picker syntax: free text matches repo, worktree, branch, title, prompts and transcript text; repo:, agent:, branch:, file: filter by substring; age:<7d or age:>2w filters by last activity (units m, h, d, w).",
		Annotations: readOnly,
	}, s.search)
	sdk.AddTool(srv, &sdk.Tool{
		Name:        "read_session",
		Description: "Read one session's transcript (user and assistant turns) with secrets redacted, plus the files it touched. Long transcripts are paged: pass the returned next_offset as offset to continue. Agents without a transcript reader return metadata and a note.",
		Annotations: readOnly,
	}, s.read)
	sdk.AddTool(srv, &sdk.Tool{
		Name:        "sessions_for_file",
		Description: "List the sessions that touched a file, newest first. Pass an absolute path, or a path relative to the repo together with the repo name.",
		Annotations: readOnly,
	}, s.sessionsForFile)
	sdk.AddTool(srv, &sdk.Tool{
		Name:        "hotspots",
		Description: "Rank files by the number of distinct sessions that touched them, optionally for one repo and a recent window such as 30d. Frequently revisited files hint at fragile or central code.",
		Annotations: readOnly,
	}, s.hotspots)
}

func (s *server) load() ([]session.Session, error) {
	var all []session.Session
	for _, a := range s.agents {
		list, err := a.Sessions()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", a.Name(), err)
		}
		all = append(all, list...)
	}
	session.SortByRecent(all)
	return all, nil
}

func clamp(n, def, limit int) int {
	if n <= 0 {
		return def
	}
	return min(n, limit)
}
