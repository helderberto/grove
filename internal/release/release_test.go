package release

import (
	"strings"
	"testing"
	"time"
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
		if err != nil || got != c.want {
			t.Errorf("%s: got %q %v want %q", c.name, got, err, c.want)
		}
	}
}

func TestNextRejectsEmptyOrBadVersion(t *testing.T) {
	cases := map[string][2]string{
		"empty unreleased": {"0.2.0", "\n"},
		"bad version":      {"x.y", "### Added\n\n- x\n"},
	}
	for name, c := range cases {
		if _, err := Next(c[0], c[1]); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestCut(t *testing.T) {
	day := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	got, version, err := Cut(sample, day)
	if err != nil || version != "0.3.0" {
		t.Fatalf("version %q err %v", version, err)
	}
	for _, want := range []string{
		"## [Unreleased]\n\n## [0.3.0] - 2026-12-10\n\n### Added\n\n- New thing.\n\n### Fixed\n\n- Bug.\n\n## [0.2.0]",
		"[Unreleased]: https://github.com/o/r/compare/v0.3.0...HEAD\n[0.3.0]: https://github.com/o/r/compare/v0.2.0...v0.3.0\n[0.2.0]:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestNotes(t *testing.T) {
	got, err := Notes(sample, "v0.2.0")
	if err != nil || got != "### Added\n\n- Old thing.\n" {
		t.Errorf("got %q %v", got, err)
	}
	if _, err := Notes(sample, "v9.9.9"); err == nil {
		t.Error("want error for a missing version")
	}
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
		if _, _, err := Cut(changelog, day); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}
