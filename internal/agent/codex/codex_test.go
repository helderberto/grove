package codex

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
)

const normalID = "11111111-1111-4111-8111-111111111111"

func TestSessions(t *testing.T) {
	list, err := New("testdata").Sessions()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("want only the interactive session with a prompt, got %+v", list)
	}
	s := list[0]
	want := session.Session{
		Agent:       "codex",
		ID:          normalID,
		Cwd:         "/synthetic/repo-one",
		Branch:      "feat-x",
		LastActive:  time.Date(2026, 1, 2, 10, 5, 0, 0, time.UTC),
		FirstPrompt: "fix the parser please",
		Repo:        "repo-one",
		Status:      session.StatusGone,
	}
	if !s.LastActive.Equal(want.LastActive) {
		t.Errorf("last active %v", s.LastActive)
	}
	s.LastActive = want.LastActive
	if !reflect.DeepEqual(s, want) {
		t.Errorf("got %+v", s)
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
	dir := filepath.Join(root, "sessions", "2026", "01", "01")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "rollout-x-s1.jsonl")
	body := `{"type":"session_meta","payload":{"id":"s1","cwd":"` + root + `","source":"cli"}}` + "\n" +
		`{"type":"event_msg","payload":{"type":"user_message","message":"hi"}}` + "\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	mtime := time.Date(2026, 3, 4, 5, 6, 7, 0, time.UTC)
	if err := os.Chtimes(path, mtime, mtime); err != nil {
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

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: normalID})
	if want := []string{"codex", "resume", normalID}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestName(t *testing.T) {
	if New("x").Name() != "codex" {
		t.Fail()
	}
}

func TestRootFrom(t *testing.T) {
	existing := t.TempDir()
	cases := []struct {
		env, home, want string
	}{
		{existing, "/h", existing},
		{"", "/h", "/h/.codex"},
		{filepath.Join(existing, "missing"), "/h", "/h/.codex"},
	}
	for _, c := range cases {
		if got := rootFrom(c.env, c.home); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}
