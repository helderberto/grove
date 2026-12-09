package session

import (
	"slices"
	"strings"
)

type Transcript struct {
	turns strings.Builder
	files []string
}

func (t *Transcript) Add(role, text string) {
	text = strings.Join(strings.Fields(text), " ")
	if text == "" {
		return
	}
	t.turns.WriteString(role + ": " + text + "\n")
}

func (t *Transcript) AddFile(path string) {
	if path == "" || slices.Contains(t.files, path) {
		return
	}
	t.files = append(t.files, path)
}

func (t *Transcript) String() string {
	out := t.turns.String()
	if len(t.files) > 0 {
		out += "files touched: " + strings.Join(t.files, ", ") + "\n"
	}
	return out
}
