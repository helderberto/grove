package git

import (
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"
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
			if got := ParseStatus(readFixture(t, tt.fixture)); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestReadStatus(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	got, err := ReadStatus(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.Branch != "main" || got.Upstream != "" || len(got.Files) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestReadStatusNotARepo(t *testing.T) {
	if _, err := ReadStatus(t.Context(), t.TempDir()); err == nil {
		t.Error("want error outside a repo")
	}
}
