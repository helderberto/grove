package cli

import (
	"fmt"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/ui"
)

func checkAutoPair(themes []ui.Theme, cfg config.Config) error {
	for _, k := range []struct{ key, name string }{{"theme_dark", cfg.ThemeDark}, {"theme_light", cfg.ThemeLight}} {
		if _, err := ui.Lookup(themes, k.name); err != nil {
			return fmt.Errorf("%s: %w", k.key, err)
		}
	}
	return nil
}

func resolveAuto(themes []ui.Theme, cfg config.Config, env Env) (ui.Theme, error) {
	name := cfg.ThemeDark
	if env.DarkBackground != nil && !env.DarkBackground() {
		name = cfg.ThemeLight
	}
	return ui.Lookup(themes, name)
}

func autoTheme(themes []ui.Theme, cfg config.Config, env Env) (ui.Theme, error) {
	t, err := resolveAuto(themes, cfg, env)
	t.Name = ui.AutoTheme
	return t, err
}

func autoFunc(themes []ui.Theme, cfg config.Config, env Env) func() ui.Theme {
	return func() ui.Theme {
		t, _ := autoTheme(themes, cfg, env)
		return t
	}
}

func lookupTheme(themes []ui.Theme, cfg config.Config, env Env) (ui.Theme, error) {
	if cfg.Theme == ui.AutoTheme {
		return autoTheme(themes, cfg, env)
	}
	return ui.Lookup(themes, cfg.Theme)
}
