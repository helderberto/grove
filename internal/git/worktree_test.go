package git

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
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
			if want := []Worktree{tt.want}; !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestParseMultiple(t *testing.T) {
	var all strings.Builder
	for _, f := range []string{"main.txt", "linked.txt", "detached.txt", "prunable.txt"} {
		all.WriteString(readFixture(t, f))
	}
	got := Parse(all.String())
	if len(got) != 4 {
		t.Fatalf("want 4 worktrees, got %d: %+v", len(got), got)
	}
	if got[1].Path != "/synthetic/repo/.claude/worktrees/feat-x" || !got[3].Prunable {
		t.Errorf("got %+v", got)
	}
}

func TestParseEmpty(t *testing.T) {
	if got := Parse(""); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}
