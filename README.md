<p align="center"><img src="docs/assets/banner/banner.png" alt="grove: pick up where your coding agents left off"></p>

# helderberto/grove

[![CI](https://github.com/helderberto/grove/actions/workflows/ci.yml/badge.svg)](https://github.com/helderberto/grove/actions/workflows/ci.yml) [![coverage](https://codecov.io/gh/helderberto/grove/graph/badge.svg)](https://codecov.io/gh/helderberto/grove)

**Pick up where your coding agents left off.**

Website and full docs: [grove-cli.vercel.app](https://grove-cli.vercel.app)

Find and resume your AI coding agent sessions across git worktrees, from the terminal. A grove is a small group of trees growing together. Your git worktrees are the trees, and grove lets you see them all and step back into any of them.

Resuming the right session in the right worktree is painful once you run several agents across many repos. grove lists every session from every agent in one fuzzy picker and resumes the one you choose, in the right directory. It is local-first: grove reads session files on your disk, makes no network calls, and needs no account or API key.

```
╭──────────────────────────────────────────────────────────────╮
│ > auth                                                  3/48 │
│                                                              │
│ ▌● app/fix-auth-redirect   2h  │ Repo      app               │
│  ● app/add-oauth-scopes    1d  │ Worktree  fix-auth-redirect │
│  ● api                     3d  │ Branch    fix/auth-redirect │
│                                │ Agent     claude            │
│                                │ Prompt    fix the login…    │
╰──────────────────────────────────────────────────────────────╯
```

---

## Why grove

Each agent ships its own resume picker. It sees only that agent's sessions and usually starts in the folder you're in. Claude Code's is the best of them: `claude --resume` lists the current worktree, `Ctrl+W` widens it to every worktree of the repo, and `Ctrl+A` to every project. If Claude Code is your only agent, that may be all you need.

grove is for the rest:

| | `claude --resume`, then `Ctrl+A` | grove |
| --- | --- | --- |
| Agents | Claude Code | Claude Code, Codex, Copilot, Gemini and Grok in one list |
| Opens with | the current worktree | every repo and worktree (`--here` for this repo) |
| Session from another project | copies a `cd` and resume command to your clipboard | changes to its folder and resumes it |
| Search | session names, titles and prompts | repo, branch, titles, prompts and transcript text, plus `repo:`, `branch:`, `file:` and `age:` filters |
| Files a session edited | not shown | listed in the preview, searchable with `file:` |
| Beyond the picker | | `grove ls` for scripts, `grove dash` to browse and remove worktrees, `grove mcp` for AI apps |

The other agents stay in one folder unless you ask: Codex needs `codex resume --all`, and `gemini --resume` only sees the current project.

---

## Install

Homebrew (macOS and Linux):

```bash
brew install helderberto/tap/grove
```

Update to the latest release:

```bash
brew update && brew upgrade grove
```

With Go:

```bash
go install github.com/helderberto/grove@latest
```

From source:

```bash
git clone https://github.com/helderberto/grove.git
cd grove
make install
```

Go and golangci-lint are pinned in `.tool-versions`. With [asdf](https://asdf-vm.com), install it before `make install`:

```bash
asdf plugin add golang
asdf plugin add golangci-lint
asdf install
```

---

## Usage

```bash
grove          # open the picker
grove dash     # lazygit-style dashboard: trees, sessions, preview
grove ls       # tab-separated list, for scripts
grove mcp      # serve sessions to AI apps over MCP, see "Use grove from your AI app"
grove --here   # only this repo's sessions, its worktrees included (also: grove ls --here)
grove --all    # include gone sessions (also: grove ls --all)
grove --icons  # Nerd Font icons (also: GROVE_ICONS=1)
grove --inline # draw under the prompt, 15 lines tall (no full screen)
grove --theme nord  # pick a color theme for this run ("auto" follows the terminal)
grove themes   # pick the default theme with a live preview (a plain list when piped)
grove themes nord  # set the default theme directly
grove settings # edit settings in an inline popup (key = value lines when piped)
grove --height 25  # inline, 25 lines tall
grove --version
grove --help
```

Enter does `cd` to the session's directory, then replaces grove with the agent's resume command (`claude --resume <id>` or `codex resume <id>`).

| Key                  | Action                  |
| -------------------- | ----------------------- |
| type                 | Filter sessions         |
| `↑` / `↓`, `Ctrl-p` / `Ctrl-n` | Move selection |
| `Enter`              | Resume the session      |
| `Ctrl-f`             | Favorite the session, pinned on top |
| `Ctrl-a`             | Toggle gone sessions    |
| `Ctrl-g`             | Group sessions by repo, headers are skipped |
| `Ctrl-d` / `Ctrl-u`  | Scroll preview half a page |
| `?`                  | Toggle help (typed into the filter when it has text) |
| `,`                  | Open settings (typed into the filter when it has text) |
| `Esc`, `Ctrl-c`      | Quit                    |

The filter fuzzy-matches repo, worktree, branch, title, first and last prompt. Every word you type must also appear in the session's messages (user and assistant text, case-insensitive), so you can find a session by something said in it. Metadata matches rank first, transcript-only matches after, and the preview shows a snippet around the first hit. Narrow it with field terms, matched as case-insensitive substrings:

```
repo:sandwright fix     # sandwright sessions matching "fix"
agent:codex branch:189  # codex sessions on a branch containing 189
file:auth.go            # sessions that edited a path containing auth.go
repo:api age:>30d rotate  # api sessions idle over 30 days matching "rotate"
```

`age:<2h` keeps sessions active less than 2 hours ago, `age:>4w` keeps those idle for more than 4 weeks. Units: `m` minutes, `h` hours, `d` days, `w` weeks. A malformed value (`age:abc`, `age:7d`, `age:<`) is treated as plain text, like an unknown field.

`file:<text>` keeps sessions that edited a file whose path contains the text. The preview lists those files (relative to the session folder, first 8, then `+N more`) for Claude and Codex sessions. Transcript search covers the first 16 KB of each conversation for Claude, Codex and Gemini sessions; Copilot and Grok match on metadata only.

Claude Code sessions show their title in the list: a background agent's name, or else the title Claude gave the session. Without one, the list shows the first prompt. The preview of a background agent (`claude agents`) also shows its run state as Claude last recorded it, such as `background, done`. If your search matches only the first prompt, the row shows the prompt.

Favorites are stored in `~/.config/grove/favorites`, one session ID per line.

#### Vim keymap

Set `keymap = "vim"` in the [config](#configuration) for modal keys. The prompt line shows the mode, `NORMAL` or `FILTER`. grove starts in normal mode.

Normal mode:

| Key                  | Action                  |
| -------------------- | ----------------------- |
| `j` / `k`, `↓` / `↑` | Move selection          |
| `gg` / `G`           | Jump to top / bottom    |
| `Enter`              | Resume the session      |
| `/`, `i`             | Enter filter mode       |
| `Ctrl-f`             | Favorite the session, pinned on top |
| `Ctrl-a`             | Toggle gone sessions    |
| `Ctrl-g`             | Group sessions by repo, headers are skipped |
| `Ctrl-d` / `Ctrl-u`  | Scroll preview half a page |
| `q`, `Esc`, `Ctrl-c` | Quit                    |
| `?`                  | Toggle help             |
| `,`                  | Open settings           |

Filter mode:

| Key                  | Action                  |
| -------------------- | ----------------------- |
| type                 | Filter sessions         |
| `↑` / `↓`, `Ctrl-p` / `Ctrl-n` | Move selection |
| `Enter`              | Resume the session      |
| `Esc`                | Back to normal mode, keeping the query |
| `Ctrl-c`             | Quit                    |

#### Settings

`,` opens a settings popup: theme, keymap, gone sessions and grouping by repo. Moving through themes previews each one live.

| Key                  | Action                  |
| -------------------- | ----------------------- |
| `Tab` / `Shift-Tab`  | Next / previous field   |
| `↑` / `↓`, `j` / `k` | Pick a theme, or toggle the field |
| `Space`, `←` / `→`   | Toggle keymap or gone sessions |
| `Enter`              | Apply and save to the [config](#configuration) |
| `Esc`                | Cancel and restore the previous theme |

**Tip:** bind grove to a Ghostty keybind, or add `alias gv=grove` to your shell config.

### Dashboard

`grove dash` opens a lazygit-style view. Left: `1 Trees` (repos and their worktrees, found from the directories of your sessions) and `2 Sessions` (sessions of the selected tree). Right: preview of the selected session. It takes `--all` and `--icons` too.

| Key                  | Action                         |
| -------------------- | ------------------------------ |
| `1` / `2`            | Jump to Trees / Sessions       |
| `Tab` / `Shift-Tab`  | Cycle panel focus              |
| `j` / `k`, `↑` / `↓` | Move within the panel          |
| `Enter`              | On a tree: focus Sessions. On a session: resume it |
| `d`                  | On a linked worktree: remove it (`git worktree remove`, after `y/N` confirm). The main checkout stays |
| `v`                  | On a worktree with changes: show its diff (`git diff HEAD`) in your git pager, such as delta |
| `/`                  | Open the fuzzy picker          |
| `q`, `Esc`, `Ctrl-c` | Quit                           |

### Inline mode

`grove --inline` draws the picker under your shell prompt, like fzf or atuin, and clears it on exit. Below 20 lines it shows only the list; from 20 lines up it adds the preview under the list.

Ghostty keybind, in `~/.config/ghostty/config`:

```
keybind = ctrl+g=text:grove --inline\r
```

zsh widget, in `~/.zshrc`:

```zsh
grove-widget() { BUFFER='grove --inline'; zle accept-line }
zle -N grove-widget
bindkey '^g' grove-widget
```

---

## Configuration

grove reads `$XDG_CONFIG_HOME/grove/config.toml`, or `~/.config/grove/config.toml` when `XDG_CONFIG_HOME` is unset. Without a file, grove uses the defaults.

```bash
grove config path   # print the settings file path
grove config init   # write a default file, never overwrites
```

Full example, with the defaults:

```toml
# grove settings. Delete a line to use its default.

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
```

CLI flags win over the file, and the file wins over defaults. Saving from the settings popup rewrites only the changed lines, keeping comments, and creates the file if missing. An unknown key or invalid value exits with code 2 and names the key and its allowed values.

### Themes

Set `theme` in the file or pass `--theme <name>`. An unknown name exits with code 2 and lists the available ones.

`grove themes` opens an inline chooser, like fzf. Type to filter (a theme name, or `light` or `dark` to narrow to that variant), move with `↑`/`↓` or `Ctrl-n`/`Ctrl-p` (`j`/`k` too with the vim keymap), and watch a sample of grove change colors as you go. `Enter` saves the highlighted theme as `theme` in the config, keeping comments, and prints `theme = "nord" saved to <path>`. `Esc` or `Ctrl-c` leaves the file alone. The current default is marked with `●`.

`auto` comes first in the list. It follows your terminal: `theme_light` (default `catppuccin-latte`) on a light background, `theme_dark` (default `branch`) on a dark one. Set `theme = "auto"`, pass `--theme auto`, or pick it in the chooser or the settings popup, where the preview shows the theme it resolves to. Both keys take any built-in or custom theme, and a bad name exits with code 2 naming the key. When grove can't read the background, for example when stdout is not a terminal, it uses `theme_dark`. Plain `grove themes` shows it as `auto → <theme>`.

Every theme is tagged `dark` or `light`. The chooser shows the tag next to each name, and the plain list prints it as the second column, such as `nord   dark   ■ ■ ■`.

`grove themes NAME` sets the default without the chooser. When stdout is not a terminal, `grove themes` prints the plain list with color samples instead, so scripts keep working.

Exit codes: 0 after saving or cancelling, 1 if the config can't be written or the terminal fails, 2 for an unknown theme name, extra arguments or an invalid config.

`grove settings` opens the settings popup on its own, under your prompt, without loading sessions. `Enter` writes the changed keys and prints them, such as `keymap = "vim" saved to <path>`; `Esc` cancels. When stdout is not a terminal it prints `theme`, `theme_dark`, `theme_light`, `keymap`, `show_gone` and `group_by_repo` as `key = value` lines. It uses the same exit codes.

| Theme | Family |
| --- | --- |
| `branch` | grove default |
| `catppuccin-mocha`, `catppuccin-macchiato`, `catppuccin-frappe`, `catppuccin-latte` | [Catppuccin](https://catppuccin.com/palette) |
| `nord` | [Nord](https://www.nordtheme.com) |
| `dracula` | [Dracula](https://draculatheme.com) |
| `gruvbox-dark`, `gruvbox-light` | [Gruvbox](https://github.com/morhetz/gruvbox) |
| `tokyo-night`, `tokyo-night-storm`, `tokyo-night-day` | [Tokyo Night](https://github.com/folke/tokyonight.nvim) |
| `rose-pine`, `rose-pine-dawn` | [Rosé Pine](https://rosepinetheme.com) |
| `solarized-dark`, `solarized-light` | [Solarized](https://ethanschoonover.com/solarized) |
| `everforest-dark` | [Everforest](https://github.com/sainnhe/everforest) |
| `gruvbox-material-dark` | [Gruvbox Material](https://github.com/sainnhe/gruvbox-material) |
| `sonokai` | [Sonokai](https://github.com/sainnhe/sonokai) |
| `kanagawa`, `kanagawa-dragon`, `kanagawa-lotus` | [Kanagawa](https://github.com/rebelot/kanagawa.nvim) |
| `one-dark`, `one-light` | [One Dark](https://github.com/atom/atom/tree/master/packages/one-dark-syntax) |
| `monokai`, `monokai-pro` | [Monokai](https://monokai.pro) |
| `github-dark`, `github-dark-dimmed`, `github-light` | [GitHub](https://github.com/primer/github-vscode-theme) |
| `ayu-dark`, `ayu-mirage` | [Ayu](https://github.com/ayu-theme/ayu-vim) |
| `night-owl`, `light-owl` | [Night Owl](https://github.com/sdras/night-owl-vscode-theme) |
| `material-palenight`, `material-oceanic`, `material-darker` | [Material](https://github.com/marko-cerovac/material.nvim) |
| `nightfox`, `carbonfox`, `dayfox` | [Nightfox](https://github.com/EdenEast/nightfox.nvim) |
| `nightfly` | [Nightfly](https://github.com/bluz71/vim-nightfly-colors) |
| `moonfly` | [Moonfly](https://github.com/bluz71/vim-moonfly-colors) |
| `iceberg-dark`, `iceberg-light` | [Iceberg](https://github.com/cocopon/iceberg.vim) |
| `flexoki-dark`, `flexoki-light` | [Flexoki](https://stephango.com/flexoki) |
| `tomorrow-night` | [Tomorrow](https://github.com/chriskempson/tomorrow-theme) |
| `zenburn` | [Zenburn](https://github.com/jnurmine/Zenburn) |
| `cobalt2` | [Cobalt2](https://github.com/wesbos/cobalt2) |
| `synthwave-84` | [SynthWave '84](https://github.com/robb0wen/synthwave-vscode) |
| `horizon` | [Horizon](https://github.com/jolaleye/horizon-theme-vscode) |
| `poimandres` | [Poimandres](https://github.com/drcmda/poimandres-theme) |
| `oxocarbon` | [Oxocarbon](https://github.com/nyoom-engineering/oxocarbon) |
| `vesper` | [Vesper](https://github.com/raunofreiberg/vesper) |
| `doom-one` | [Doom One](https://github.com/doomemacs/themes) |

Every theme keeps text, muted, accent and match at 4.5:1 contrast or more on its background. Where an upstream palette falls short, only the muted color is adjusted.

Missing your favorite? Each theme is one file in [`themes/`](themes). See [Adding a theme](CONTRIBUTING.md#adding-a-theme).

#### Custom themes

Define a theme in a `[themes.<name>]` table, then select it like a built-in one:

```toml
theme = "midnight"

[themes.midnight]
base = "nord"        # built-in to inherit unset roles from, default "branch"
variant = "dark"    # optional, inherited from the base
accent = "#FF8800"
selection = "#2B3A55"
```

Roles: `bg`, `panel`, `border`, `selection`, `text`, `muted`, `accent`, `match`, `live`, `stale`, `gone`, `agent_claude`, `agent_codex`, `agent_copilot`, `agent_gemini`, `agent_grok`. Colors are `#RRGGBB` hex. `variant` is `dark` or `light` and defaults to the base theme's. An invalid hex, variant or unknown role exits with code 2 and names the key, such as `themes.midnight.accent`.

Custom themes show in `grove themes` after the built-ins. A custom theme named like a built-in replaces it and prints a warning on stderr. Contrast is up to you.

---

## Use grove from your AI app

`grove mcp` is a [Model Context Protocol](https://modelcontextprotocol.io) server. It lets an AI app search and read your coding-agent sessions. grove never calls a model itself: the app you connect does the reading and thinking.

Ask the app to mine your history. For example: "Read my last five grove sessions in this repo and add what you learn to AGENTS.md" or "Which files keep coming up in my sessions?". The app writes `AGENTS.md`, notes or fixes itself. grove only opens the door.

Four read-only tools:

| Tool | What it does |
| --- | --- |
| `search_sessions` | Search with the picker's query syntax (`repo:`, `agent:`, `branch:`, `file:`, `age:`, free text including transcript text). Takes `query`, `include_gone` and `limit` (default 20, max 100). Returns id, agent, repo, worktree, branch, directory, status, last activity, title, run state, first and last prompt, files touched and the resume command. |
| `read_session` | Read one session's user and assistant turns plus the files it touched. Takes `id`, `max_chars` (default 60000) and `offset`; a truncated page returns `next_offset`. Transcripts exist for Claude, Codex and Gemini. Other agents return their metadata and a note. |
| `sessions_for_file` | Sessions that touched a file, newest first. Takes an absolute `path`, or a relative one with `repo`. |
| `hotspots` | Files ranked by how many distinct sessions touched them. Takes optional `repo`, `age` (such as `30d`) and `limit`. |

It is read-only and local. It talks over stdio, opens no port and makes no network calls. Nothing leaves your machine except what the connected app reads, and that app may send it on to its own model. Token-like strings in transcripts and prompts (API keys, JWTs, private keys, long hex or base64 blobs) are replaced with `[redacted]` before they reach the app. Redaction is best effort, so skim sessions you would not want an AI app to see.

Apps that need a remote MCP server, such as ChatGPT connectors, are not supported: grove exposes nothing on the network.

Run `grove mcp --help` for these steps in your terminal.

Claude Code:

```sh
claude mcp add --scope user grove -- grove mcp
```

Claude Desktop, in `claude_desktop_config.json`. Use the full path from `which grove` if the app can't find it:

```json
{
  "mcpServers": {
    "grove": { "command": "grove", "args": ["mcp"] }
  }
}
```

Cursor, in `.cursor/mcp.json` (project) or `~/.cursor/mcp.json` (global):

```json
{
  "mcpServers": {
    "grove": { "command": "grove", "args": ["mcp"] }
  }
}
```

---

## How it works

1. **Discovery.** grove reads `~/.claude/projects/*/*.jsonl`, `$CODEX_HOME/sessions/YYYY/MM/DD/rollout-*.jsonl` (default `~/.codex`) and `~/.gemini/tmp/*/chats/session-*.jsonl` (or `$GEMINI_CLI_HOME/.gemini`), and recognizes every linked git worktree. For background agents, it reads the run state from `~/.claude/jobs/*/state.json`. grove finds the nearest `.git` above the session's directory. A `.git` folder is the main checkout. A `.git` file points at the main checkout, so the session joins that repo as a worktree named after its folder. This covers `git worktree add`, `claude --worktree <name>` and tools like sandwright, wherever the worktree lives.
2. **Live or gone.** A session is `live` if its working directory still exists, `gone` otherwise. Gone sessions stay hidden until you pass `--all` or press `Ctrl-a`. With the folder deleted, grove can no longer ask git, so it recognizes worktrees only under `.claude/worktrees/<name>`, `.sandwright/worktrees/<name>` and the older `.sandcastle/worktrees/<name>`.
3. **Resume.** grove changes to the session's directory and replaces itself with the agent's resume command through `exec`. No wrapper process stays behind.

---

## Supported agents

| Agent | Status |
| --- | --- |
| Claude Code | ✅ Supported |
| Codex CLI | ✅ Supported |
| Grok Build | ✅ Supported |
| GitHub Copilot CLI | ✅ Supported |
| Gemini CLI | ✅ Supported |
| VS Code chat | ❌ Can't be resumed from a terminal |

### sandwright runs

grove also lists the runs [sandwright](https://github.com/helderberto/sandwright) left in `$XDG_STATE_HOME/sandwright/runs/*.json` (default `~/.local/state/sandwright`). Each run shows its repo, worktree, branch, agent and status. Blocked and failed runs need you, so they sort first. Choose one to resume its agent in its worktree. grove skips a run file it can't read and warns you.

Each agent implements a small `Agent` interface (`Name()`, `Sessions()`, `ResumeCmd()`) in `internal/agent/<name>/`. See [CONTRIBUTING.md](CONTRIBUTING.md#adding-a-new-agent).

---

## Roadmap

- [ ] Settings file, vim keymap, and themes such as Catppuccin, Nord and Dracula
- [x] Lazygit-style dashboard
- [ ] Prune gone worktrees
- [ ] Homebrew formula
- [ ] Open a session in a new Ghostty tab or split

---

## Working with coding agents

Open issues labelled `agent-ready` are scoped for an agent to finish alone. The repo ships config for sandwright, which works through them in a sandbox:

```bash
sandwright run --issues --budget 2h
```

Setup, tokens and how it works: [docs/agent-workflows.md](docs/agent-workflows.md).

---

## Contributing

PRs welcome. Adding an agent is the best way in. See [CONTRIBUTING.md](CONTRIBUTING.md). Logo, palette and social images: [docs/brand.md](docs/brand.md).

---

## License

[MIT](LICENSE) © [Helder Berto](https://github.com/helderberto)
