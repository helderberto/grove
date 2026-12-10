# Handoff #75

## Done
- `session.Session.Run` + `NeedsYou()` (blocked/failed); `SortByRecent` puts those first.
- `internal/agent/sandwright`: reads `<state>/runs/*.json`, skips unknown version / broken file with slog warning. Wired in `main.go`.
- UI: run status in row and preview ("Run" field).
- README, site docs, `changes/75-added.md`, llms-full regenerated.
- Merged origin/main (a2ba240, #91). main also added `Session.Run` (claude background jobs, "background, <state>"); both share the field. Build, `go test -race ./...`, `make lint` pass after merge.

## Next
- If the PR still shows conflicts, `git fetch` (no network in sandbox) and merge the newer main.

## Decisions
- Run file format guessed (sandwright#235 unreachable): `{"version":1,"status","agent","session","worktree","branch","title","updatedAt"}` at `$XDG_STATE_HOME/sandwright/runs/*.json`, default `~/.local/state/sandwright`. In `parse.go` / `DefaultRoot`.
- Session.Agent = run's agent, so existing resume path runs that agent's resume cmd in Cwd = worktree.
- `NeedsYou` matches only exact "blocked"/"failed"; claude's "background, failed" doesn't sort first. Kept: claude jobs aren't sandwright runs.

## Tried and dropped
- gh/curl for the real format and for fetching origin: no network/auth.

## Open questions
- Real run file schema and state dir from sandwright#235.
- Does `claude --resume <id>` from real HOME find a session made in the sandbox HOME?
- Duplicate rows if the same session is also found by its agent's own source.
