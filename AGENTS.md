# AGENTS.md

Go TUI (Bubble Tea + Lip Gloss). Read `CONTRIBUTING.md` before changing code.

## Commands

- `make test`: `go test -race ./...`
- `make cover`: tests with coverage, fails under 90% total (`COVER_MIN`). Codecov also checks each PR: project 90% (may drop 1%), new lines 80% (`codecov.yml`)
- `make lint`: `gofmt -l`, `go vet ./...` and `golangci-lint run`
- `make build`: builds `./grove`
- `make site-docs`: regenerates `site/public/llms*.txt` after README or CONTRIBUTING changes
- Site (`site/`, React + Vite, `@helderberto/*` configs, profile `react-app`): `pnpm test`, `pnpm typecheck`, `pnpm lint`, `pnpm format:check`, `pnpm build`. Exact versions only. No `npx` or `pnpm dlx`.

Both `make lint` and `make test` must pass before you commit.

## Rules

- TDD: write the failing test first. Prefer table-driven tests.
- Test fixtures in `testdata/` are synthetic. Never copy real `~/.claude` session content.
- No comments, except a short "why" for something non-obvious.
- Colors only from `internal/ui/theme.go`.
- Conventional commits, one per concern. Don't touch `.github/`.
- A user-facing change also updates the website (`site/`): the landing copy if it changes what grove does, and the docs page for every key, flag, filter or setting. Run `/revise` on the copy you touched to keep it friendly. Merging to `main` releases what `## [Unreleased]` lists, so the site must already cover it.
- Versions follow [SemVer](https://semver.org/spec/v2.0.0.html). User-facing changes go under `## [Unreleased]` in `CHANGELOG.md` ([Keep a Changelog](https://keepachangelog.com/en/1.1.0/)).

## Go

golangci-lint formats and lints with the shared `.golangci.yml`. Fix what it reports. A `//nolint` names the linter and gives a reason.

- Follow the community's style: [Effective Go](https://go.dev/doc/effective_go), [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) and [Organizing a Go module](https://go.dev/doc/modules/layout).
- Start flat. Binaries go in `cmd/<name>/main.go` and private packages in `internal/`. No `pkg/`, `utils`, `common` or `models` packages.
- Name packages short, lowercase and singular, after what they provide. Don't repeat the package name: `worktree.New`, not `worktree.NewWorktree`.
- Return errors, never panic for them. Wrap with context, `fmt.Errorf("load config: %w", err)`, and check with `errors.Is` and `errors.As`.
- Make packages deep: a few exported names in front of a lot of unexported work. `go doc ./internal/<pkg>` shows a package's whole interface; keep it short. Prefer a few large packages to many small ones.
- Never export a name only so tests can reach it. Test the internals from a `package <name>` test file instead.
- Accept interfaces, return structs. Declare a small interface where it's used, not next to the type that satisfies it.
- Anything that does I/O takes a `context.Context` as its first parameter. Use `exec.CommandContext` and `http.NewRequestWithContext`.
- When a function needs many arguments, pass an options struct.
- No mutable package-level state. Pass dependencies in.
- Whoever starts a goroutine makes sure it stops. Use `errgroup` to run work in parallel and collect the first error.
- Log with `log/slog`. A CLI writes results to stdout and diagnostics to stderr.
- Keep `main` thin: it calls `run(args, out) error`, which tests call directly.
- Pin tools with `go get -tool` and run them with `go tool <name>`. golangci-lint comes from `.tool-versions`, as its maintainers advise.
- Before saying work is done, run `golangci-lint fmt`, `golangci-lint run` and `go test -race ./...`.

## Go tests

- Use the standard `testing` package with testify. `require` stops the test when a precondition fails, and `assert` checks a result.
- Write table-driven tests with `t.Run`. Call `t.Parallel()` unless the test uses `t.Chdir` or `t.Setenv`.
- Use `t.TempDir()` and `t.Context()`. Fixtures and golden files go in `testdata/`.
- Test HTTP code with `net/http/httptest`. Test a CLI end to end with `testscript` from `github.com/rogpeppe/go-internal`.
- Fake dependencies with hand-written types that satisfy a small interface. Generate mocks with mockery only when an interface is large or a test must check calls.
- Never add a `time.Sleep` to fix a flaky test. Wait on a channel or use `testing/synctest`.
