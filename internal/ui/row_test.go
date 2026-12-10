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
