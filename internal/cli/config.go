package cli

import (
	"flag"
	"fmt"

	"github.com/helderberto/grove/internal/config"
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

func loadConfig(fs *flag.FlagSet, all bool, env Env) (config.Config, error) {
	cfg, err := config.Load(env.ConfigPath)
	if err != nil {
		return cfg, err
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "all" {
			cfg.ShowGone = all
		}
	})
	return cfg, nil
}
