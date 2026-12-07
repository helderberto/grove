package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644)
}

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
	return out
}

func setKey(lines []string, f field) []string {
	line := f.key + " = " + f.value
	re := regexp.MustCompile(`^\s*` + f.key + `\s*=`)
	for i, l := range lines {
		if re.MatchString(l) {
			lines[i] = line
			return lines
		}
	}
	last := len(lines) - 1
	if lines[last] == "" {
		return append(lines[:last], line, "")
	}
	return append(lines, line, "")
}
