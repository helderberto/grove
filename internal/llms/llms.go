package llms

import (
	"os"
	"path/filepath"
	"strings"
)

const raw = "https://raw.githubusercontent.com/helderberto/grove/main/"

type Sources struct {
	Readme, Contributing string
}

func Read(root string) (Sources, error) {
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		return Sources{}, err
	}
	contributing, err := os.ReadFile(filepath.Join(root, "CONTRIBUTING.md"))
	if err != nil {
		return Sources{}, err
	}
	return Sources{Readme: string(readme), Contributing: string(contributing)}, nil
}

func Index() string {
	return `# grove

> Find and resume your AI coding agent sessions (Claude Code, Codex, Gemini, Copilot, Grok) across git worktrees, from the terminal.

grove is a Go TUI. Install with ` + "`brew install helderberto/tap/grove`" + `. ` + "`grove ls`" + ` prints sessions as tab-separated rows for scripts.

## Docs

- [Full documentation](/llms-full.txt): README and contributing guide in one file
- [README](` + raw + `README.md): install, usage, keys, configuration, themes, agents
- [Changelog](` + raw + `CHANGELOG.md): changes per version, Keep a Changelog format

## Optional

- [Contributing](` + raw + `CONTRIBUTING.md): adding an agent, workflow, conventions
`
}

func Full(src Sources) string {
	return stripHTML(src.Readme) + "\n---\n\n" + stripHTML(src.Contributing)
}

func stripHTML(md string) string {
	var kept []string
	for _, line := range strings.Split(md, "\n") {
		if !strings.HasPrefix(strings.TrimSpace(line), "<") {
			kept = append(kept, line)
		}
	}
	return strings.TrimLeft(strings.Join(kept, "\n"), "\n")
}
