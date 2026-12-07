package grok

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
	var ids []string
	for _, s := range list {
		ids = append(ids, s.ID)
	}
	if want := []string{"g-normal", "g-title", "g-flat", "g-unhidden"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("ids %v want %v", ids, want)
	}

	n := list[0]
	want := session.Session{
		Agent: "grok", ID: "g-normal", Cwd: "/synthetic/repo-one", Branch: "feat-grok",
		LastActive:  time.Date(2026, 3, 1, 10, 30, 0, 5e8, time.UTC),
		FirstPrompt: "add a grok adapter", Repo: "repo-one", Status: session.StatusGone,
	}
	if !n.LastActive.Equal(want.LastActive) {
		t.Errorf("last active %v", n.LastActive)
	}
	n.LastActive = want.LastActive
	if n != want {
		t.Errorf("got %+v", n)
	}

	if p := list[1].FirstPrompt; p != "Fallback title" {
		t.Errorf("title fallback %q", p)
	}
	if want := time.Date(2026, 2, 1, 11, 0, 0, 0, time.UTC); !list[1].LastActive.Equal(want) {
		t.Errorf("updated_at fallback %v", list[1].LastActive)
	}
	if p := list[2].FirstPrompt; p != "flat shape" {
		t.Errorf("flat prompt %q", p)
	}
}

func TestSessionsMissingRoot(t *testing.T) {
	list, err := New(filepath.Join(t.TempDir(), "nope")).Sessions()
	if err != nil || len(list) != 0 {
		t.Errorf("got %v %v", list, err)
	}
}

func TestResumeCmd(t *testing.T) {
	got := New("x").ResumeCmd(session.Session{ID: "abc"})
	if want := []string{"grok", "--resume", "abc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

func TestName(t *testing.T) {
	if New("x").Name() != "grok" {
		t.Fail()
	}
}

func TestDefaultRoot(t *testing.T) {
	t.Setenv("GROK_HOME", "/synthetic/grok-home")
	if got, err := DefaultRoot(); err != nil || got != "/synthetic/grok-home" {
		t.Errorf("env: %q %v", got, err)
	}
	t.Setenv("GROK_HOME", "")
	t.Setenv("HOME", "/synthetic/home")
	if got, err := DefaultRoot(); err != nil || got != filepath.Join("/synthetic/home", ".grok") {
		t.Errorf("home: %q %v", got, err)
	}
}
