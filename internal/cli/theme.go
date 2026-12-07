package cli

import (
	"fmt"
	"maps"
	"slices"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/ui"
)

func runThemes(env Env) int {
	cfg, err := config.Load(env.ConfigPath)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 2
	}
	themes, err := loadThemes(cfg, env)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 2
	}
	for _, t := range themes {
		fmt.Fprintf(env.Stdout, "%-22s %s\n", t.Name, ui.Swatch(t))
	}
	return 0
}

func loadThemes(cfg config.Config, env Env) ([]ui.Theme, error) {
	var custom []ui.Theme
	for _, name := range slices.Sorted(maps.Keys(cfg.Themes)) {
		t, err := ui.CustomTheme(name, cfg.Themes[name])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", env.ConfigPath, err)
		}
		custom = append(custom, t)
	}
	themes, clashes := ui.WithCustom(custom)
	for _, name := range clashes {
		fmt.Fprintf(env.Stderr, "grove: custom theme %q overrides the built-in one\n", name)
	}
	return themes, nil
}
