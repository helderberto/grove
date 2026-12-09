package main

import (
	"bytes"
	"io/fs"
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
	body, err := os.ReadFile(filepath.Join(e.Dir, "CHANGELOG.md"))
	require.NoError(t, err)
	assert.Contains(t, string(body), "## [0.2.1] - 2026-12-10\n\n### Fixed")
}

func TestRunNotes(t *testing.T) {
	e, out := setup(t)
	require.NoError(t, run([]string{"notes", "v0.2.0"}, e))
	assert.Equal(t, "### Added\n\n- Thing.\n", out.String())
}

func TestRunErrors(t *testing.T) {
	const usage = "usage: release cut | release notes <tag>"
	cases := map[string]struct {
		args []string
		want string
	}{
		"no command":      {nil, usage},
		"unknown command": {[]string{"ship"}, usage},
		"notes no tag":    {[]string{"notes"}, usage},
		"missing version": {[]string{"notes", "v9.9.9"}, "9.9.9"},
	}
	for name, c := range cases {
		e, _ := setup(t)
		assert.ErrorContains(t, run(c.args, e), c.want, name)
	}
}

func TestRunMissingChangelog(t *testing.T) {
	e, _ := setup(t)
	e.Dir = t.TempDir()
	assert.ErrorIs(t, run([]string{"cut"}, e), fs.ErrNotExist)
}

func TestRunCutNothingToRelease(t *testing.T) {
	e, _ := setup(t)
	empty := strings.Replace(changelogFixture, "### Fixed\n\n- Bug.\n\n", "", 1)
	require.NoError(t, os.WriteFile(filepath.Join(e.Dir, "CHANGELOG.md"), []byte(empty), 0o644))
	assert.ErrorContains(t, run([]string{"cut"}, e), "nothing under [Unreleased]")
}
