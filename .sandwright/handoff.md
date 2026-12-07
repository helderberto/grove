# Handoff #20

## Done
- `internal/agent/codex`: lists/resumes Codex sessions, tests + synthetic fixtures.
- Registered in `main.go`. README Supported agents updated.
- Codex + ui tests pass.

## Next
- Nothing.

## Decisions
- Reviewer finding "theme.go missing AgentCodex" is a false positive, flagged twice. `AgentCodex` is defined at `internal/ui/theme.go:18` on main (b2f18f9, ancestor of this branch), mapped by `agentColor("codex")` in `internal/ui/preview.go`, tested in theme_test.go and preview_test.go. Issue says nothing to add there. Diff doesn't touch theme.go on purpose.
- Sandbox go env: asdf shim sets GOPATH to an unwritable asdf dir, so `make lint` failed creating the module cache. Fixed in the sandbox with `go env -w GOMODCACHE=$HOME/go/pkg/mod` (user go env file in sandbox HOME). No repo change: Makefile shouldn't hardcode one machine's paths. `make lint` passes.

## Tried and dropped
- None.

## Open questions
- Should sandwright's sandbox set GOMODCACHE itself?
