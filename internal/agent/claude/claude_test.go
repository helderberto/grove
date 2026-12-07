package claude

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
)

func byID(t *testing.T, list []session.Session) map[string]session.Session {
	t.Helper()
	m := map[string]session.Session{}
	for _, s := range list {
		m[s.ID] = s
	}
	return m
}

func TestSessions(t *testing.T) {
	list, err := New("testdata").Sessions()
	if err != nil {
		t.Fatal(err)
	}
	got := byID(t, list)
	if len(got) != 4 {
		t.Fatalf("want 4 sessions (no-prompt skipped), got %d", len(got))
	}

	a := got["aaaa1111"]
	if a.Agent != "claude" || a.Cwd != "/synthetic/repo-one/.claude/worktrees/feat-x" {
		t.Errorf("a: %+v", a)
	}
	if a.Repo != "repo-one" || a.Worktree != "feat-x" || a.Status != session.StatusGone {
		t.Errorf("a derived: %+v", a)
	}
	if a.Branch != "feat-y" {
		t.Errorf("branch should be the latest, got %q", a.Branch)
	}
	if a.FirstPrompt != "fix the parser please second block" {
		t.Errorf("prompt %q", a.FirstPrompt)
	}
	if want := time.Date(2026, 1, 2, 10, 5, 0, 0, time.UTC); !a.LastActive.Equal(want) {
		t.Errorf("last active %v", a.LastActive)
	}

	b := got["bbbb2222"]
	if b.FirstPrompt != "hello world" || b.Worktree != "" || b.Repo != "repo-two" {
		t.Errorf("b: %+v", b)
	}
	if want := time.Date(2026, 2, 1, 9, 0, 0, 0, time.UTC); !b.LastActive.Equal(want) {
		t.Errorf("attachment lines count for activity: %v", b.LastActive)
	}

	if n := len([]rune(got["dddd4444"].FirstPrompt)); n != 200 {
		t.Errorf("truncate: %d", n)
	}
}

func TestFirstAndLastPrompt(t *testing.T) {
	list, err := New("testdata").Sessions()
	if err != nil {
		t.Fatal(err)
	}
	got := byID(t, list)
	cases := []struct {
		id, first, last string
	}{
		{"eeee5555", "first ask", "third ask"},
		{"aaaa1111", "fix the parser please second block", "fix the parser please second block"},
		{"bbbb2222", "hello world", "hello world"},
	}
	for _, c := range cases {
		s := got[c.id]
		if s.FirstPrompt != c.first || s.LastPrompt != c.last {
			t.Errorf("%s: first %q last %q", c.id, s.FirstPrompt, s.LastPrompt)
		}
	}
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	if err != nil || len(list) != 0 {
		t.Errorf("got %v %v", list, err)
	}
}

func TestSessionsHugeLine(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "p")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	huge := `{"type":"file-history-snapshot","blob":"` + strings.Repeat("x", 5<<20) + `"}`
	user := `{"type":"user","cwd":"` + root + `","sessionId":"s1","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi"}}`
	if err := os.WriteFile(filepath.Join(dir, "s1.jsonl"), []byte(huge+"\n"+user+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	list, err := New(root).Sessions()
	if err != nil || len(list) != 1 || list[0].Status != session.StatusLive {
		t.Errorf("got %+v %v", list, err)
	}
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	if want := []string{"claude", "--resume", "abc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestName(t *testing.T) {
	if New("x").Name() != "claude" {
		t.Fail()
	}
}
