package ui

import (
	"strings"
	"testing"
)

func TestPreviewShowsWorktreeDashWhenNone(t *testing.T) {
	out := newModel(Options{}).renderPreview(60)
	if !strings.Contains(out, "Worktree") || !strings.Contains(out, "-") {
		t.Errorf("%s", out)
	}
}

func TestPreviewEmptyWithoutItems(t *testing.T) {
	m, _ := press(newModel(Options{}), typed("zzzzz"))
	if out := m.renderPreview(60); out != "" {
		t.Errorf("%q", out)
	}
}

func TestAgentColor(t *testing.T) {
	if agentColor("codex") != AgentCodex || agentColor("grok") != AgentGrok || agentColor("claude") != AgentClaude || agentColor("copilot") != AgentCopilot ||
		agentColor("gemini") != AgentGemini {
		t.Error("agent colors")
	}
}
