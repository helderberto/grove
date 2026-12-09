package cli

import (
	"fmt"
	"strings"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/ui"
)

func runSettings(a cmdArgs, env Env) int {
	if len(a.rest) > 0 {
		fmt.Fprintln(env.Stderr, "usage: grove settings")
		return 2
	}
	cfg, err := config.Load(env.ConfigPath)
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 2
	}
	cur := ui.Settings{Theme: cfg.Theme, Keymap: cfg.Keymap, ShowGone: cfg.ShowGone, GroupByRepo: cfg.GroupByRepo}
	if env.IsTerminal == nil || !env.IsTerminal() {
		fields := settingFields(cur)
		fmt.Fprintln(env.Stdout, fields[0])
		fmt.Fprintf(env.Stdout, "theme_dark = %q\ntheme_light = %q\n", cfg.ThemeDark, cfg.ThemeLight)
		for _, f := range fields[1:] {
			fmt.Fprintln(env.Stdout, f)
		}
		return 0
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
	frame, err := lookupTheme(themes, cfg, env)
	if err != nil {
		frame = ui.Branch
	}
	next, saved, err := env.EditSettings(cur, ui.SettingsOptions{Theme: frame, Height: a.height, Auto: autoFunc(themes, cfg, env)})
	if err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	if !saved {
		return 0
	}
	changed := changedSettings(cur, next)
	if len(changed) == 0 {
		fmt.Fprintln(env.Stdout, "no changes")
		return 0
	}
	cfg.Theme, cfg.Keymap, cfg.ShowGone, cfg.GroupByRepo = next.Theme, next.Keymap, next.ShowGone, next.GroupByRepo
	if err := config.Save(env.ConfigPath, cfg); err != nil {
		fmt.Fprintln(env.Stderr, "grove:", err)
		return 1
	}
	fmt.Fprintf(env.Stdout, "%s saved to %s\n", strings.Join(changed, ", "), env.ConfigPath)
	return 0
}

func settingFields(s ui.Settings) []string {
	return []string{
		fmt.Sprintf("theme = %q", s.Theme),
		fmt.Sprintf("keymap = %q", s.Keymap),
		fmt.Sprintf("show_gone = %t", s.ShowGone),
		fmt.Sprintf("group_by_repo = %t", s.GroupByRepo),
	}
}

func changedSettings(old, next ui.Settings) []string {
	was, now := settingFields(old), settingFields(next)
	var out []string
	for i := range now {
		if was[i] != now[i] {
			out = append(out, now[i])
		}
	}
	return out
}
