package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/helderberto/grove/internal/session"
)

const maxFilesShown = 8

func (t Theme) filesList(s session.Session) string {
	text := lipgloss.NewStyle().Foreground(t.Text)
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	shown := s.Files[:min(len(s.Files), maxFilesShown)]
	lines := make([]string, 0, len(shown)+1)
	for _, f := range shown {
		lines = append(lines, text.Render(relativePath(s.Cwd, f)))
	}
	if more := len(s.Files) - len(shown); more > 0 {
		lines = append(lines, muted.Render(fmt.Sprintf("+%d more", more)))
	}
	return strings.Join(lines, "\n")
}

func relativePath(cwd, path string) string {
	if rel, ok := strings.CutPrefix(path, strings.TrimSuffix(cwd, "/")+"/"); ok && cwd != "" {
		return rel
	}
	return path
}
