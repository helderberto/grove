package claude

import (
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/helderberto/grove/internal/session"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeSession(tb testing.TB, root, id string) string {
	tb.Helper()
	dir := filepath.Join(root, "p")
	require.NoError(tb, os.MkdirAll(dir, 0o755))
	path := filepath.Join(dir, id+".jsonl")
	line := `{"type":"user","cwd":"/synthetic/` + id + `","sessionId":"` + id + `","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi ` + id + `"}}` + "\n"
	require.NoError(tb, os.WriteFile(path, []byte(line), 0o600))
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
	require.NoError(t, err)
	return len(list), int(c.n.Load())
}

func TestSessionsCache(t *testing.T) {
	root := t.TempDir()
	cachePath := filepath.Join(t.TempDir(), "grove", "sessions.json")
	touched := writeSession(t, root, "a")
	writeSession(t, root, "b")
	deleted := writeSession(t, root, "c")
	require.NoError(t, os.WriteFile(filepath.Join(root, "p", "empty.jsonl"), []byte("{}\n"), 0o600))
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
			require.NoError(t, os.Chtimes(touched, time.Now(), time.Now().Add(time.Hour)))
		}, 3, 1},
		{"deleted is dropped", func() {
			require.NoError(t, os.Remove(deleted))
		}, 2, 0},
	}
	for _, s := range steps {
		s.change()
		n, parsed := c.run(t)
		assert.Equal(t, s.sessions, n, "%s: sessions", s.name)
		assert.Equal(t, s.wantParsed, parsed, "%s: parsed", s.name)
	}
	entries := loadCache(cachePath)
	assert.NotContains(t, entries, deleted)
	assert.Len(t, entries, 3)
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
			require.NoError(t, corrupt(cachePath))
			n, parsed := newCounted(root, cachePath).run(t)
			assert.Equal(t, 1, n, "sessions")
			assert.Equal(t, 1, parsed, "parsed")
		})
	}
}

func TestSessionsCacheRebuildsAfterCorrupt(t *testing.T) {
	root := t.TempDir()
	writeSession(t, root, "a")
	cachePath := filepath.Join(t.TempDir(), "sessions.json")
	require.NoError(t, os.WriteFile(cachePath, []byte("garbage"), 0o600))
	c := newCounted(root, cachePath)
	n, parsed := c.run(t)
	assert.Equal(t, 1, n, "sessions after corrupt cache")
	assert.Equal(t, 1, parsed, "parsed after corrupt cache")
	n, parsed = c.run(t)
	assert.Equal(t, 1, n, "sessions from rebuilt cache")
	assert.Equal(t, 0, parsed, "parsed from rebuilt cache")
}

func TestSessionsCacheRecomputesStatus(t *testing.T) {
	root := t.TempDir()
	live := t.TempDir()
	dir := filepath.Join(root, "p")
	require.NoError(t, os.MkdirAll(dir, 0o755))
	line := `{"type":"user","cwd":"` + live + `","sessionId":"s","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi"}}` + "\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(line), 0o600))
	c := New(root).WithCache(filepath.Join(t.TempDir(), "sessions.json"))
	_, err := c.Sessions()
	require.NoError(t, err)
	require.NoError(t, os.Remove(live))
	list, err := c.Sessions()
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, session.StatusGone, list[0].Status)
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
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestSaveCacheKeepsFilesPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "sessions.json")
	saveCache(path, entries{})
	for p, want := range map[string]os.FileMode{filepath.Dir(path): 0o700, path: 0o600} {
		info, err := os.Stat(p)
		require.NoError(t, err)
		assert.Equal(t, want, info.Mode().Perm(), "path %s", p)
	}
}

func TestSessionsCacheDiscardsOldVersion(t *testing.T) {
	root := t.TempDir()
	path := writeSession(t, root, "a")
	info, err := os.Stat(path)
	require.NoError(t, err)
	cachePath := filepath.Join(t.TempDir(), "sessions.json")
	old := `{"` + path + `":{"size":` + strconv.FormatInt(info.Size(), 10) + `,"mtime":` + strconv.FormatInt(info.ModTime().UnixNano(), 10) + `,"session":{"ID":"a","Cwd":"/synthetic/a","FirstPrompt":"hi a"}}}`
	require.NoError(t, os.WriteFile(cachePath, []byte(old), 0o600))
	_, parsed := newCounted(root, cachePath).run(t)
	assert.Equal(t, 1, parsed)
}
