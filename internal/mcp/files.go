package mcp

import (
	"context"
	"errors"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/helderberto/grove/internal/session"
	"github.com/helderberto/grove/internal/ui"
)

var agePattern = regexp.MustCompile(`^[0-9]+[mhdw]$`)

type forFileInput struct {
	Path  string `json:"path" jsonschema:"absolute file path, or relative to the repo when repo is set"`
	Repo  string `json:"repo,omitempty" jsonschema:"repo name, required for relative paths"`
	Limit int    `json:"limit,omitempty" jsonschema:"max sessions to return, default 20, max 100"`
}

type forFileOutput struct {
	Sessions []sessionSummary `json:"sessions"`
	Total    int              `json:"total" jsonschema:"matches before the limit"`
}

func (s *server) sessionsForFile(_ context.Context, _ *sdk.CallToolRequest, in forFileInput) (*sdk.CallToolResult, forFileOutput, error) {
	if in.Path == "" {
		return nil, forFileOutput{}, errors.New("path is required")
	}
	abs := filepath.IsAbs(in.Path)
	if !abs && in.Repo == "" {
		return nil, forFileOutput{}, errors.New("repo is required for a relative path")
	}
	list, err := s.load()
	if err != nil {
		return nil, forFileOutput{}, err
	}
	var matched []session.Session
	for _, ss := range list {
		if in.Repo != "" && !strings.EqualFold(ss.Repo, in.Repo) {
			continue
		}
		if touches(ss, filepath.Clean(in.Path), abs) {
			matched = append(matched, ss)
		}
	}
	shown := matched[:min(len(matched), clamp(in.Limit, defaultLimit, maxLimit))]
	return nil, forFileOutput{Sessions: s.summaries(shown), Total: len(matched)}, nil
}

func touches(ss session.Session, path string, abs bool) bool {
	for _, f := range ss.Files {
		if abs && f == path || !abs && relativeTo(ss.Cwd, f) == path {
			return true
		}
	}
	return false
}

type hotspotsInput struct {
	Repo  string `json:"repo,omitempty" jsonschema:"only sessions of this repo"`
	Age   string `json:"age,omitempty" jsonschema:"only sessions active within this window, for example 30d (units m, h, d, w)"`
	Limit int    `json:"limit,omitempty" jsonschema:"max files to return, default 20, max 100"`
}

type hotspot struct {
	Repo        string `json:"repo"`
	File        string `json:"file" jsonschema:"relative to the session directory when inside it, absolute otherwise"`
	Sessions    int    `json:"sessions" jsonschema:"distinct sessions that touched the file"`
	LastTouched string `json:"last_touched"`
}

type hotspotsOutput struct {
	Files []hotspot `json:"files"`
}

func (s *server) hotspots(_ context.Context, _ *sdk.CallToolRequest, in hotspotsInput) (*sdk.CallToolResult, hotspotsOutput, error) {
	query, err := hotspotQuery(in)
	if err != nil {
		return nil, hotspotsOutput{}, err
	}
	list, err := s.load()
	if err != nil {
		return nil, hotspotsOutput{}, err
	}
	type key struct{ repo, file string }
	counts := map[key]*hotspot{}
	for _, it := range ui.Filter(list, ui.FilterOptions{Query: query, Now: s.now()}) {
		seen := map[key]bool{}
		for _, f := range it.Session.Files {
			k := key{it.Session.Repo, relativeTo(it.Session.Cwd, f)}
			if seen[k] {
				continue
			}
			seen[k] = true
			h, ok := counts[k]
			if !ok {
				h = &hotspot{Repo: k.repo, File: k.file}
				counts[k] = h
			}
			h.Sessions++
			if t := it.Session.LastActive.UTC().Format(time.RFC3339); t > h.LastTouched {
				h.LastTouched = t
			}
		}
	}
	files := make([]hotspot, 0, len(counts))
	for _, h := range counts {
		files = append(files, *h)
	}
	sort.Slice(files, func(i, j int) bool {
		a, b := files[i], files[j]
		if a.Sessions != b.Sessions {
			return a.Sessions > b.Sessions
		}
		if a.LastTouched != b.LastTouched {
			return a.LastTouched > b.LastTouched
		}
		return a.File < b.File
	})
	return nil, hotspotsOutput{Files: files[:min(len(files), clamp(in.Limit, defaultLimit, maxLimit))]}, nil
}

func hotspotQuery(in hotspotsInput) (string, error) {
	var parts []string
	if in.Repo != "" {
		if strings.ContainsAny(in.Repo, " \t\n") {
			return "", errors.New("repo must not contain whitespace")
		}
		parts = append(parts, "repo:"+in.Repo)
	}
	if in.Age != "" {
		if !agePattern.MatchString(strings.ToLower(in.Age)) {
			return "", errors.New("age must look like 30d (units m, h, d, w)")
		}
		parts = append(parts, "age:<"+in.Age)
	}
	return strings.Join(parts, " "), nil
}

func relativeTo(cwd, path string) string {
	if rel, ok := strings.CutPrefix(path, strings.TrimSuffix(cwd, "/")+"/"); ok && cwd != "" {
		return rel
	}
	return path
}
