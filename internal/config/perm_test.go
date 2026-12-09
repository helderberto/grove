package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestWritersKeepFilesPrivate(t *testing.T) {
	cases := []struct {
		name  string
		write func(path string) error
	}{
		{"init", Init},
		{"save", func(path string) error { return Save(path, Default()) }},
		{"favorites", func(path string) error { return WriteFavorites(path, []string{"a"}) }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "grove", "file")
			if err := c.write(path); err != nil {
				t.Fatal(err)
			}
			assertMode(t, filepath.Dir(path), 0o700)
			assertMode(t, path, 0o600)
		})
	}
}

func assertMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s mode %o, want %o", path, got, want)
	}
}
