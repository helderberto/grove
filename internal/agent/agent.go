package agent

import (
	"context"

	"github.com/helderberto/grove/internal/session"
)

type Agent interface {
	Name() string
	Sessions() ([]session.Session, error)
	ResumeCmd(s session.Session) []string
}

type Transcriber interface {
	Transcript(ctx context.Context, s session.Session) (string, error)
}
