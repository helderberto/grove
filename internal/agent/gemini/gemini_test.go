package gemini

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
)

func TestSessions(t *testing.T) {
	list, err := New("testdata").Sessions()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]session.Session{}
	for _, s := range list {
		got[s.ID] = s
	}
	if len(got) != 2 {
		t.Fatalf("want 2 sessions, got %+v", list)
	}

	a := got["aaaa1111-0000-0000-0000-000000000001"]
	if a.Agent != "gemini" || a.Cwd != "/synthetic/repo-one" || a.Repo != "repo-one" {
		t.Errorf("a: %+v", a)
	}
	if a.Branch != "" || a.Status != session.StatusGone {
		t.Errorf("a derived: %+v", a)
	}
	if a.FirstPrompt != "fix the parser please" {
		t.Errorf("prompt %q", a.FirstPrompt)
	}
	if want := time.Date(2026, 1, 2, 10, 5, 0, 0, time.UTC); !a.LastActive.Equal(want) {
		t.Errorf("last active %v", a.LastActive)
	}

	c := got["cccc3333"]
	if c.Cwd != "/synthetic/repo-three" || c.FirstPrompt != "hello world" {
		t.Errorf("projects.json fallback: %+v", c)
	}
	if want := time.Date(2026, 2, 1, 9, 30, 0, 0, time.UTC); !c.LastActive.Equal(want) {
		t.Errorf("c last active %v", c.LastActive)
	}
	if list[0].ID != "cccc3333" {
		t.Errorf("not sorted by recent: %v", list[0].ID)
	}
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	if err != nil || len(list) != 0 {
		t.Errorf("got %v %v", list, err)
	}
}

func TestSessionsMtimeFallback(t *testing.T) {
	root := t.TempDir()
	cwd := t.TempDir()
	chats := filepath.Join(root, "tmp", "slug", "chats")
	if err := os.MkdirAll(chats, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tmp", "slug", ".project_root"), []byte(cwd), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(chats, "session-x-s1.jsonl")
	body := `{"sessionId":"s1"}` + "\n" + `{"type":"user","content":"hi"}` + "\n"
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	mtime := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	if err := os.Chtimes(file, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	list, err := New(root).Sessions()
	if err != nil || len(list) != 1 {
		t.Fatalf("got %+v %v", list, err)
	}
	if !list[0].LastActive.Equal(mtime) || list[0].Status != session.StatusLive {
		t.Errorf("got %+v", list[0])
	}
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("GEMINI_CLI_HOME", "/synthetic/home")
	if got, err := DefaultRoot(); err != nil || got != "/synthetic/home/.gemini" {
		t.Errorf("env: %q %v", got, err)
	}
	t.Setenv("GEMINI_CLI_HOME", "")
	home, _ := os.UserHomeDir()
	if got, err := DefaultRoot(); err != nil || got != filepath.Join(home, ".gemini") {
		t.Errorf("home: %q %v", got, err)
	}
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	if want := []string{"gemini", "--resume", "abc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestName(t *testing.T) {
	if New("x").Name() != "gemini" {
		t.Fail()
	}
}
