package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestDashViewRenders(t *testing.T) {
	out := newDash().View()
	for _, want := range []string{"1 Trees", "2 Sessions", "Preview", "grove", "grove/feat", "empty", "fix parser", "tune prompt", "Repo", "First prompt", "id-1", "resume"} {
		if !strings.Contains(out, want) {
			t.Errorf("view missing %q\n%s", want, out)
		}
	}
	lines := strings.Split(out, "\n")
	if len(lines) != 40 {
		t.Errorf("height %d", len(lines))
	}
	for _, l := range lines {
		if w := lipgloss.Width(l); w > 120 {
			t.Errorf("width %d: %q", w, l)
		}
	}
}

func TestDashViewPreviewFollowsSelection(t *testing.T) {
	d, _ := pressDash(newDash(), typed("j"))
	if out := d.View(); !strings.Contains(out, "id-4") || strings.Contains(out, "id-1") {
		t.Errorf("view:\n%s", out)
	}
}

func TestDashViewTooSmallOrQuitting(t *testing.T) {
	if out := NewDash(sampleTrees(), DashOptions{}).View(); out != "" {
		t.Errorf("unsized: %q", out)
	}
	d, _ := pressDash(newDash(), typed("q"))
	if out := d.View(); out != "" {
		t.Errorf("quitting: %q", out)
	}
}

func TestDashViewFocusedBorderColor(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	accent := termenv.TrueColor.Color(string(Branch.Accent)).Sequence(false)
	inactive := termenv.TrueColor.Color(string(Branch.Border)).Sequence(false)
	cases := []struct {
		name          string
		keys          []tea.Msg
		focused, idle string
	}{
		{"trees focused", nil, "1 Trees", "2 Sessions"},
		{"sessions focused", []tea.Msg{typed("2")}, "2 Sessions", "1 Trees"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d, _ := pressDash(newDash(), c.keys...)
			out := d.View()
			if got := borderBefore(out, c.focused); !strings.Contains(got, accent) {
				t.Errorf("%s border %q lacks accent", c.focused, got)
			}
			if got := borderBefore(out, c.idle); !strings.Contains(got, inactive) || strings.Contains(got, accent) {
				t.Errorf("%s border %q not inactive", c.idle, got)
			}
		})
	}
}

func TestDashViewUsesTheme(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(prev) })
	for _, th := range []Theme{Branch, nord} {
		t.Run(th.Name, func(t *testing.T) {
			d := NewDash(sampleTrees(), DashOptions{Theme: th})
			next, _ := d.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
			accent := termenv.TrueColor.Color(string(th.Accent)).Sequence(false)
			if out := next.(Dash).View(); !strings.Contains(out, accent) {
				t.Errorf("view lacks %s accent", th.Name)
			}
		})
	}
}

func borderBefore(view, title string) string {
	for l := range strings.SplitSeq(view, "\n") {
		if before, _, ok := strings.Cut(l, title); ok {
			return before
		}
	}
	return ""
}
