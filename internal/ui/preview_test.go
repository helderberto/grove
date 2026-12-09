package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func longModel() Model {
	list := sample()
	list[0].LastPrompt = strings.Repeat("later words ", 60)
	list[1].LastPrompt = strings.Repeat("other words ", 60)
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 120, Height: 30})
	return m
}

func TestPreviewShowsFirstAndLastPrompt(t *testing.T) {
	list := sample()
	list[0].LastPrompt = "the final ask"
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 30})
	out := m.renderPreview(60)
	for _, want := range []string{"First prompt", "fix parser", "Last prompt", "the final ask"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q\n%s", want, out)
		}
	}
}

func TestPreviewScroll(t *testing.T) {
	ctrlD := tea.KeyMsg{Type: tea.KeyCtrlD}
	ctrlU := tea.KeyMsg{Type: tea.KeyCtrlU}
	cases := []struct {
		name string
		keys []tea.Msg
		want func(int) bool
	}{
		{"starts at top", nil, func(o int) bool { return o == 0 }},
		{"ctrl-d scrolls down", []tea.Msg{ctrlD}, func(o int) bool { return o > 0 }},
		{"ctrl-u scrolls back up", []tea.Msg{ctrlD, ctrlU}, func(o int) bool { return o == 0 }},
		{"moving down resets", []tea.Msg{ctrlD, tea.KeyMsg{Type: tea.KeyDown}}, func(o int) bool { return o == 0 }},
		{"moving up resets", []tea.Msg{tea.KeyMsg{Type: tea.KeyDown}, ctrlD, tea.KeyMsg{Type: tea.KeyUp}}, func(o int) bool { return o == 0 }},
		{"filtering resets", []tea.Msg{ctrlD, typed("g")}, func(o int) bool { return o == 0 }},
	}
	for _, c := range cases {
		m, _ := press(longModel(), c.keys...)
		if o := m.preview.YOffset; !c.want(o) {
			t.Errorf("%s: offset %d", c.name, o)
		}
	}
}

func TestPreviewScrollKeepsInputUntouched(t *testing.T) {
	m, _ := press(longModel(), typed("gr"), tea.KeyMsg{Type: tea.KeyCtrlU}, tea.KeyMsg{Type: tea.KeyCtrlD})
	if m.input.Value() != "gr" {
		t.Errorf("input %q", m.input.Value())
	}
}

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
	if Branch.agentColor("codex") != Branch.AgentCodex || Branch.agentColor("grok") != Branch.AgentGrok || Branch.agentColor("claude") != Branch.AgentClaude || Branch.agentColor("copilot") != Branch.AgentCopilot ||
		Branch.agentColor("gemini") != Branch.AgentGemini {
		t.Error("agent colors")
	}
}

func TestPreviewHighlightsLastPromptMatch(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	list := sample()
	list[0].LastPrompt = "rotate keys"
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 30}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("rotate")})
	out := m.renderPreview(60)
	_, last, _ := strings.Cut(out, "Last prompt")
	match := termenv.TrueColor.Color(string(Branch.Match)).Sequence(false)
	if !strings.Contains(last, match) {
		t.Errorf("no match color in last prompt: %q", last)
	}
}
