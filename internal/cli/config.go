package cli

import (
	"flag"
	"fmt"

	"github.com/helderberto/grove/internal/config"
	"github.com/helderberto/grove/internal/ui"
)

func runConfig(sub string, env Env) int {
	switch sub {
	case "path":
		fmt.Fprintln(env.Stdout, env.ConfigPath)
		return 0
	case "init":
		if err := config.Init(env.ConfigPath); err != nil {
			fmt.Fprintln(env.Stderr, "grove:", err)
			return 1
		}
		fmt.Fprintln(env.Stdout, "wrote", env.ConfigPath)
		return 0
	}
	fmt.Fprintln(env.Stderr, "usage: grove config path|init")
	return 2
}

type settings struct {
	showGone    bool
	groupByRepo bool
	keymap      string
	theme       ui.Theme
	auto        func() ui.Theme
}

func loadSettings(fs *flag.FlagSet, env Env) (settings, error) {
	cfg, err := config.Load(env.ConfigPath)
	if err != nil {
		return settings{}, err
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "all":
			cfg.ShowGone = f.Value.String() == "true"
		case "theme":
			cfg.Theme = f.Value.String()
		}
	})
	themes, err := loadThemes(cfg, env)
	if err != nil {
		return settings{}, err
	}
	if err := checkAutoPair(themes, cfg); err != nil {
		return settings{}, err
	}
	theme, err := lookupTheme(themes, cfg, env)
	return settings{showGone: cfg.ShowGone, groupByRepo: cfg.GroupByRepo, keymap: cfg.Keymap, theme: theme, auto: autoFunc(themes, cfg, env)}, err
}

func SaveSettings(path string) func(ui.Settings) error {
	return func(s ui.Settings) error {
		return config.Save(path, config.Config{Theme: s.Theme, Keymap: s.Keymap, ShowGone: s.ShowGone, GroupByRepo: s.GroupByRepo})
	}
}
