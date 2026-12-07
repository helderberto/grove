package ui

import "github.com/helderberto/grove/internal/session"

type Icons struct {
	Live, Gone, Worktree, Branch, Agent string
}

func IconSet(nerd bool) Icons {
	if nerd {
		return Icons{Live: "", Gone: "", Worktree: "", Branch: "", Agent: ""}
	}
	return Icons{Live: "●", Gone: "○"}
}

func (i Icons) Status(s session.Status) string {
	if s == session.StatusGone {
		return i.Gone
	}
	return i.Live
}

func prefix(icon, value string) string {
	if icon == "" {
		return value
	}
	return icon + " " + value
}

func shift(idx []int, icon string) []int {
	if icon == "" || idx == nil {
		return idx
	}
	n := len([]rune(prefix(icon, "")))
	out := make([]int, len(idx))
	for i, v := range idx {
		out[i] = v + n
	}
	return out
}
