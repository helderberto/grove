package mcp

import (
	"context"
	"errors"
	"fmt"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/helderberto/grove/internal/agent"
	"github.com/helderberto/grove/internal/redact"
)

const (
	defaultMaxChars = 60000
	maxMaxChars     = 200000
)

type readInput struct {
	ID       string `json:"id" jsonschema:"session id from search_sessions"`
	MaxChars int    `json:"max_chars,omitempty" jsonschema:"page size in characters, default 60000, max 200000"`
	Offset   int    `json:"offset,omitempty" jsonschema:"character offset to start from, use next_offset to page"`
}

type readOutput struct {
	Session    sessionSummary `json:"session"`
	Transcript string         `json:"transcript"`
	Files      []string       `json:"files"`
	Offset     int            `json:"offset"`
	TotalChars int            `json:"total_chars"`
	NextOffset *int           `json:"next_offset,omitempty" jsonschema:"set when truncated, pass as offset for the next page"`
	Note       string         `json:"note,omitempty"`
}

func (s *server) read(ctx context.Context, _ *sdk.CallToolRequest, in readInput) (*sdk.CallToolResult, readOutput, error) {
	if in.Offset < 0 {
		return nil, readOutput{}, errors.New("offset must not be negative")
	}
	list, err := s.load()
	if err != nil {
		return nil, readOutput{}, err
	}
	for _, ss := range list {
		if ss.ID != in.ID {
			continue
		}
		out := readOutput{Session: s.summarize(ss), Files: redactAll(ss.Files), Offset: in.Offset}
		tr, ok := s.transcriber(ss.Agent)
		if !ok {
			out.Note = ss.Agent + " has no transcript reader yet; only metadata is available"
			return nil, out, nil
		}
		text, err := tr.Transcript(ctx, ss)
		if err != nil {
			return nil, readOutput{}, fmt.Errorf("read transcript: %w", err)
		}
		page(&out, []rune(redact.Text(text)), clamp(in.MaxChars, defaultMaxChars, maxMaxChars))
		return nil, out, nil
	}
	return nil, readOutput{}, fmt.Errorf("session %q not found", in.ID)
}

func page(out *readOutput, runes []rune, size int) {
	out.TotalChars = len(runes)
	start := min(out.Offset, len(runes))
	end := min(start+size, len(runes))
	out.Transcript = string(runes[start:end])
	if end < len(runes) {
		out.NextOffset = &end
	}
}

func (s *server) transcriber(name string) (agent.Transcriber, bool) {
	for _, a := range s.agents {
		if a.Name() == name {
			tr, ok := a.(agent.Transcriber)
			return tr, ok
		}
	}
	return nil, false
}

func redactAll(in []string) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = redact.Text(v)
	}
	return out
}
