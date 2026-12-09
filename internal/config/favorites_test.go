package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFavoritesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "favorites")
	require.NoError(t, WriteFavorites(path, []string{"b", "a"}))
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "a\nb\n", string(body))
	got, err := ReadFavorites(path)
	require.NoError(t, err)
	assert.Equal(t, []string{"a", "b"}, got)
}

func TestReadFavorites(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name, body string
		want       []string
	}{
		{"skips blank lines and spaces", "a\n\n  b  \n", []string{"a", "b"}},
		{"empty file", "", nil},
	}
	for _, c := range cases {
		path := filepath.Join(dir, c.name)
		require.NoError(t, os.WriteFile(path, []byte(c.body), 0o644), c.name)
		got, err := ReadFavorites(path)
		require.NoError(t, err, c.name)
		assert.Equal(t, c.want, got, c.name)
	}
}

func TestReadFavoritesMissingFile(t *testing.T) {
	got, err := ReadFavorites(filepath.Join(t.TempDir(), "none"))
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestFavoritesPath(t *testing.T) {
	assert.Equal(t, "/c/grove/favorites", FavoritesPath("/c/grove/config.toml"))
}
