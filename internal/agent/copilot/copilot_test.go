package copilot

import (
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
	if len(list) != 2 {
		t.Fatalf("want 2 sessions (no prompt and malformed skipped), got %+v", list)
	}

	a := list[0]
	if a.ID != "aaaaaaaa-0000-4000-8000-000000000001" || a.Agent != "copilot" {
		t.Errorf("a: %+v", a)
	}
	if a.Cwd != "/synthetic/repo-one" || a.Repo != "repo-one" || a.Branch != "feat-x" || a.Status != session.StatusGone {
		t.Errorf("a fields: %+v", a)
	}
	if a.FirstPrompt != "fix the parser please" {
		t.Errorf("prompt %q", a.FirstPrompt)
	}
	if want := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC); !a.LastActive.Equal(want) {
		t.Errorf("last active %v", a.LastActive)
	}

	b := list[1]
	if b.ID != "bbbbbbbb-0000-4000-8000-000000000002" || b.FirstPrompt != "Write release notes" {
		t.Errorf("b falls back to name: %+v", b)
	}
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	if err != nil || len(list) != 0 {
		t.Errorf("got %v %v", list, err)
	}
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("COPILOT_HOME", "/synthetic/copilot")
	if got, err := DefaultRoot(); err != nil || got != "/synthetic/copilot" {
		t.Errorf("env: %q %v", got, err)
	}
	t.Setenv("COPILOT_HOME", "")
	t.Setenv("HOME", "/synthetic/home")
	if got, err := DefaultRoot(); err != nil || got != filepath.Join("/synthetic/home", ".copilot") {
		t.Errorf("home: %q %v", got, err)
	}
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	if want := []string{"copilot", "--resume=abc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestName(t *testing.T) {
	if New("x").Name() != "copilot" {
		t.Fail()
	}
}
