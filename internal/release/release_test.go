package release

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const sample = `# Changelog

Intro.

## [Unreleased]

### Added

- New thing.

### Fixed

- Bug.

## [0.2.0] - 2026-12-09

### Added

- Old thing.

[Unreleased]: https://github.com/o/r/compare/v0.2.0...HEAD
[0.2.0]: https://github.com/o/r/compare/v0.1.1...v0.2.0
`

func TestNext(t *testing.T) {
	cases := []struct {
		name, current, unreleased, want string
	}{
		{"added on 0.x is minor", "0.2.0", "### Added\n\n- x\n", "0.3.0"},
		{"fixed only is patch", "0.2.0", "### Fixed\n\n- x\n", "0.2.1"},
		{"security only is patch", "1.4.2", "### Security\n\n- x\n", "1.4.3"},
		{"removed on 0.x is minor", "0.2.0", "### Removed\n\n- x\n", "0.3.0"},
		{"removed on 1.x is major", "1.4.2", "### Removed\n\n- x\n", "2.0.0"},
		{"changed on 1.x is minor", "1.4.2", "### Changed\n\n- x\n", "1.5.0"},
		{"added and fixed is minor", "1.4.2", "### Fixed\n\n- y\n\n### Added\n\n- x\n", "1.5.0"},
	}
	for _, c := range cases {
		got, err := Next(c.current, c.unreleased)
		require.NoError(t, err, c.name)
		assert.Equal(t, c.want, got, c.name)
	}
}

func TestNextRejectsEmptyOrBadVersion(t *testing.T) {
	cases := map[string][3]string{
		"empty unreleased": {"0.2.0", "\n", "nothing under [Unreleased]"},
		"bad version":      {"x.y", "### Added\n\n- x\n", `bad version "x.y"`},
	}
	for name, c := range cases {
		_, err := Next(c[0], c[1])
		assert.ErrorContains(t, err, c[2], name)
	}
}

func TestCut(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	got, version, err := Cut(sample, day)
	require.NoError(t, err)
	require.Equal(t, "0.3.0", version)
	for _, want := range []string{
		"## [Unreleased]\n\n## [0.3.0] - 2026-12-10\n\n### Added\n\n- New thing.\n\n### Fixed\n\n- Bug.\n\n## [0.2.0]",
		"[Unreleased]: https://github.com/o/r/compare/v0.3.0...HEAD\n[0.3.0]: https://github.com/o/r/compare/v0.2.0...v0.3.0\n[0.2.0]:",
	} {
		assert.Contains(t, got, want)
	}
}

func TestNotes(t *testing.T) {
	got, err := Notes(sample, "v0.2.0")
	require.NoError(t, err)
	assert.Equal(t, "### Added\n\n- Old thing.\n", got)
	_, err = Notes(sample, "v9.9.9")
	assert.ErrorContains(t, err, "9.9.9")
}

func TestCutErrors(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	const missing = "changelog needs [Unreleased] and a released version"
	cases := map[string][2]string{
		"no unreleased heading": {strings.Replace(sample, "## [Unreleased]\n", "", 1), missing},
		"no released version":   {"# Changelog\n\n## [Unreleased]\n\n### Added\n\n- x\n", missing},
		"nothing to release":    {strings.Replace(sample, "### Added\n\n- New thing.\n\n### Fixed\n\n- Bug.\n\n", "", 1), "nothing under [Unreleased]"},
		"no compare link":       {strings.Replace(sample, "[Unreleased]: https://github.com/o/r/compare/v0.2.0...HEAD\n", "", 1), "changelog needs an [Unreleased] compare link"},
	}
	for name, c := range cases {
		_, _, err := Cut(c[0], day)
		assert.ErrorContains(t, err, c[1], name)
	}
}
