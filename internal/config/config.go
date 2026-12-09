package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Theme       string                       `toml:"theme"`
	ThemeDark   string                       `toml:"theme_dark"`
	ThemeLight  string                       `toml:"theme_light"`
	Keymap      string                       `toml:"keymap"`
	ShowGone    bool                         `toml:"show_gone"`
	GroupByRepo bool                         `toml:"group_by_repo"`
	Themes      map[string]map[string]string `toml:"themes"`
}

var (
	keys    = []string{"theme", "theme_dark", "theme_light", "keymap", "show_gone", "group_by_repo", "themes"}
	keymaps = []string{"default", "vim"}
)

func Default() Config {
	return Config{Theme: "branch", ThemeDark: "branch", ThemeLight: "catppuccin-latte", Keymap: "default"}
}

func Path() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "grove", "config.toml"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "grove", "config.toml"), nil
}

func Load(path string) (Config, error) {
	c := Default()
	md, err := toml.DecodeFile(path, &c)
	if errors.Is(err, fs.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	if extra := md.Undecoded(); len(extra) > 0 {
		return c, fmt.Errorf("%s: unknown key %q, allowed: %s", path, extra[0].String(), strings.Join(keys, ", "))
	}
	if err := oneOf("keymap", c.Keymap, keymaps); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func oneOf(key, value string, allowed []string) error {
	if slices.Contains(allowed, value) {
		return nil
	}
	return fmt.Errorf("invalid %s %q, allowed: %s", key, value, strings.Join(allowed, ", "))
}
