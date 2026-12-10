package mcp

import (
	"strings"
	"time"

	"github.com/helderberto/grove/internal/redact"
	"github.com/helderberto/grove/internal/session"
)

const promptCap = 300

type sessionSummary struct {
	ID           string `json:"id"`
	Agent        string `json:"agent"`
	Repo         string `json:"repo"`
	Worktree     string `json:"worktree"`
	Branch       string `json:"branch"`
	Cwd          string `json:"cwd"`
	Status       string `json:"status"`
	LastActive   string `json:"last_active"`
	Title        string `json:"title,omitempty"`
	Run          string `json:"run,omitempty"`
	FirstPrompt  string `json:"first_prompt"`
	LastPrompt   string `json:"last_prompt"`
	FilesTouched int    `json:"files_touched"`
	Resume       string `json:"resume"`
}

func (s *server) summarize(ss session.Session) sessionSummary {
	return sessionSummary{
		ID: ss.ID, Agent: ss.Agent, Repo: ss.Repo, Worktree: ss.Worktree, Branch: ss.Branch, Cwd: ss.Cwd,
		Status:       string(ss.Status),
		LastActive:   ss.LastActive.UTC().Format(time.RFC3339),
		Title:        session.CollapseText(redact.Text(ss.Title), promptCap),
		Run:          ss.Run,
		FirstPrompt:  session.CollapseText(redact.Text(ss.FirstPrompt), promptCap),
		LastPrompt:   session.CollapseText(redact.Text(ss.LastPrompt), promptCap),
		FilesTouched: len(ss.Files),
		Resume:       s.resumeCommand(ss),
	}
}

func (s *server) summaries(list []session.Session) []sessionSummary {
	out := make([]sessionSummary, len(list))
	for i, ss := range list {
		out[i] = s.summarize(ss)
	}
	return out
}

func (s *server) resumeCommand(ss session.Session) string {
	for _, a := range s.agents {
		if a.Name() != ss.Agent {
			continue
		}
		parts := []string{"cd", shellQuote(ss.Cwd), "&&"}
		for _, arg := range a.ResumeCmd(ss) {
			parts = append(parts, shellQuote(arg))
		}
		return strings.Join(parts, " ")
	}
	return ""
}

func shellQuote(s string) string {
	if s != "" && !strings.ContainsAny(s, " \t\n'\"\\$`&;|<>()*?!#~{}[]") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
