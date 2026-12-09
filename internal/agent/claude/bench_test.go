package claude

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const benchFiles = 300

func writeBenchSessions(b *testing.B) string {
	b.Helper()
	root := b.TempDir()
	reply := `{"type":"assistant","cwd":"/synthetic/r","timestamp":"2026-01-01T00:01:00Z","message":{"content":"` + strings.Repeat("y", 1024) + `"}}` + "\n"
	for i := range benchFiles {
		dir := filepath.Join(root, fmt.Sprintf("proj-%d", i%10))
		require.NoError(b, os.MkdirAll(dir, 0o755))
		id := fmt.Sprintf("s%04d", i)
		user := `{"type":"user","cwd":"/synthetic/r","sessionId":"` + id + `","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi"}}` + "\n"
		body := user + strings.Repeat(reply, 100)
		require.NoError(b, os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(body), 0o600))
	}
	return root
}

func BenchmarkSessions(b *testing.B) {
	root := writeBenchSessions(b)
	b.Run("cold", func(b *testing.B) {
		dir := b.TempDir()
		for i := 0; b.Loop(); i++ {
			c := New(root).WithCache(filepath.Join(dir, fmt.Sprintf("%d.json", i)))
			_, err := c.Sessions()
			require.NoError(b, err)
		}
	})
	b.Run("warm", func(b *testing.B) {
		c := New(root).WithCache(filepath.Join(b.TempDir(), "sessions.json"))
		_, err := c.Sessions()
		require.NoError(b, err)
		for b.Loop() {
			_, err := c.Sessions()
			require.NoError(b, err)
		}
	})
}
