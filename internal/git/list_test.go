package git

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestList(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", "main", dir).CombinedOutput()
	require.NoError(t, err, "git init: %s", out)
	got, err := List(t.Context(), dir)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, dir, got[0].Path)
	assert.Equal(t, "main", got[0].Branch)
}

func TestListNotARepo(t *testing.T) {
	_, err := List(t.Context(), t.TempDir())
	assert.Error(t, err, "want error outside a repo")
}
