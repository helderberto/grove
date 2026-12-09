package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

func TestRunWritesBothFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "README.md"), "# grove\n")
	writeFile(t, filepath.Join(root, "CONTRIBUTING.md"), "# Contributing\n")
	require.NoError(t, os.MkdirAll(filepath.Join(root, "site", "public"), 0o750))
	require.NoError(t, run(root))
	for name, want := range map[string]string{"llms.txt": "/llms-full.txt", "llms-full.txt": "# Contributing"} {
		body, err := os.ReadFile(filepath.Join(root, "site", "public", name))
		require.NoError(t, err, name)
		assert.Contains(t, string(body), want, name)
	}
}

func TestRunErrors(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		prepare func(t *testing.T, root string)
	}{
		{name: "no readme", prepare: func(*testing.T, string) {}},
		{name: "no public folder", prepare: func(t *testing.T, root string) {
			t.Helper()
			writeFile(t, filepath.Join(root, "README.md"), "x")
			writeFile(t, filepath.Join(root, "CONTRIBUTING.md"), "x")
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			c.prepare(t, root)
			assert.Error(t, run(root))
		})
	}
}
