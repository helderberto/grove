package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"

	"github.com/helderberto/grove/internal/session"
)

type headerState struct {
	Live, Gone int
	ShowGone   bool
	Agent      string
}

func headerText(s headerState, t Theme) string {
	muted := lipgloss.NewStyle().Foreground(t.Muted)
	gone := fmt.Sprintf("%d gone", s.Gone)
	if s.Gone > 0 {
		if !s.ShowGone {
			gone += " (hidden)"
		}
		gone = lipgloss.NewStyle().Foreground(t.Gone).Render(gone)
	} else {
		gone = muted.Render(gone)
	}
	agent := s.Agent
	if agent == "" {
		agent = "all agents"
	}
	sep := muted.Render(" · ")
	return muted.Render("grove") + sep + muted.Render(fmt.Sprintf("%d live", s.Live)) + sep + gone + sep + muted.Render(agent)
}

func (m Model) header() string {
	s := headerState{ShowGone: m.showGone}
	for _, x := range m.sessions {
		if x.Status == session.StatusGone {
			s.Gone++
		} else {
			s.Live++
		}
	}
	return headerText(s, m.theme)
}
