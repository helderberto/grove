# AGENTS.md

Go TUI (Bubble Tea + Lip Gloss). Read `CONTRIBUTING.md` before changing code.

## Commands

- `make test`: `go test -race ./...`
- `make lint`: `gofmt -l`, `go vet ./...` and `golangci-lint run`
- `make build`: builds `./grove`
- `make site-docs`: regenerates `site/public/llms*.txt` after README or CONTRIBUTING changes
- Site (`site/`, React + Vite, `@helderberto/*` configs, profile `react-app`): `npm test`, `npm run typecheck`, `npm run lint`, `npm run format:check`, `npm run build`. Exact versions only. No `npx`.

Both `make lint` and `make test` must pass before you commit.

## Rules

- TDD: write the failing test first. Prefer table-driven tests.
- Test fixtures in `testdata/` are synthetic. Never copy real `~/.claude` session content.
- Functions take at most 2 parameters; pass an options struct for more.
- Keep files under ~200 lines, split by concern, each with its own tests.
- No comments, except a short "why" for something non-obvious.
- Colors only from `internal/ui/theme.go`.
- Conventional commits, one per concern. Don't touch `.github/`.
- A user-facing change also updates the website (`site/`): the landing copy if it changes what grove does, and the docs page for every key, flag, filter or setting. Run `/revise` on the copy you touched to keep it friendly. Before `make release`, check the site covers everything under `## [Unreleased]`.
- Versions follow [SemVer](https://semver.org/spec/v2.0.0.html). User-facing changes go under `## [Unreleased]` in `CHANGELOG.md` ([Keep a Changelog](https://keepachangelog.com/en/1.1.0/)).
