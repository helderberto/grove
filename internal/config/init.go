package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const Template = `# grove settings. Delete a line to use its default.

# Color theme. "grove themes" lists them. The --theme flag overrides it.
# Use "auto" to follow the terminal's light or dark background.
theme = "branch"

# Themes "auto" picks for a dark and a light terminal.
# theme_dark = "branch"
# theme_light = "catppuccin-latte"

# Picker key bindings. Allowed: "default", "vim".
keymap = "default"

# Show sessions whose directory is gone. The --all flag overrides it.
show_gone = false

# Group the picker by project. Toggle with ctrl+g.
group_by_repo = false
`

func Init(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists", path)
	}
	if err != nil {
		return err
	}
	if _, err := f.WriteString(Template); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
