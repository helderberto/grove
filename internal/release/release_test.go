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
	cases := map[string][2]string{
		"empty unreleased": {"0.2.0", "\n"},
		"bad version":      {"x.y", "### Added\n\n- x\n"},
	}
	for name, c := range cases {
		_, err := Next(c[0], c[1])
		assert.Error(t, err, name)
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
	assert.Error(t, err, "missing version")
}

func TestCutErrors(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"no unreleased heading": strings.Replace(sample, "## [Unreleased]\n", "", 1),
		"no released version":   "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- x\n",
		"nothing to release":    strings.Replace(sample, "### Added\n\n- New thing.\n\n### Fixed\n\n- Bug.\n\n", "", 1),
		"no compare link":       strings.Replace(sample, "[Unreleased]: https://github.com/o/r/compare/v0.2.0...HEAD\n", "", 1),
	}
	for name, changelog := range cases {
		_, _, err := Cut(changelog, day)
		assert.Error(t, err, name)
	}
}
