package session

import (
	"slices"
	"strings"
)

const MaxText = 16 << 10

func (s *Session) AppendText(text string) {
	if len(s.Text) >= MaxText {
		return
	}
	text = strings.ToLower(strings.Join(strings.Fields(text), " "))
	if text == "" {
		return
	}
	if s.Text != "" {
		text = " " + text
	}
	room := MaxText - len(s.Text)
	if len(text) > room {
		text = strings.ToValidUTF8(text[:room], "")
	}
	s.Text += text
}

func (s *Session) AddFile(path string) {
	if path == "" || slices.Contains(s.Files, path) {
		return
	}
	s.Files = append(s.Files, path)
}
