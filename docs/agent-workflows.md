# Agent workflows

Open issues labelled `agent-ready` have clear acceptance criteria, so an agent can finish them alone. Issues labelled `hitl` need a person.

The repo ships config for [sandwright](https://github.com/helderberto/sandwright), which runs agents on these issues in a sandbox. It runs several issues in parallel, each in its own worktree, runs `make lint` and `make test` after the agent finishes and sends failures back, then pushes from your machine, opens a PR that closes the issue and merges it once checks pass. It skips issues with open "blocked by" links.

---

## Before you start

- **Go, golangci-lint and Claude Code** on your `PATH`. The sandbox uses your tools read-only. Homebrew installs work: `brew install go golangci-lint`.
- **`gh` signed in**: check with `gh auth status`.
- **A Claude login for the agent**: run `claude setup-token` and keep the token. The sandbox hides your own login.
- **macOS 14+ or Linux with Bubblewrap**: `sudo apt install bubblewrap`.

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

## Writing an agent-ready issue

An agent can finish an issue alone when:

- It has acceptance criteria as checkboxes, so done is unambiguous.
- All the work is in code, in this repo.
- It needs no credentials, accounts or decision only a person can make.
- It doesn't change `.github/`.

Otherwise label it `hitl`. Link order with GitHub's "blocked by", so dependent issues wait for their blockers to close.
