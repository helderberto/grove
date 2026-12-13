# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.11.0] - 2026-12-13

### Added

- `v` in `grove dash`, on a worktree with changes, shows its diff (`git diff HEAD`) in your git pager, such as delta. Quit the pager to return.

## [0.10.0] - 2026-12-10

### Added

- Claude Code sessions show a title in the list and preview: a background agent's name, or else the title Claude gave the session. The filter matches it.
- The preview of a background agent (`claude agents`) shows its run state, such as `background, done`. `search_sessions` in `grove mcp` returns `title` and `run`, and `grove ls` adds them as columns 10 and 11.

## [0.9.0] - 2026-12-10

### Added

- Sessions in sandwright worktrees under `.sandwright/worktrees/` group with their repo, even after the folder is gone.

## [0.8.0] - 2026-12-09

### Changed

- `grove mcp --help` prints setup steps for Claude Code, Claude Desktop and Cursor. Run from a terminal, `grove mcp` prints them instead of waiting silently.

## [0.7.0] - 2026-12-09

### Added

- `grove mcp` serves your sessions to AI apps over the Model Context Protocol (stdio, read-only, local). Tools: `search_sessions` (picker query syntax), `read_session` (paged transcript, Claude, Codex and Gemini), `sessions_for_file` and `hotspots`. Token-like strings are redacted before they leave grove. See "Use grove from your AI app" in the README.

## [0.6.0] - 2026-12-09

### Added

- Every theme is tagged `dark` or `light`. `grove themes` shows the tag next to each name, as a column in the plain list. In the chooser, typing `light` or `dark` narrows the list to that variant. Custom themes inherit the tag from their base and can set `variant` in their `[themes.<name>]` table.
- The website's picker demo has a theme switcher, and the themes gallery groups themes into dark and light.

## [0.5.0] - 2026-12-09

### Added

- `theme = "auto"` (also `--theme auto`) follows the terminal's light or dark background. New `theme_dark` (default `branch`) and `theme_light` (default `catppuccin-latte`) keys pick the themes. `auto` shows first in `grove themes`, the chooser and the settings popup. Without a terminal it uses `theme_dark`.
- Filter words also match the session transcript (user and assistant text, case-insensitive, every word must appear). Metadata matches rank first. The preview shows a snippet around the first hit. Claude, Codex and Gemini, first 16 KB of each session.
- `file:<text>` filter and a "Files touched" preview section, from Claude edit tools and Codex patches.
- `grove themes` opens an inline chooser with fuzzy filter and a live preview. `Enter` saves the default theme to the config. Piped output still prints the plain list.
- `grove themes NAME` sets the default theme directly.
- `grove settings` opens the settings popup on its own and saves changed keys. Piped output prints `key = value` lines.
- 37 new built-in themes: Monokai, GitHub, One Light, Ayu, Tokyo Night Storm and Day, Night Owl, Material, Nightfox, Gruvbox Material, Kanagawa Dragon and Lotus, Cobalt2, SynthWave '84, Horizon, Poimandres, Oxocarbon, Iceberg, Zenburn, Tomorrow Night, Nightfly, Moonfly, Sonokai, Flexoki, Vesper and Doom One.

### Changed

- Sessions in any linked git worktree group with their repo, not only those under `.claude/worktrees/`. This covers `git worktree add` and tools like sandwright. Sessions whose folder is gone still use the `.claude/worktrees/` and `.sandcastle/worktrees/` paths.
- In `grove dash`, `d` removes any linked worktree after the `y/N` confirm. The main checkout is never removed.

## [0.4.0] - 2026-12-09

### Changed

- Built-in themes live in `themes/`, one TOML file each. Adding a theme takes one file and no Go code.
- `grove themes` and the settings popup list themes alphabetically, after the default `branch`.
- New settings, favorites and session cache files are readable only by you (`0600`, folders `0700`). Existing files keep their mode.

### Fixed

- `Ctrl-C` or `SIGTERM` stops running git commands instead of waiting for them.

## [0.3.0] - 2026-12-09

### Added

- Age filter `age:<2h` and `age:>4w` (units `m`, `h`, `d`, `w`) to find recent or old sessions. A malformed value is treated as plain text.
- Group the picker by repo with `Ctrl-g`, or `group_by_repo = true` in the config and the settings popup.
- Website with a working picker demo and full CLI docs, in `site/`, deployed on Vercel.
- `llms.txt` and `llms-full.txt` for coding agents, generated from the README by `make site-docs`.

## [0.2.0] - 2026-12-09

### Added

- Picker rows show the session's first prompt after the repo or worktree name.
- The filter matches the last prompt too, highlighted in the preview.
- Field filters `repo:`, `agent:` and `branch:`, combinable with fuzzy text.
- Favorites: `Ctrl-f` stars a session and pins it on top, stored in `~/.config/grove/favorites`.
- `grove --here` lists only the sessions of the current repo, its worktrees included.

## [0.1.1] - 2026-12-09

### Added

- Homebrew install: `brew install helderberto/tap/grove`.

## [0.1.0] - 2026-12-09

### Added

- Fuzzy session picker that resumes the chosen session in its directory.
- Agents: Claude Code, Codex CLI, Gemini CLI, GitHub Copilot CLI and Grok.
- `grove ls` with tab-separated output, and `--all` for gone sessions.
- `grove dash`, a lazygit-style dashboard with git status and pruning of gone worktrees.
- Scrollable preview with first and last prompt.
- Inline mode with `--inline` and `--height`.
- Settings file at `~/.config/grove/config.toml` and a settings overlay.
- Built-in themes with live preview, and custom themes.
- Optional vim keymap, Nerd Font icons and a help overlay.

[Unreleased]: https://github.com/helderberto/grove/compare/v0.11.0...HEAD
[0.11.0]: https://github.com/helderberto/grove/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/helderberto/grove/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/helderberto/grove/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/helderberto/grove/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/helderberto/grove/compare/v0.6.0...v0.7.0
[0.6.0]: https://github.com/helderberto/grove/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/helderberto/grove/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/helderberto/grove/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/helderberto/grove/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/helderberto/grove/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/helderberto/grove/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/helderberto/grove/releases/tag/v0.1.0
