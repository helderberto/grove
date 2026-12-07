# Handoff #19

## Done
- `config.Save(path, Config)`: rewrites only lines whose value changed, appends missing keys, creates file from `Template` when missing.

## Next
- Settings overlay in `internal/ui` (`,`), wire save via cli, footer/help/README docs.

## Decisions
- Save compares against the file's decoded values, so unchanged lines keep their formatting and inline comments.
- A changed line is rewritten as `key = value`; its inline comment is dropped.

## Tried and dropped
- Sandbox: heredocs fail; set `GOMODCACHE=$HOME/gomod` for go commands.

## Open questions
