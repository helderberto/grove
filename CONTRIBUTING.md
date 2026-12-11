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

## Adding a theme

A theme is one file. No Go code changes.

1. **Copy a theme** with the same mood, such as `themes/nord.toml`, to `themes/<name>.toml`. The file name is the theme's name, in kebab-case (`tokyo-night`, `rose-pine-dawn`).
2. **Set `source`** to an https link to the upstream palette.
3. **Set `variant`** to `"dark"` or `"light"`, right after `source`. The tests check it against the luminance of `bg` (light above 0.4), so a mislabeled theme fails.
4. **Set every color role** as `#RRGGBB`: `bg`, `panel`, `border`, `selection`, `text`, `muted`, `accent`, `match`, `live`, `stale`, `gone`, `agent_claude`, `agent_codex`, `agent_copilot`, `agent_gemini`, `agent_grok`.
5. **Keep it readable.** `text`, `muted`, `accent` and `match` need 4.5:1 contrast on `bg`. If the upstream palette falls short, adjust only `muted` and say so in a comment at the top of the file.
6. **Try it:** `go run . --theme <name>`, or `go run . themes` to compare it with the others in the chooser.
7. **Run `make test`.** It checks every theme file: name, `source`, `variant`, all roles, valid hex and contrast.
8. **Add a row** to the Themes table in `README.md`, run `make site-docs`, and add a line under `## [Unreleased]` in `CHANGELOG.md`.

## Workflow

1. **Fork** the repo and create a branch from `main`:
   ```bash
   git checkout -b <type>/<short-description>
   ```
   Examples: `feat/codex-agent`, `fix/gone-detection`, `docs/install`.

2. **Write a failing test first**, then the code that makes it pass.

3. **Run the checks** before pushing:
   ```bash
   make cover
   make lint
   ```
   CI fails under 90% total coverage. Codecov also checks each pull request: new lines need 80% coverage.

4. **Commit** with [Conventional Commits](https://www.conventionalcommits.org/):
   - `feat(<scope>): ...` for new behavior
   - `fix(<scope>): ...` for a bug fix
   - `docs: ...` for README or docs
   - `chore: ...` for tooling and structure

5. **Update `CHANGELOG.md`** under `## [Unreleased]` for any user-facing change ([Keep a Changelog](https://keepachangelog.com/en/1.1.0/)).

6. **Open a PR against `main`** with a one-line title, "What changed" and "Why" in the body, and a test plan.

## Local setup

Requires Go, `make` and [golangci-lint](https://golangci-lint.run): `brew install go golangci-lint`.

With [asdf](https://asdf-vm.com), `.tool-versions` pins Go and golangci-lint: `asdf plugin add golang && asdf plugin add golangci-lint && asdf install`.

```bash
git clone https://github.com/<you>/grove.git
cd grove
make build     # build the binary
make test      # run tests
make cover     # run tests with coverage, fails under 90%
make lint      # gofmt, go vet, golangci-lint
make install   # install grove locally
go tool lefthook install   # format and lint on commit
```

Lint rules come from [coding-standards](https://github.com/helderberto/coding-standards/tree/main/go). Don't edit `.golangci.yml` or `lefthook.yml` here: `go tool standards sync` overwrites them.

The website lives in `site/` (React + Vite, deployed on Vercel):

```bash
cd site
pnpm install
pnpm dev            # local server
pnpm test           # vitest
pnpm typecheck      # tsc
pnpm lint           # eslint, @helderberto/eslint-config
pnpm format         # prettier, @helderberto/prettier-config
```

After changing `README.md` or `CONTRIBUTING.md`, run `make site-docs` so `llms-full.txt` stays current. `make test` fails until you do.

CI checks, and where they run:

| Job | Pull requests | Pushes to `main` |
| --- | --- | --- |
| `lint`: gofmt, go vet, golangci-lint at the `.tool-versions` version | Ubuntu | Ubuntu |
| `test`: `make cover` and a build | Ubuntu | Ubuntu |
| `macos` workflow: `go test -race` and a build, never blocks | | macOS |
| `ci`: passes only when `lint` and `test` pass | Ubuntu | Ubuntu |
| `release`: after `lint` and `test`, when `## [Unreleased]` has entries | | Ubuntu |

`ci` is the one check the `main` ruleset requires. A new push to a pull request cancels its running CI; runs on `main` always finish.

Releases are automatic. Every merge to `main` whose `## [Unreleased]` in `CHANGELOG.md` has entries is released by the `release` job, with [`go tool release`](https://github.com/helderberto/coding-standards/tree/main/go#release):

1. `go tool release cut` picks the next version from the entries (SemVer per Keep a Changelog: `Removed` is a major bump from 1.0, `Added`, `Changed` and `Deprecated` a minor one, `Fixed` and `Security` alone a patch), moves them under it, commits `chore(release): vX.Y.Z` and tags.
2. CI pushes the commit and tag with a deploy key that may bypass the ruleset.
3. GoReleaser publishes the binaries to a GitHub release, with notes from `CHANGELOG.md`, and updates the Homebrew cask.

So a pull request with a user-facing change adds its entry under `## [Unreleased]`, and merging it ships. To batch several changes into one release, merge them in one go or hold the entries back. `go tool release draft` fills `## [Unreleased]` from Conventional Commits since the last tag, for you to edit. `go tool release cut --dry-run` shows the next version.

Agents working through `agent-ready` issues: see [docs/agent-workflows.md](docs/agent-workflows.md).

## Conventions

- **English only** for code, comments, commits, PRs, and docs
- Keep fixtures synthetic and small

## License

By contributing, you agree your work will be licensed under the [MIT License](LICENSE).
