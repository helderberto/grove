# Handoff

## Done
- internal/git/remove.go: RemoveArgs (no --force, refuses main/non-.claude trees), Remove, Dirty; unit + temp-repo integration tests
- internal/ui/dash_remove.go: `d` in Trees panel opens y/N popup (branch, dirty state); y runs remove as tea.Cmd; error shown in Gone color; success drops tree from list
- README key table updated

## Next
- Nothing; all acceptance criteria met

## Decisions
- Removable = Tree.Name != "" and path under /.claude/worktrees/
- git runs with -C <repo root> so prunable (missing dir) trees still resolve
- Dash defaults remove/dirty to git.Remove/git.Dirty; tests override the private fields (no new DashOptions fields)
- Dirty check runs synchronously when popup opens (one fast git status)
- Popup replaces the dash view, centered, like the picker help overlay

## Tried and dropped

## Open questions
- Should `d` on a non-removable tree show a message instead of doing nothing?
- Should prunable (dir already gone) worktrees use `git worktree prune` instead?
