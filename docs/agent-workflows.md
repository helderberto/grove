# Agent workflows

Open issues labelled `agent-ready` have clear acceptance criteria, so an agent can finish them alone. Issues labelled `hitl` need a person.

The repo ships config for [sandwright](https://github.com/helderberto/sandwright) and [Sandcastle](https://github.com/mattpocock/sandcastle), which run agents on these issues in a sandbox.

Use one at a time. Both pick from the same `agent-ready` list, so running them together sends two agents to the same issue.

| | sandwright | Sandcastle |
|---|---|---|
| Runs | Several issues in parallel, each in its own worktree | One loop, one issue per iteration |
| Checks | Runs `make lint` and `make test` after the agent finishes, and sends failures back | The agent runs them itself, as the prompt says |
| Lands work | Pushes from your machine, opens a PR that closes the issue, merges it once checks pass | Merges into your checked-out branch; the agent closes the issue |
| Blockers | Skips issues with open "blocked by" links | The prompt tells the agent to skip them |
| Config | `.sandwright/config.json` | `.sandcastle/main.mts`, `.sandcastle/prompt.md` |

---

## Before either one

- **Go, golangci-lint and Claude Code** on your `PATH`. The sandbox uses your tools read-only. Homebrew installs work: `brew install go golangci-lint`.
- **`gh` signed in**: check with `gh auth status`.
- **A Claude login for the agent**: run `claude setup-token` and keep the token. The sandbox hides your own login.
- **macOS 14+ (Seatbelt) or Linux with Bubblewrap**: `sudo apt install bubblewrap`.

The sandbox gives each run a private `$HOME`. Go's module and build caches start empty there and fill on first use, so the first `make test` of a run downloads modules.

---

## sandwright

Install sandwright from [its repo](https://github.com/helderberto/sandwright), then put the token in your machine config once:

```bash
mkdir -p ~/.config/sandwright
echo "CLAUDE_CODE_OAUTH_TOKEN=<token>" >> ~/.config/sandwright/env
sandwright doctor
```

Run it from the repo root:

```bash
sandwright run --issues --budget 2h        # every ready issue, 2 at a time
sandwright run --issues 1 2                # these issues only
sandwright run --issues --watch --budget 8h  # keep picking up issues as they unblock
```

`.sandwright/config.json` sets the checks and the parallelism:

```json
{
  "checks": ["make lint", "make test"],
  "defaults": { "parallel": 2 }
}
```

A run that changes `.github/` isn't pushed: review it, then push it yourself. See sandwright's [tasks guide](https://github.com/helderberto/sandwright/blob/main/docs/tasks.md) for batches, retries and triage.

---

## Sandcastle

Sandcastle is a TypeScript library. Its dependencies live in `.sandcastle/`, so the repo root has no Node files. You need Node.js.

```bash
cp .sandcastle/.env.example .sandcastle/.env
```

Fill in `.sandcastle/.env`:

- `CLAUDE_CODE_OAUTH_TOKEN`: the token from `claude setup-token`.
- `GH_TOKEN`: a fine-grained token for this repo with issues read and write and contents read. The agent lists and closes issues with `gh`, and the sandbox hides your own `gh` login.

Then run it:

```bash
npm --prefix .sandcastle install
npm --prefix .sandcastle run sandcastle
```

What `.sandcastle/main.mts` does:

- Picks Seatbelt on macOS and Bubblewrap on Linux.
- Runs up to 3 iterations. Raise `maxIterations` to work through more issues in one go.
- Runs `go mod download` when the sandbox is ready.
- Uses `merge-to-head`: the agent works on a temporary branch, merged into your branch at the end.

`.sandcastle/prompt.md` lists only `agent-ready` issues, and tells the agent to follow `AGENTS.md`, verify with `make lint` and `make test`, and close the issue it finished. Edit it to change how the agent works.

---

## Writing an agent-ready issue

An agent can finish an issue alone when:

- It has acceptance criteria as checkboxes, so done is unambiguous.
- All the work is in code, in this repo.
- It needs no credentials, accounts or decision only a person can make.
- It doesn't change `.github/`.

Otherwise label it `hitl`. Link order with GitHub's "blocked by", so dependent issues wait for their blockers to close.
