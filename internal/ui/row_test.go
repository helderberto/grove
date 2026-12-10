package ui

import (
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
)

func TestRowLabelOffsetsWorktreeHighlight(t *testing.T) {
	it := Item{
		Session:  session.Session{Repo: "grove", Worktree: "feat"},
		Repo:     []int{0},
		Worktree: []int{1},
	}
	label, idx := rowLabel(it)
	assert.Equal(t, "grove/feat", label)
	assert.Equal(t, []int{0, 7}, idx)
}

func TestRowTruncatesToWidth(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: strings.Repeat("r", 80), Status: session.StatusLive}}
	row := m.renderRow(it, true, 30)
	assert.Len(t, []rune(row), 30, row)
	assert.Contains(t, row, "▌")
	assert.Contains(t, row, "…")
}

func TestRowShowsRunStatusBeforePrompt(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: "app", Worktree: "issue-12", Run: "blocked", FirstPrompt: "Fix the parser", Status: session.StatusLive}}
	row := m.renderRow(it, false, 60)
	assert.Contains(t, row, "app/issue-12 blocked Fix the parser")
	assert.Len(t, []rune(row), 60, row)
}

func TestRunColor(t *testing.T) {
	assert.Equal(t, Branch.Stale, Branch.runColor(session.Session{Run: "failed"}))
	assert.Equal(t, Branch.Muted, Branch.runColor(session.Session{Run: "running"}))
}

func TestStatusColor(t *testing.T) {
	assert.Equal(t, Branch.Gone, Branch.statusColor(session.StatusGone))
	assert.Equal(t, Branch.Live, Branch.statusColor(session.StatusLive))
}

func TestRowShowsFirstPromptOnOneLine(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: "sandwright", FirstPrompt: "fix the head\nhere", Status: session.StatusLive}}
	row := m.renderRow(it, false, 60)
	assert.Contains(t, row, "sandwright fix the head here")
	assert.Len(t, []rune(row), 60, row)
}

func TestRowCutsPromptBeforeLabel(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: "grove", FirstPrompt: strings.Repeat("p", 80), Status: session.StatusLive}}
	row := m.renderRow(it, false, 30)
	assert.Contains(t, row, "grove ppp")
	assert.Contains(t, row, "…")
	assert.Len(t, []rune(row), 30, row)
}

func TestRowShowsTitleOverPrompt(t *testing.T) {
	t.Parallel()
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: "grove", Title: "PR #259", FirstPrompt: "/effort", Status: session.StatusLive}}
	row := m.renderRow(it, false, 60)
	assert.Contains(t, row, "grove PR #259")
	assert.NotContains(t, row, "/effort")
}

func TestRowShowsPromptWhenOnlyPromptMatches(t *testing.T) {
	t.Parallel()
	m := newModel(Options{})
	s := session.Session{Repo: "grove", Title: "PR #259", FirstPrompt: "refactor the parser", Status: session.StatusLive}
	cases := []struct {
		name string
		it   Item
		want string
	}{
		{"no match shows title", Item{Session: s}, "PR #259"},
		{"title match shows title", Item{Session: s, Title: []int{0}}, "PR #259"},
		{"prompt-only match shows prompt", Item{Session: s, Prompt: []int{0}}, "refactor the parser"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			assert.Contains(t, m.renderRow(c.it, false, 60), c.want)
		})
	}
}
