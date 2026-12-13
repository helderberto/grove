package git

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDiffCmd(t *testing.T) {
	t.Parallel()
	cmd := DiffCmd(t.Context(), "/w/grove")
	assert.Equal(t, []string{"git", "-C", "/w/grove", "diff", "HEAD"}, cmd.Args)
}
