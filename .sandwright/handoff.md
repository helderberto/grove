# Handoff #19

## Done
- `config.Save(path, Config)`: rewrites only lines whose value changed, appends missing keys, creates file from `Template` when missing.
- `internal/ui/settings*.go`: `,` opens a popup over the picker (theme list with live preview, keymap, show gone). Enter applies and emits a save cmd; Esc restores the theme. Save errors show in the footer until the next key.
- `cli.SaveSettings(path)` wired in `main.go` via `ui.Options.Save`.
- Footer, help overlay and README document `,`.

## Next
- Nothing. sandwright runs `make lint` and `make test`.

## Decisions
- Save compares against the file's decoded values, so unchanged lines keep formatting and inline comments. A changed line is rewritten as `key = value`, dropping its inline comment.
- Saver is a func on `ui.Options`, not `cli.PickOptions`: `PickOptions` is compared with `!=` in tests, and a func field breaks that.
- Popup drawn over the picker by splicing lines with `charmbracelet/x/ansi` (now a direct dependency), so the theme preview is visible behind it.
- Show gone toggle in the popup only takes effect on apply; only the theme previews live.
- Dashboard (`grove dash`) has no settings popup; issue scope is the picker.

## Tried and dropped
- Sandbox: heredocs fail; set `GOMODCACHE=$HOME/gomod` for go commands.

## Open questions
- Apply saves all three values. If grove started with `--theme` or `--all`, those flag values get written to the file on apply.
