package ui

import (
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"
	"github.com/charmbracelet/lipgloss"

	"github.com/helderberto/grove/themes"
)

var builtins = sync.OnceValues(func() ([]Theme, error) { return loadThemes(themes.Files) })

func loadThemes(files fs.FS) ([]Theme, error) {
	names, err := fs.Glob(files, "*.toml")
	if err != nil {
		return nil, fmt.Errorf("list themes: %w", err)
	}
	out := []Theme{Branch}
	for _, n := range names {
		data, err := fs.ReadFile(files, n)
		if err != nil {
			return nil, fmt.Errorf("read theme: %w", err)
		}
		t, err := themeFromFile(strings.TrimSuffix(n, ".toml"), data)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	slices.SortFunc(out[1:], func(a, b Theme) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

func themeFromFile(name string, data []byte) (Theme, error) {
	file := name + ".toml"
	var spec map[string]string
	if err := toml.Unmarshal(data, &spec); err != nil {
		return Theme{}, fmt.Errorf("%s: %w", file, err)
	}
	source := spec["source"]
	if source == "" {
		return Theme{}, fmt.Errorf("%s: source: missing", file)
	}
	if !strings.HasPrefix(source, "https://") {
		return Theme{}, fmt.Errorf("%s: source: want an https URL, got %q", file, source)
	}
	variant, ok := spec["variant"]
	if !ok {
		return Theme{}, fmt.Errorf("%s: variant: missing", file)
	}
	if err := checkVariant(variant); err != nil {
		return Theme{}, fmt.Errorf("%s: variant: %w", file, err)
	}
	t := Theme{Name: name, Variant: variant}
	slots := roles(&t)
	for _, key := range slices.Sorted(maps.Keys(spec)) {
		if _, ok := slots[key]; !ok && key != "source" && key != "variant" {
			return Theme{}, fmt.Errorf("%s: %s: unknown key, allowed: source, variant, %s", file, key, strings.Join(roleNames(), ", "))
		}
	}
	for _, role := range roleNames() {
		value, ok := spec[role]
		if !ok {
			return Theme{}, fmt.Errorf("%s: %s: missing", file, role)
		}
		if !hexColor.MatchString(value) {
			return Theme{}, fmt.Errorf("%s: %s: invalid hex %q, want #RRGGBB", file, role, value)
		}
		*slots[role] = lipgloss.Color(value)
	}
	return t, nil
}
