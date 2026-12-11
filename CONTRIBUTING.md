# Contributing

Thanks for considering a contribution. grove is a small personal tool, but PRs that help a general audience are welcome.

## What kind of contributions fit

- **New agents** (Codex, Gemini CLI, Grok CLI, others). This is the main path, see [Adding a new agent](#adding-a-new-agent)
- **Fixes** for session discovery, live/gone detection, or resume behavior
- **Picker improvements** that keep it fast and keyboard-first
- **Docs fixes** for typos, broken links, or factual errors

## What does NOT fit

- Features that need a daemon, a database, or network access
- Agent support that depends on private or paid tooling without an open alternative
- Sweeping refactors the maintainer hasn't asked for
- Theme or palette overhauls without a prior issue

When in doubt, open an issue first to discuss scope.

## Adding a new agent

1. **Find where the agent stores sessions** and the exact command that resumes one.
2. **Add synthetic fixtures** under `testdata/`. Never commit real transcripts or personal data.
3. **Write a failing test first** that parses the fixtures into sessions.
4. **Implement** `internal/agent/<name>/` with the `Agent` interface: `Name()`, `Sessions()`, `ResumeCmd()`.
5. **Register** the agent so the picker and `grove ls` include it.
6. **Give it a palette color** that fits the default Branch theme.

## Workflow

1. **Fork** the repo and create a branch from `main`:
   ```bash
   git checkout -b <type>/<short-description>
   ```
   Examples: `feat/codex-agent`, `fix/gone-detection`, `docs/install`.

2. **Write a failing test first**, then the code that makes it pass.

3. **Run the checks** before pushing:
   ```bash
   make test
   make lint
   ```

4. **Commit** with [Conventional Commits](https://www.conventionalcommits.org/):
   - `feat(<scope>): ...` for new behavior
   - `fix(<scope>): ...` for a bug fix
   - `docs: ...` for README or docs
   - `chore: ...` for tooling and structure

5. **Open a PR against `main`** with a one-line title, "What changed" and "Why" in the body, and a test plan.

## Local setup

Requires Go, `make` and [golangci-lint](https://golangci-lint.run): `brew install go golangci-lint`.

With [asdf](https://asdf-vm.com), `.tool-versions` pins Go and golangci-lint: `asdf plugin add golang && asdf plugin add golangci-lint && asdf install`.

```bash
git clone https://github.com/<you>/grove.git
cd grove
make build     # build the binary
make test      # run tests
make lint      # gofmt, go vet, golangci-lint
make install   # install grove locally
```

CI (`.github/workflows/ci.yml`, proposed in [docs/proposals/github](docs/proposals/github/README.md) until a maintainer applies it) runs these checks:

| Job | Runs | On |
| --- | --- | --- |
| `lint` | gofmt, go vet, golangci-lint at the `.tool-versions` version | every PR and push |
| `test` | `go test -race` and build on Linux | every PR and push |
| `test-macos` | `go test -race` and build on macOS | pushes to `main` and `v*` tags |
| `ci` | passes when the jobs above pass or are skipped | every PR and push |

`ci` is the only required check for branch protection. A new push to a PR cancels its previous run. Pushing a `v*` tag runs GoReleaser, which publishes binaries for macOS and Linux to a GitHub release.

Agents working through `agent-ready` issues: see [docs/agent-workflows.md](docs/agent-workflows.md).

## Conventions

- **English only** for code, comments, commits, PRs, and docs
- Keep fixtures synthetic and small

## License

By contributing, you agree your work will be licensed under the [MIT License](LICENSE).
