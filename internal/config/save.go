package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
)

func Save(path string, c Config) error {
	body, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		body, err = []byte(Template), nil
	}
	if err != nil {
		return err
	}
	old := Default()
	if _, err := toml.Decode(string(body), &old); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	lines := strings.Split(string(body), "\n")
	for _, f := range changedFields(old, c) {
		lines = setKey(lines, f)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o600) //nolint:gosec // path is grove's own config location
}

var tableHeader = regexp.MustCompile(`^\s*\[`)

type field struct{ key, value string }

func changedFields(old, c Config) []field {
	var out []field
	if old.Theme != c.Theme {
		out = append(out, field{"theme", strconv.Quote(c.Theme)})
	}
	if old.Keymap != c.Keymap {
		out = append(out, field{"keymap", strconv.Quote(c.Keymap)})
	}
	if old.ShowGone != c.ShowGone {
		out = append(out, field{"show_gone", strconv.FormatBool(c.ShowGone)})
	}
	if old.GroupByRepo != c.GroupByRepo {
		out = append(out, field{"group_by_repo", strconv.FormatBool(c.GroupByRepo)})
	}
	return out
}

func setKey(lines []string, f field) []string {
	line := f.key + " = " + f.value
	re := regexp.MustCompile(`^\s*` + f.key + `\s*=`)
	top := slices.IndexFunc(lines, tableHeader.MatchString)
	if top < 0 {
		top = len(lines)
	}
	for i, l := range lines[:top] {
		if re.MatchString(l) {
			lines[i] = line
			return lines
		}
	}
	if top < len(lines) {
		end := top
		for end > 0 && strings.TrimSpace(lines[end-1]) == "" {
			end--
		}
		return slices.Insert(lines, end, line)
	}
	last := len(lines) - 1
	if lines[last] == "" {
		return append(lines[:last], line, "")
	}
	return append(lines, line, "")
}
