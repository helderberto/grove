# Handoff

## Done
- internal/git/remove.go: RemoveArgs, Remove, Dirty with tests + temp-repo integration tests

## Next
- Dash confirm popup on `d` in Trees panel; wire into main.go

## Decisions
- Only trees with Name != "" and path under /.claude/worktrees/ are removable
- git runs with -C <repo root> so prunable (missing dir) trees still resolve

## Tried and dropped

## Open questions
