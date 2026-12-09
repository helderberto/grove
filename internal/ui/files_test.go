package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRelativePath(t *testing.T) {
	t.Parallel()
	cases := []struct{ cwd, path, want string }{
		{"/w/grove", "/w/grove/a/b.go", "a/b.go"},
		{"/w/grove/", "/w/grove/a.go", "a.go"},
		{"/w/grove", "/w/grove-other/a.go", "/w/grove-other/a.go"},
		{"/w/grove", "/x/a.go", "/x/a.go"},
		{"", "/x/a.go", "/x/a.go"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, relativePath(c.cwd, c.path), "%s %s", c.cwd, c.path)
	}
}
