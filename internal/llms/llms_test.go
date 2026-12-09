package llms

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFullDropsHTMLLines(t *testing.T) {
	got := Full(Sources{Readme: "<p align=\"center\"><img src=\"b.png\"></p>\n\n# grove\n\nbody\n", Contributing: "# Contributing\n"})
	assert.NotContains(t, got, "<img")
	for _, want := range []string{"# grove\n\nbody", "# Contributing"} {
		assert.Contains(t, got, want)
	}
}

func TestIndexLinksFullDocs(t *testing.T) {
	got := Index()
	for _, want := range []string{"# grove\n", "> ", "/llms-full.txt", "README.md", "CHANGELOG.md"} {
		assert.Contains(t, got, want)
	}
}

func TestCommittedFilesAreCurrent(t *testing.T) {
	src, err := Read("../..")
	require.NoError(t, err)
	cases := map[string]string{"../../site/public/llms.txt": Index(), "../../site/public/llms-full.txt": Full(src)}
	for path, want := range cases {
		got, err := os.ReadFile(path)
		require.NoError(t, err, path)
		assert.Equal(t, want, string(got), "%s is stale: run make site-docs", path)
	}
}

func TestReadMissingFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	_, err := Read(root)
	require.Error(t, err, "no README")
	require.NoError(t, os.WriteFile(filepath.Join(root, "README.md"), []byte("x"), 0o600))
	_, err = Read(root)
	assert.Error(t, err, "no CONTRIBUTING")
}
