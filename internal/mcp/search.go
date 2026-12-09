package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type searchInput struct {
	Query       string `json:"query,omitempty" jsonschema:"grove picker query, empty lists the newest sessions"`
	IncludeGone bool   `json:"include_gone,omitempty" jsonschema:"include sessions whose directory no longer exists"`
	Limit       int    `json:"limit,omitempty" jsonschema:"max sessions to return, default 20, max 100"`
}

type searchOutput struct {
	Sessions []sessionSummary `json:"sessions"`
	Total    int              `json:"total" jsonschema:"matches before the limit"`
}

func (s *server) search(_ context.Context, _ *sdk.CallToolRequest, in searchInput) (*sdk.CallToolResult, searchOutput, error) {
	list, err := s.load()
	if err != nil {
		return nil, searchOutput{}, err
	}
	var matched []session.Session
	for _, it := range ui.Filter(list, ui.FilterOptions{Query: in.Query, Now: s.now()}) {
		if in.IncludeGone || it.Session.Status != session.StatusGone {
			matched = append(matched, it.Session)
		}
	}
	shown := matched[:min(len(matched), clamp(in.Limit, defaultLimit, maxLimit))]
	return nil, searchOutput{Sessions: s.summaries(shown), Total: len(matched)}, nil
}
