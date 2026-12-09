package session

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAppendText(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		texts []string
		want  string
	}{
		{"lowercases and collapses", []string{"  Fix   The\n\tParser "}, "fix the parser"},
		{"joins with space", []string{"One", "Two"}, "one two"},
		{"skips blank", []string{"a", "  ", "b"}, "a b"},
		{"none", nil, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var s Session
			for _, x := range c.texts {
				s.AppendText(x)
			}
			assert.Equal(t, c.want, s.Text)
		})
	}
}

func TestAppendTextCap(t *testing.T) {
	t.Parallel()
	var s Session
	s.AppendText(strings.Repeat("é", MaxText))
	assert.LessOrEqual(t, len(s.Text), MaxText)
	assert.True(t, strings.HasSuffix(s.Text, "é"))
	before := s.Text
	s.AppendText("more")
	assert.Equal(t, before, s.Text)
}

func TestAddFile(t *testing.T) {
	t.Parallel()
	var s Session
	for _, p := range []string{"/a/b.go", "", "/a/b.go", "/c.go"} {
		s.AddFile(p)
	}
	assert.Equal(t, []string{"/a/b.go", "/c.go"}, s.Files)
}
