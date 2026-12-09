package git

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseStatus(t *testing.T) {
	tests := []struct {
		fixture string
		want    Status
	}{
		{"status-clean.txt", Status{Branch: "main", Upstream: "origin/main"}},
		{"status-ahead.txt", Status{Branch: "feat/x", Upstream: "origin/feat/x", Ahead: 3}},
		{"status-behind.txt", Status{Branch: "main", Upstream: "origin/main", Behind: 1}},
		{"status-changes.txt", Status{Branch: "main", Upstream: "origin/main", Ahead: 3, Behind: 1, Files: []FileChange{
			{Code: "M", Path: "internal/app.go"},
			{Code: "A", Path: "docs/new file.md"},
			{Code: "R", Path: "cmd/next.go"},
			{Code: "U", Path: "conflict.go"},
			{Code: "?", Path: "notes.txt"},
		}}},
		{"status-no-upstream.txt", Status{Branch: "scratch", Files: []FileChange{{Code: "?", Path: "draft.txt"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			assert.Equal(t, tt.want, ParseStatus(readFixture(t, tt.fixture)))
		})
	}
}

func TestReadStatus(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", "main", dir).CombinedOutput()
	require.NoError(t, err, "git init: %s", out)
	got, err := ReadStatus(t.Context(), dir)
	require.NoError(t, err)
	assert.Equal(t, "main", got.Branch)
	assert.Empty(t, got.Upstream)
	assert.Empty(t, got.Files)
}

func TestReadStatusNotARepo(t *testing.T) {
	_, err := ReadStatus(t.Context(), t.TempDir())
	assert.Error(t, err, "want error outside a repo")
}
