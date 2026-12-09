package claude

import (
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
)

func writeSession(tb testing.TB, root, id string) string {
	tb.Helper()
	dir := filepath.Join(root, "p")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		tb.Fatal(err)
	}
	path := filepath.Join(dir, id+".jsonl")
	line := `{"type":"user","cwd":"/synthetic/` + id + `","sessionId":"` + id + `","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi ` + id + `"}}` + "\n"
	if err := os.WriteFile(path, []byte(line), 0o600); err != nil {
		tb.Fatal(err)
	}
	return path
}

type counted struct {
	*Claude
	n *atomic.Int32
}

func newCounted(root, cachePath string) counted {
	c := New(root).WithCache(cachePath)
	n := &atomic.Int32{}
	c.parse = func(p string) (session.Session, bool) {
		n.Add(1)
		return parseFile(p)
	}
	return counted{c, n}
}

func (c counted) run(t *testing.T) (int, int) {
	t.Helper()
	c.n.Store(0)
	list, err := c.Sessions()
	if err != nil {
		t.Fatal(err)
	}
	return len(list), int(c.n.Load())
}

func TestSessionsCache(t *testing.T) {
	root := t.TempDir()
	cachePath := filepath.Join(t.TempDir(), "grove", "sessions.json")
	touched := writeSession(t, root, "a")
	writeSession(t, root, "b")
	deleted := writeSession(t, root, "c")
	if err := os.WriteFile(filepath.Join(root, "p", "empty.jsonl"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := newCounted(root, cachePath)

	steps := []struct {
		name       string
		change     func()
		sessions   int
		wantParsed int
	}{
		{"cold parses all", func() {}, 3, 4},
		{"warm parses none", func() {}, 3, 0},
		{"touched reparses only it", func() {
			if err := os.Chtimes(touched, time.Now(), time.Now().Add(time.Hour)); err != nil {
				t.Fatal(err)
			}
		}, 3, 1},
		{"deleted is dropped", func() {
			if err := os.Remove(deleted); err != nil {
				t.Fatal(err)
			}
		}, 2, 0},
	}
	for _, s := range steps {
		s.change()
		n, parsed := c.run(t)
		if n != s.sessions || parsed != s.wantParsed {
			t.Errorf("%s: sessions %d parsed %d, want %d %d", s.name, n, parsed, s.sessions, s.wantParsed)
		}
	}
	entries := loadCache(cachePath)
	if _, ok := entries[deleted]; ok || len(entries) != 3 {
		t.Errorf("cache entries: %v", entries)
	}
}

func TestSessionsCorruptCache(t *testing.T) {
	cases := map[string]func(path string) error{
		"garbage":     func(p string) error { return os.WriteFile(p, []byte("not json{"), 0o600) },
		"wrong shape": func(p string) error { return os.WriteFile(p, []byte(`[1,2]`), 0o600) },
		"unreadable":  func(p string) error { return os.Mkdir(p, 0o755) },
	}
	for name, corrupt := range cases {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeSession(t, root, "a")
			cachePath := filepath.Join(t.TempDir(), "sessions.json")
			if err := corrupt(cachePath); err != nil {
				t.Fatal(err)
			}
			n, parsed := newCounted(root, cachePath).run(t)
			if n != 1 || parsed != 1 {
				t.Errorf("sessions %d parsed %d", n, parsed)
			}
		})
	}
}

func TestSessionsCacheRebuildsAfterCorrupt(t *testing.T) {
	root := t.TempDir()
	writeSession(t, root, "a")
	cachePath := filepath.Join(t.TempDir(), "sessions.json")
	if err := os.WriteFile(cachePath, []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := newCounted(root, cachePath)
	c.run(t)
	if n, parsed := c.run(t); n != 1 || parsed != 0 {
		t.Errorf("sessions %d parsed %d", n, parsed)
	}
}

func TestSessionsCacheRecomputesStatus(t *testing.T) {
	root := t.TempDir()
	live := t.TempDir()
	dir := filepath.Join(root, "p")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	line := `{"type":"user","cwd":"` + live + `","sessionId":"s","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi"}}` + "\n"
	if err := os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(line), 0o600); err != nil {
		t.Fatal(err)
	}
	c := New(root).WithCache(filepath.Join(t.TempDir(), "sessions.json"))
	if _, err := c.Sessions(); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(live); err != nil {
		t.Fatal(err)
	}
	list, err := c.Sessions()
	if err != nil || len(list) != 1 || list[0].Status != session.StatusGone {
		t.Errorf("got %+v %v", list, err)
	}
}

func TestDefaultCachePath(t *testing.T) {
	cases := []struct {
		name, xdg, home, want string
	}{
		{"xdg", "/x/cache", "/h", "/x/cache/grove/sessions.json"},
		{"fallback", "", "/h", "/h/.cache/grove/sessions.json"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_CACHE_HOME", tc.xdg)
			t.Setenv("HOME", tc.home)
			got, err := DefaultCachePath()
			if err != nil || got != tc.want {
				t.Errorf("got %q %v", got, err)
			}
		})
	}
}

func TestSaveCacheKeepsFilesPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "sessions.json")
	saveCache(path, entries{})
	for p, want := range map[string]os.FileMode{filepath.Dir(path): 0o700, path: 0o600} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != want {
			t.Errorf("%s mode %o, want %o", p, got, want)
		}
	}
}
