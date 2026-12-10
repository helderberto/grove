package main

import (
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionFrom(t *testing.T) {
	built := &debug.BuildInfo{Main: debug.Module{Version: "v0.1.0"}}
	devel := &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}}
	cases := []struct {
		v    string
		info *debug.BuildInfo
		want string
	}{
		{"1.0.0", built, "1.0.0"},
		{"dev", built, "v0.1.0"},
		{"dev", devel, "dev"},
		{"dev", nil, "dev"},
	}
	for _, c := range cases {
		assert.Equal(t, c.want, versionFrom(c.v, c.info), "%v", c)
	}
}

func TestDefaultAgents(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("COPILOT_HOME", "")
	t.Setenv("GEMINI_CLI_HOME", "")
	t.Setenv("CODEX_HOME", "")
	got, err := defaultAgents()
	require.NoError(t, err)
	var names []string
	for _, a := range got {
		names = append(names, a.Name())
	}
	assert.Equal(t, []string{"claude", "codex", "grok", "copilot", "gemini", "sandwright"}, names)
}
