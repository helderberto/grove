# Handoff: #11 git status in dashboard preview

## Done
- `internal/git/status.go`: `ParseStatus` (porcelain v2) + `ReadStatus(dir)`. Fixtures `testdata/status-*.txt`.
- `internal/ui/dash_git.go`: async `statusMsg` cmd on Init and tree change; stale results (path != selected tree) dropped; preview "Git" section with `loading…`, branch `↑N ↓N`, up to 10 `M path` lines, `+N more`, `clean`, `unavailable`.
- `main.go` passes `git.ReadStatus` via `DashOptions.Status`.

## Next
- Nothing; all acceptance criteria met.

## Decisions
- Ahead `↑` and `clean` use Live; behind `↓` and file codes use Stale. No new colors.
- File code = index status if set, else worktree status; untracked `?`, conflicts `U`.
- Staleness checked by comparing msg path to currently selected tree path, so Init (value receiver) needs no state.
- Git section rendered above the session preview; nil `Status` option hides it (keeps old tests and picker unaffected).

## Tried and dropped
- None.

## Open questions
- Should file codes get distinct colors per kind (untracked vs modified)? Used Stale for all.
- No refresh of status while dashboard stays on a tree; re-selecting reloads.
