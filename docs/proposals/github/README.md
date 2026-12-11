# Proposed `.github/` changes (#24)

Agents may not edit `.github/`, so the CI workflow and Dependabot config for #24 live here. `ci_test.go` checks them.

To apply:

```bash
cp docs/proposals/github/workflows/ci.yml .github/workflows/ci.yml
cp docs/proposals/github/dependabot.yml .github/dependabot.yml
```

Then:

1. Confirm each pinned SHA matches its version tag, such as `git ls-remote --tags https://github.com/actions/checkout v7.0.1`.
2. Make `ci` the only required status check in branch protection for `main`, and drop `test (macos-latest)` and the other old checks.
3. Point `proposalDir` in `ci_test.go` at `.github` and delete this directory.
