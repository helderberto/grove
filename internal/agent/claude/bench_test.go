package claude

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const benchFiles = 300

func writeBenchSessions(b *testing.B) string {
	b.Helper()
	root := b.TempDir()
	reply := `{"type":"assistant","cwd":"/synthetic/r","timestamp":"2026-01-01T00:01:00Z","message":{"content":"` + strings.Repeat("y", 1024) + `"}}` + "\n"
	for i := range benchFiles {
		dir := filepath.Join(root, fmt.Sprintf("proj-%d", i%10))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		id := fmt.Sprintf("s%04d", i)
		user := `{"type":"user","cwd":"/synthetic/r","sessionId":"` + id + `","timestamp":"2026-01-01T00:00:00Z","message":{"content":"hi"}}` + "\n"
		body := user + strings.Repeat(reply, 100)
		if err := os.WriteFile(filepath.Join(dir, id+".jsonl"), []byte(body), 0o600); err != nil {
			b.Fatal(err)
		}
	}
	return root
}

func BenchmarkSessions(b *testing.B) {
	root := writeBenchSessions(b)
	b.Run("cold", func(b *testing.B) {
		dir := b.TempDir()
		for i := 0; b.Loop(); i++ {
			c := New(root).WithCache(filepath.Join(dir, fmt.Sprintf("%d.json", i)))
			if _, err := c.Sessions(); err != nil {
				b.Fatal(err)
			}
		}
	})
	b.Run("warm", func(b *testing.B) {
		c := New(root).WithCache(filepath.Join(b.TempDir(), "sessions.json"))
		if _, err := c.Sessions(); err != nil {
			b.Fatal(err)
		}
		for b.Loop() {
			if _, err := c.Sessions(); err != nil {
				b.Fatal(err)
			}
		}
	})
}
