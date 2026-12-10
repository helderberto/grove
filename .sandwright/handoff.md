# Handoff #75

## Done
- `session.Session.Run` + `NeedsYou()` (blocked/failed); `SortByRecent` puts those first.
- `internal/agent/sandwright`: reads `<state>/runs/*.json`, skips unknown version / broken file with slog warning. Wired in `main.go`.
- UI: run status in row (after label) and preview ("Run" field).
- README, site docs (Internals > Agents), `changes/75-added.md`, llms-full regenerated.

## Next
- Confirm site tests pass (`cd site && npm test`) if node_modules can be installed.

## Decisions
- Run file format guessed (sandwright#235 unreachable from sandbox): `{"version":1,"status","agent","session","worktree","branch","title","updatedAt"}` at `$XDG_STATE_HOME/sandwright/runs/*.json`, default `~/.local/state/sandwright`. All in `parse.go` / `DefaultRoot`, easy to adapt.
- Session.Agent = run's agent, so existing resume path (cli.resume by agent name) runs that agent's resume cmd in Cwd = worktree. `Sandwright.ResumeCmd` returns nil (unused).
- Runs without agent/session/worktree skipped silently (not a format error).
- CHANGELOG guarded by hook; entry in `changes/75-added.md`.

## Tried and dropped
- gh/curl/local sandwright source for the real format: no auth/network/permission.

## Open questions
- Real run file schema and state dir from sandwright#235.
- Agent session lives in the sandbox HOME; does `claude --resume <id>` from real HOME find it?
- Duplicate rows if the same session is also found by its agent's own source. No dedupe yet.
- `run:` filter and `grove ls` column for run status not added.
