# Handoff #20

## Done
- `internal/agent/codex`: lists/resumes Codex sessions, tests + synthetic fixtures.
- Registered in `main.go`. README Supported agents updated.
- `make lint` passes in sandbox.

## Next
- Nothing.

## Decisions
- `AgentCodex` color already in `internal/ui/theme.go` on base (commit b2f18f9), wired via `agentColor` in `preview.go`. No theme change needed. Reviewer flagged theme.go as missing AgentCodex: false positive. Color predates branch (merge-base contains b2f18f9), tested in theme_test.go and preview_test.go.
- `make lint` failed: asdf shim sets GOPATH to `~/.asdf/installs/golang/1.27.4/packages`, not writable in sandbox. Fixed env-side with `go env -w GOMODCACHE=$HOME/go/pkg/mod` (sandbox HOME go env file). No repo change: sandbox issue, not code.

## Tried and dropped
- None.

## Open questions
- Should sandwright's sandbox allow writes to the asdf Go packages dir, or set GOMODCACHE itself?
