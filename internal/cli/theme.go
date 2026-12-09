package cli

import (
	"fmt"
	"maps"
	"slices"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/ui"
)

type cmdArgs struct {
	rest   []string
	height int
}

func runThemes(a cmdArgs, env Env) int {
	if len(a.rest) > 1 {
		fmt.Fprintln(env.Stderr, "usage: grove themes [NAME]")
		return 2
	}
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
	if err := checkAutoPair(themes, cfg); err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 2
	}
	auto, _ := autoTheme(themes, cfg, env)
	switch {
	case len(a.rest) == 1:
		if _, err := ui.Lookup(append([]ui.Theme{{Name: ui.AutoTheme}}, themes...), a.rest[0]); err != nil {
			fmt.Fprintln(env.Stderr, "grove:", err)
			return 2
		}
		return saveTheme(a.rest[0], cfg, env)
	case env.IsTerminal != nil && env.IsTerminal():
		return chooseTheme(append([]ui.Theme{auto}, themes...), cfg, a.height, env)
	}
	resolved, _ := resolveAuto(themes, cfg, env)
	fmt.Fprintf(env.Stdout, "%-22s → %s\n", ui.AutoTheme, resolved.Name)
	for _, t := range themes {
		fmt.Fprintf(env.Stdout, "%-22s %-5s %s\n", t.Name, t.Variant, ui.Swatch(t))
	}
	return 0
}

func chooseTheme(themes []ui.Theme, cfg config.Config, height int, env Env) int {
	current, err := ui.Lookup(themes, cfg.Theme)
	if cfg.Theme == ui.AutoTheme {
		current, err = themes[0], nil
	}
	if err != nil {
		current = ui.Branch
	}
	name, ok, err := env.ChooseTheme(ui.ChooserOptions{Themes: themes, Current: cfg.Theme, Keymap: cfg.Keymap, Theme: current, Height: height})
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if !ok {
		return 0
	}
	return saveTheme(name, cfg, env)
}

func saveTheme(name string, cfg config.Config, env Env) int {
	cfg.Theme = name
	if err := config.Save(env.ConfigPath, cfg); err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	fmt.Fprintf(env.Stdout, "theme = %q saved to %s\n", name, env.ConfigPath)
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
