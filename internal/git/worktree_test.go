package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return string(data)
}

func TestParse(t *testing.T) {
	tests := []struct {
		fixture string
		want    Worktree
	}{
		{"main.txt", Worktree{Path: "/synthetic/repo", Branch: "main", Head: strings.Repeat("1", 40)}},
		{"linked.txt", Worktree{Path: "/synthetic/repo/.claude/worktrees/feat-x", Branch: "feat/x", Head: strings.Repeat("2", 40)}},
		{"detached.txt", Worktree{Path: "/synthetic/detached", Head: strings.Repeat("3", 40), Detached: true}},
		{"prunable.txt", Worktree{Path: "/synthetic/gone", Branch: "old", Head: strings.Repeat("4", 40), Prunable: true}},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			got := Parse(readFixture(t, tt.fixture))
			assert.Equal(t, []Worktree{tt.want}, got)
		})
	}
}

func TestParseMultiple(t *testing.T) {
	var all strings.Builder
	for _, f := range []string{"main.txt", "linked.txt", "detached.txt", "prunable.txt"} {
		all.WriteString(readFixture(t, f))
	}
	got := Parse(all.String())
	require.Len(t, got, 4)
	assert.Equal(t, "/synthetic/repo/.claude/worktrees/feat-x", got[1].Path)
	assert.True(t, got[3].Prunable)
}

func TestParseEmpty(t *testing.T) {
	assert.Empty(t, Parse(""))
}
