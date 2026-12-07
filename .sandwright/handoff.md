# Handoff #20

## Done
- `internal/agent/codex`: lists/resumes Codex sessions, tests + synthetic fixtures.
- Registered in `main.go`. README Supported agents updated.
- Codex + ui tests pass.

## Next
- Nothing.

## Decisions
- Reviewer finding "theme.go missing AgentCodex" is a false positive, flagged twice. `AgentCodex` is defined at `internal/ui/theme.go:18` on main (b2f18f9, ancestor of this branch), mapped by `agentColor("codex")` in `internal/ui/preview.go`, tested in theme_test.go and preview_test.go. Issue says nothing to add there. Diff doesn't touch theme.go on purpose.
- Sandbox go env: asdf GOPATH not writable; run with `GOMODCACHE=$HOME/go/pkg/mod GOPATH=$HOME/go`. Env issue, no repo change.

## Tried and dropped
- None.

## Open questions
- Should sandwright's sandbox set GOMODCACHE itself?
