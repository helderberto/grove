package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "grove", "config.toml")
	require.NoError(t, Init(path))
	got, err := Load(path)
	require.NoError(t, err)
	assert.Equal(t, Default(), got, "written file loads as default")
	body, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Contains(t, string(body), "#")
	assert.Contains(t, string(body), "group_by_repo = false")
	assert.ErrorContains(t, Init(path), "exists", "second init")
}
