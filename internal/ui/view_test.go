package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestViewRenders(t *testing.T) {
	m := newModel(Options{Now: func() time.Time { return time.Date(2026, 1, 3, 3, 0, 0, 0, time.UTC) }})
	out := m.View()
	for _, want := range []string{"╭", "╯", "> ", "2/2", "grove", "dotfiles", "3h", "●", "Repo", "Branch", "Path", "Agent", "Session", "Last active", "First prompt", "Last prompt", "fix parser", "id-1", "ctrl-d", "ctrl-u"} {
		if !strings.Contains(out, want) {
			t.Errorf("view missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "ancient") {
		t.Error("gone session must be hidden")
	}
}

func TestViewMatchCountAfterFilter(t *testing.T) {
	m, _ := press(newModel(Options{ShowGone: true}), typed("old"))
	if out := m.View(); !strings.Contains(out, "1/3") || !strings.Contains(out, "ancient") {
		t.Errorf("view:\n%s", out)
	}
}

func TestViewEmptyResults(t *testing.T) {
	m, _ := press(newModel(Options{}), typed("zzzzz"))
	if out := m.View(); !strings.Contains(out, "0/2") || !strings.Contains(out, "no matches") {
		t.Errorf("view:\n%s", out)
	}
}

func TestViewBeforeSizeIsEmpty(t *testing.T) {
	if out := New(sample(), Options{}).View(); out != "" {
		t.Errorf("got %q", out)
	}
}

func TestViewFitsWindow(t *testing.T) {
	m := New(sample(), Options{})
	next, _ := m.Update(tea.WindowSizeMsg{Width: 60, Height: 14})
	out := next.(Model).View()
	lines := strings.Split(out, "\n")
	if len(lines) > 14 {
		t.Errorf("height %d", len(lines))
	}
	for _, l := range lines {
		if w := len([]rune(l)); w > 60 {
			t.Errorf("width %d: %q", w, l)
		}
	}
}
