package ui

import (
	"strings"
	"testing"

	"github.com/helderberto/grove/internal/session"
)

func TestRowLabelOffsetsWorktreeHighlight(t *testing.T) {
	it := Item{
		Session:  session.Session{Repo: "grove", Worktree: "feat"},
		Repo:     []int{0},
		Worktree: []int{1},
	}
	label, idx := rowLabel(it)
	if label != "grove/feat" || len(idx) != 2 || idx[1] != 7 {
		t.Errorf("%q %v", label, idx)
	}
}

func TestRowTruncatesToWidth(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: strings.Repeat("r", 80), Status: session.StatusLive}}
	row := m.renderRow(it, true, 30)
	if w := len([]rune(row)); w != 30 {
		t.Errorf("width %d: %q", w, row)
	}
	if !strings.Contains(row, "▌") || !strings.Contains(row, "…") {
		t.Errorf("row %q", row)
	}
}

func TestStatusColor(t *testing.T) {
	if Branch.statusColor(session.StatusGone) != Branch.Gone || Branch.statusColor(session.StatusLive) != Branch.Live {
		t.Error("status colors")
	}
}

func TestRowShowsFirstPromptOnOneLine(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: "sandwright", FirstPrompt: "fix the head\nhere", Status: session.StatusLive}}
	row := m.renderRow(it, false, 60)
	if !strings.Contains(row, "sandwright fix the head here") {
		t.Errorf("row %q", row)
	}
	if w := len([]rune(row)); w != 60 {
		t.Errorf("width %d: %q", w, row)
	}
}

func TestRowCutsPromptBeforeLabel(t *testing.T) {
	m := newModel(Options{})
	it := Item{Session: session.Session{Repo: "grove", FirstPrompt: strings.Repeat("p", 80), Status: session.StatusLive}}
	row := m.renderRow(it, false, 30)
	if !strings.Contains(row, "grove ppp") || !strings.Contains(row, "…") {
		t.Errorf("row %q", row)
	}
	if w := len([]rune(row)); w != 30 {
		t.Errorf("width %d: %q", w, row)
	}
}
