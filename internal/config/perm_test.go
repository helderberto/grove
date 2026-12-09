package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
			require.NoError(t, c.write(path))
			assertMode(t, filepath.Dir(path), 0o700)
			assertMode(t, path, 0o600)
		})
	}
}

func assertMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	assert.Equal(t, want, info.Mode().Perm(), path)
}
