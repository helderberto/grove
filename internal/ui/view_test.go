package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestViewRenders(t *testing.T) {
	m := newModel(Options{Now: func() time.Time { return time.Date(2026, 1, 3, 3, 0, 0, 0, time.UTC) }})
	out := m.View()
	for _, want := range []string{"╭", "╯", "> ", "2/2", "grove", "dotfiles", "3h", "●", "Repo", "Branch", "Path", "Agent", "Session", "Last active", "First prompt", "Last prompt", "fix parser", "id-1", "ctrl+d", "ctrl+u"} {
		if !strings.Contains(out, want) {
			t.Errorf("view missing %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "ancient") {
		t.Error("gone session must be hidden")
	}
}

func TestViewUsesTheme(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	cases := []struct {
		name  string
		theme Theme
		want  Theme
	}{
		{"default", Theme{}, Branch},
		{"branch", Branch, Branch},
		{"nord", nord, nord},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			want := termenv.TrueColor.Color(string(c.want.Accent)).Sequence(false)
			out := newModel(Options{Theme: c.theme}).View()
			if !strings.Contains(out, want) {
				t.Errorf("accent %s missing\n%q", want, out)
			}
		})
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

func sized(w, h int) Model {
	next, _ := New(sample(), Options{}).Update(tea.WindowSizeMsg{Width: w, Height: h})
	return next.(Model)
}

func TestViewPreviewByLayout(t *testing.T) {
	tests := []struct {
		w, h int
		want bool
	}{
		{80, 15, false},
		{80, 30, true},
		{120, 40, true},
	}
	for _, tt := range tests {
		out := sized(tt.w, tt.h).View()
		if got := strings.Contains(out, "Last active"); got != tt.want {
			t.Errorf("%dx%d preview=%v\n%s", tt.w, tt.h, got, out)
		}
	}
}

func TestViewLinesWithinWidth(t *testing.T) {
	for _, w := range []int{60, 80, 120} {
		for _, h := range []int{15, 30, 40} {
			lines := strings.Split(sized(w, h).View(), "\n")
			if len(lines) > h {
				t.Errorf("%dx%d height %d", w, h, len(lines))
			}
			for _, l := range lines {
				if lw := lipgloss.Width(l); lw > w {
					t.Errorf("%dx%d width %d: %q", w, h, lw, l)
				}
			}
		}
	}
}

func TestViewFitsNinetyPercentHeight(t *testing.T) {
	for _, h := range []int{15, 30, 40} {
		rows := 0
		for l := range strings.SplitSeq(sized(120, h).View(), "\n") {
			if strings.TrimSpace(l) != "" {
				rows++
			}
		}
		if rows > h*9/10 {
			t.Errorf("height %d: %d rows", h, rows)
		}
	}
}
