package git

import (
	"os/exec"
	"path/filepath"
	"testing"
)

func TestList(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.CommandContext(t.Context(), "git", "init", "-q", "-b", "main", dir).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	got, err := List(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Path != dir || got[0].Branch != "main" {
		t.Errorf("got %+v", got)
	}
}

func TestListNotARepo(t *testing.T) {
	if _, err := List(t.Context(), t.TempDir()); err == nil {
		t.Error("want error outside a repo")
	}
}
