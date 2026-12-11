# Handoff #24

## Done
- Proposal in `docs/proposals/github/` (workflows/ci.yml, dependabot.yml, README with apply steps).
- `ci_test.go` checks the proposal: permissions, concurrency, timeouts, macOS push-only, `ci` gate, SHA pins, golangci-lint version vs `.tool-versions`, dependabot.
- CONTRIBUTING.md documents jobs and `ci` as required check, links the proposal.

## Next
- Person applies proposal to `.github/`, verifies SHAs, sets branch protection.

## Decisions
- Proposal mirrors `.github/` layout so applying is two `cp`s.
- Tests live in repo root next to main.go; `proposalDir` const flips to `.github` after applying.

## Tried and dropped
- Editing `.github/` directly: forbidden for agents, reverted.

## Open questions
- Action SHAs unverified (no network in sandbox).
