package cli

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
)

type fakeAgent struct {
	name string
	list []session.Session
	err  error
}

func (f fakeAgent) Name() string                         { return f.name }
func (f fakeAgent) Sessions() ([]session.Session, error) { return f.list, f.err }
func (f fakeAgent) ResumeCmd(s session.Session) []string { return []string{f.name, "--resume", s.ID} }

var (
	t0   = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	live = session.Session{Agent: "claude", ID: "id-live", Repo: "grove", Worktree: "wt", Branch: "main", Cwd: "/w/grove", FirstPrompt: "hello there", Status: session.StatusLive, LastActive: t0.Add(time.Hour)}
	gone = session.Session{Agent: "claude", ID: "id-gone", Repo: "old", Branch: "dev", Cwd: "/w/old", FirstPrompt: "bye", Status: session.StatusGone, LastActive: t0}
)

type harness struct {
	out, errOut bytes.Buffer
	env         Env
	picked      struct {
		list []session.Session
		opts PickOptions
		ran  bool
	}
	environ map[string]string
	pick    *session.Session
	resumed []string
}

func newHarness(agents ...fakeAgent) *harness {
	h := &harness{}
	for _, a := range agents {
		h.env.Agents = append(h.env.Agents, a)
	}
	h.env.Stdout, h.env.Stderr, h.env.Version = &h.out, &h.errOut, "v1.2.3"
	h.env.Getenv = func(k string) string { return h.environ[k] }
	h.env.Pick = func(list []session.Session, opts PickOptions) (*session.Session, error) {
		h.picked.list, h.picked.opts, h.picked.ran = list, opts, true
		return h.pick, nil
	}
	h.env.Resume = func(cmd []string, cwd string) error {
		h.resumed = append([]string{cwd}, cmd...)
		return nil
	}
	return h
}

func TestLsHidesGoneByDefault(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
	if code := Run(t.Context(), []string{"ls"}, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
	if len(lines) != 1 {
		t.Fatalf("lines %v", lines)
	}
	want := strings.Join([]string{"id-live", "claude", "live", "2026-01-01T01:00:00Z", "grove", "wt", "main", "/w/grove", "hello there"}, "\t")
	if lines[0] != want {
		t.Errorf("got %q want %q", lines[0], want)
	}
}

func TestLsAllIncludesGoneSortedNewestFirst(t *testing.T) {
	for _, args := range [][]string{{"ls", "--all"}, {"--all", "ls"}} {
		h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone}}, fakeAgent{name: "codex", list: []session.Session{live}})
		if code := Run(t.Context(), args, h.env); code != 0 {
			t.Fatalf("%v: code %d", args, code)
		}
		lines := strings.Split(strings.TrimSpace(h.out.String()), "\n")
		if len(lines) != 2 || !strings.HasPrefix(lines[0], "id-live") || !strings.HasPrefix(lines[1], "id-gone") {
			t.Errorf("%v: %v", args, lines)
		}
	}
}

func TestVersionAndHelp(t *testing.T) {
	h := newHarness()
	if code := Run(t.Context(), []string{"--version"}, h.env); code != 0 || strings.TrimSpace(h.out.String()) != "grove v1.2.3" {
		t.Errorf("version: %d %q", code, h.out.String())
	}
	h = newHarness()
	if code := Run(t.Context(), []string{"--help"}, h.env); code != 0 || !strings.Contains(h.errOut.String()+h.out.String(), "Usage") {
		t.Errorf("help: %d %q", code, h.errOut.String())
	}
}

func TestUnknownCommand(t *testing.T) {
	h := newHarness()
	if code := Run(t.Context(), []string{"nope"}, h.env); code != 2 {
		t.Errorf("code %d", code)
	}
	if code := Run(t.Context(), []string{"--bogus"}, h.env); code != 2 {
		t.Errorf("flag code %d", code)
	}
}

func TestPickerResumesChosen(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{gone, live}})
	h.pick = &live
	if code := Run(t.Context(), nil, h.env); code != 0 {
		t.Fatalf("code %d: %s", code, h.errOut.String())
	}
	if len(h.picked.list) != 2 || h.picked.opts.ShowGone {
		t.Errorf("picker got %d sessions showGone=%v", len(h.picked.list), h.picked.opts.ShowGone)
	}
	if want := "/w/grove claude --resume id-live"; strings.Join(h.resumed, " ") != want {
		t.Errorf("resumed %v", h.resumed)
	}
}

func TestPickerAllFlagShowsGone(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	Run(t.Context(), []string{"--all"}, h.env)
	if !h.picked.opts.ShowGone {
		t.Error("showGone should be true")
	}
}

func TestPickerIcons(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		environ map[string]string
		want    bool
	}{
		{"default", nil, nil, false},
		{"flag", []string{"--icons"}, nil, true},
		{"env", nil, map[string]string{"GROVE_ICONS": "1"}, true},
		{"env off", nil, map[string]string{"GROVE_ICONS": "0"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
			h.environ = c.environ
			Run(t.Context(), c.args, h.env)
			if h.picked.opts.Icons != c.want {
				t.Errorf("icons %v", h.picked.opts.Icons)
			}
		})
	}
}

func TestPickerCancelDoesNotResume(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", list: []session.Session{live}})
	if code := Run(t.Context(), nil, h.env); code != 0 || h.resumed != nil {
		t.Errorf("code %d resumed %v", code, h.resumed)
	}
}

func TestAgentErrorReported(t *testing.T) {
	h := newHarness(fakeAgent{name: "claude", err: errors.New("boom")})
	if code := Run(t.Context(), []string{"ls"}, h.env); code != 1 || !strings.Contains(h.errOut.String(), "boom") {
		t.Errorf("code %d err %q", code, h.errOut.String())
	}
}
