package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	if err := os.WriteFile(filepath.Join(dir, "CHANGELOG.md"), []byte(changelogFixture), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	return env{Dir: dir, Now: func() time.Time { return time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC) }, Stdout: &out}, &out
}

func TestRunCut(t *testing.T) {
	e, out := setup(t)
	if err := run([]string{"cut"}, e); err != nil {
		t.Fatal(err)
	}
	if out.String() != "0.2.1\n" {
		t.Errorf("printed %q", out.String())
	}
	body, _ := os.ReadFile(filepath.Join(e.Dir, "CHANGELOG.md"))
	if !strings.Contains(string(body), "## [0.2.1] - 2026-12-10\n\n### Fixed") {
		t.Errorf("changelog not cut:\n%s", body)
	}
}

func TestRunNotes(t *testing.T) {
	e, out := setup(t)
	if err := run([]string{"notes", "v0.2.0"}, e); err != nil {
		t.Fatal(err)
	}
	if out.String() != "### Added\n\n- Thing.\n" {
		t.Errorf("printed %q", out.String())
	}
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
		if err := run(args, e); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestRunMissingChangelog(t *testing.T) {
	e, _ := setup(t)
	e.Dir = t.TempDir()
	if err := run([]string{"cut"}, e); err == nil {
		t.Error("want error")
	}
}

func TestRunCutNothingToRelease(t *testing.T) {
	e, _ := setup(t)
	empty := strings.Replace(changelogFixture, "### Fixed\n\n- Bug.\n\n", "", 1)
	if err := os.WriteFile(filepath.Join(e.Dir, "CHANGELOG.md"), []byte(empty), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"cut"}, e); err == nil {
		t.Error("want error")
	}
}
