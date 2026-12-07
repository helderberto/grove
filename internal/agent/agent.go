package agent

import "github.com/helderberto/grove/internal/session"

type Agent interface {
	Name() string
	Sessions() ([]session.Session, error)
	ResumeCmd(s session.Session) []string
}
