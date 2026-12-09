package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const changelogFixture = `# Changelog

## [Unreleased]

### Fixed

- Bug.

## [0.2.0] - 2026-12-09

### Added

- Thing.

[Unreleased]: https://github.com/o/r/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/o/r/compare/v0.1.0...v0.2.0
`

func setup(t *testing.T) (env, *bytes.Buffer) {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(changelogFixture), 0o644))
	var out bytes.Buffer
	return env{Dir: dir, Now: func() time.Time { return time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC) }, Stdout: &out}, &out
}

func TestRunCut(t *testing.T) {
	e, out := setup(t)
	require.NoError(t, run([]string{"cut"}, e))
	assert.Equal(t, "0.2.1\n", out.String())
	body, _ := os.ReadFile(filepath.Join(e.Dir, "CHANGELOG.md"))
	assert.Contains(t, string(body), "## [0.2.1] - 2026-12-10\n\n### Fixed")
}

func TestRunNotes(t *testing.T) {
	e, out := setup(t)
	require.NoError(t, run([]string{"notes", "v0.2.0"}, e))
	assert.Equal(t, "### Added\n\n- Thing.\n", out.String())
}

func TestRunErrors(t *testing.T) {
	cases := map[string][]string{
		"no command":      nil,
		"unknown command": {"ship"},
		"notes no tag":    {"notes"},
		"missing version": {"notes", "v9.9.9"},
	}
	for name, args := range cases {
		e, _ := setup(t)
		assert.Error(t, run(args, e), name)
	}
}

func TestRunMissingChangelog(t *testing.T) {
	e, _ := setup(t)
	e.Dir = t.TempDir()
	assert.Error(t, run([]string{"cut"}, e))
}

func TestRunCutNothingToRelease(t *testing.T) {
	e, _ := setup(t)
	empty := strings.Replace(changelogFixture, "### Fixed\n\n- Bug.\n\n", "", 1)
	require.NoError(t, os.WriteFile(filepath.Join(e.Dir, "CHANGELOG.md"), []byte(empty), 0o644))
	assert.Error(t, run([]string{"cut"}, e))
}
