package cli

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/helderberto/grove/internal/session"
)

func writeLs(w io.Writer, list []session.Session) {
	for _, s := range list {
		fmt.Fprintln(w, strings.Join([]string{
			s.ID, s.Agent, string(s.Status), s.LastActive.UTC().Format(time.RFC3339),
			s.Repo, s.Worktree, s.Branch, s.Cwd, s.FirstPrompt,
			strings.Join(strings.Fields(s.Title), " "), s.Run,
		}, "\t"))
	}
}
