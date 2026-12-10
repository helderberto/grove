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

## Set up

Once per machine. grove's tests start no servers, so it runs in sandwright's default sandbox, Seatbelt on macOS. No VM is needed.

- [ ] Install sandwright with pnpm, following its [getting started](https://github.com/helderberto/sandwright/blob/main/docs/getting-started.md).
- [ ] Put the token in your machine config:

  ```bash
  mkdir -p ~/.config/sandwright
  echo "CLAUDE_CODE_OAUTH_TOKEN=<token>" >> ~/.config/sandwright/env
  chmod 600 ~/.config/sandwright/env
  ```

- [ ] From the repo root, run `sandwright doctor` and fix what it reports.
- [ ] Keep the factory running: `sandwright watch add .`, then `sandwright service install`.

`.sandwright/config.json` sets what a run does. Its checks match the `lint` and `test` targets in the `Makefile`:

```json
{
  "setup": ["go mod download"],
  "checks": ["make lint", "make test"],
  "defaults": { "parallel": 2 }
}
```

If you rename a Makefile target, change the check too.

---

## Daily use

Label an issue `agent-ready`. The watch picks it up within 5 minutes and builds it. Then:

| Command | Does |
|---|---|
| `sandwright status` | Shows what runs and what needs you |
| `sandwright dashboard` | The same in a browser, at http://localhost:4477 |
| `sandwright continue <id> --note "..."` | Another pass on the same branch, with your guidance |
| `sandwright retry <id>` | The same issue again, on a fresh branch |
| `sandwright resolve <id>` | Marks a run you handled yourself |

To run by hand: `sandwright run --issues --budget 2h`, or `--issues 1 2` for these issues only.

A run that changes `.github/` isn't pushed: review it, then push it yourself. See sandwright's [tasks guide](https://github.com/helderberto/sandwright/blob/main/docs/tasks.md) for batches, retries and triage.

---

## After a reboot

1. The service starts at login. Check it with `sandwright watch --list` and `sandwright doctor`.
2. Interrupted runs resume on their own. `sandwright status` shows them.

---

## Troubleshooting

| Symptom | Fix |
|---|---|
| `sandwright doctor` reports a missing tool | Install it with `brew install go golangci-lint` |
| First check is slow | Go's caches start empty in each run and fill on first use |
| Issue never starts | It has a blocker open, or no `agent-ready` label |
| Nothing starts after an update | Restart the service: `launchctl kickstart -k gui/$(id -u)/dev.sandwright.agent` |

---

## Writing an agent-ready issue

An agent can finish an issue alone when:

- It has acceptance criteria as checkboxes, so done is unambiguous.
- All the work is in code, in this repo.
- It needs no credentials, accounts or decision only a person can make.
- It doesn't change `.github/`.

Otherwise label it `hitl`. Link order with GitHub's "blocked by", so dependent issues wait for their blockers to close.
