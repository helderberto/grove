package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

func relativeTime(now, t time.Time) string {
	if t.IsZero() {
		return "-"
	}
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%dd", int(d.Hours()/24))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dw", int(d.Hours()/24/7))
	case d < 365*24*time.Hour:
		return fmt.Sprintf("%dmo", int(d.Hours()/24/30))
	}
	return fmt.Sprintf("%dy", int(d.Hours()/24/365))
}

func truncate(s string, width int) string {
	r := []rune(s)
	if width <= 0 {
		return ""
	}
	if len(r) <= width {
		return s
	}
	return string(r[:width-1]) + "…"
}

func (t Theme) highlight(s string, idx []int, base *lipgloss.Style) string {
	if len(idx) == 0 {
		return styled(base, s)
	}
	marked := make(map[int]bool, len(idx))
	for _, i := range idx {
		marked[i] = true
	}
	hl := lipgloss.NewStyle().Foreground(t.Match).Bold(true)
	if base != nil {
		hl = base.Foreground(t.Match).Bold(true)
	}
	var b, run strings.Builder
	flush := func(on bool) {
		if run.Len() == 0 {
			return
		}
		if on {
			b.WriteString(hl.Render(run.String()))
		} else {
			b.WriteString(styled(base, run.String()))
		}
		run.Reset()
	}
	prev := false
	for i, r := range []rune(s) {
		if marked[i] != prev {
			flush(prev)
			prev = marked[i]
		}
		run.WriteRune(r)
	}
	flush(prev)
	return b.String()
}

func styled(st *lipgloss.Style, s string) string {
	if st == nil {
		return s
	}
	return st.Render(s)
}
