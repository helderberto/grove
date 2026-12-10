package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/assert"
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
		assert.Contains(t, out, want)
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
		o := m.preview.YOffset
		assert.True(t, c.want(o), "%s: offset %d", c.name, o)
	}
}

func TestPreviewScrollKeepsInputUntouched(t *testing.T) {
	m, _ := press(longModel(), typed("gr"), tea.KeyMsg{Type: tea.KeyCtrlU}, tea.KeyMsg{Type: tea.KeyCtrlD})
	assert.Equal(t, "gr", m.input.Value())
}

func TestPreviewShowsWorktreeDashWhenNone(t *testing.T) {
	out := newModel(Options{}).renderPreview(60)
	assert.Contains(t, out, "Worktree")
	assert.Contains(t, out, "-")
}

func TestPreviewRunField(t *testing.T) {
	list := sample()
	list[0].Run = "blocked"
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 30})
	assert.Regexp(t, `Run\s+blocked`, m.renderPreview(60))
	list[0].Run = ""
	m, _ = press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 30})
	assert.NotContains(t, m.renderPreview(60), "Run ")
}

func TestPreviewEmptyWithoutItems(t *testing.T) {
	m, _ := press(newModel(Options{}), typed("zzzzz"))
	assert.Empty(t, m.renderPreview(60))
}

func TestAgentColor(t *testing.T) {
	assert.Equal(t, Branch.AgentCodex, Branch.agentColor("codex"))
	assert.Equal(t, Branch.AgentGrok, Branch.agentColor("grok"))
	assert.Equal(t, Branch.AgentClaude, Branch.agentColor("claude"))
	assert.Equal(t, Branch.AgentCopilot, Branch.agentColor("copilot"))
	assert.Equal(t, Branch.AgentGemini, Branch.agentColor("gemini"))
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
	assert.Contains(t, last, match, "no match color in last prompt")
}

func TestPreviewFilesTouched(t *testing.T) {
	t.Parallel()
	files := []string{"/w/grove/a.go", "/w/grove/pkg/b.go", "/elsewhere/c.go"}
	for i := range 8 {
		files = append(files, "/w/grove/extra"+string(rune('a'+i))+".go")
	}
	list := sample()
	list[0].Files = files
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 60})
	out := m.renderPreview(60)
	assert.Contains(t, out, "Files touched")
	assert.Contains(t, out, "a.go")
	assert.Contains(t, out, "pkg/b.go")
	assert.NotContains(t, out, "/w/grove/a.go")
	assert.Contains(t, out, "/elsewhere/c.go")
	assert.Contains(t, out, "+3 more")
}

func TestPreviewNoFilesSection(t *testing.T) {
	t.Parallel()
	assert.NotContains(t, newModel(Options{}).renderPreview(60), "Files touched")
}

func TestPreviewTranscriptSnippet(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	list := sample()
	list[0].Text = "we rotated the vault token yesterday"
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 30}, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("vault")})
	out := m.renderPreview(60)
	assert.Contains(t, out, "Transcript")
	_, snip, _ := strings.Cut(out, "Transcript")
	assert.Contains(t, snip, termenv.TrueColor.Color(string(Branch.Match)).Sequence(false))
	assert.Contains(t, snip, "token yesterday")
}

func TestPreviewNoSnippetWithoutQuery(t *testing.T) {
	t.Parallel()
	list := sample()
	list[0].Text = "some text"
	m, _ := press(New(list, Options{}), tea.WindowSizeMsg{Width: 100, Height: 30})
	assert.NotContains(t, m.renderPreview(60), "Transcript")
}

func TestPreviewTitle(t *testing.T) {
	t.Parallel()
	list := sample()
	plain := sessionPreview(Item{Session: list[0]}, previewOptions{Width: 60, Theme: Branch})
	assert.NotContains(t, plain, "Title")
	list[0].Title = "PR\n#259"
	out := sessionPreview(Item{Session: list[0]}, previewOptions{Width: 60, Theme: Branch})
	assert.Contains(t, out, "Title")
	assert.Contains(t, out, "PR #259")
}

func TestPreviewRun(t *testing.T) {
	t.Parallel()
	list := sample()
	plain := sessionPreview(Item{Session: list[0]}, previewOptions{Width: 60, Theme: Branch})
	assert.NotContains(t, plain, "background")
	list[0].Run = "background, done"
	out := sessionPreview(Item{Session: list[0]}, previewOptions{Width: 60, Theme: Branch})
	assert.Contains(t, out, "Run")
	assert.Contains(t, out, "background, done")
}
