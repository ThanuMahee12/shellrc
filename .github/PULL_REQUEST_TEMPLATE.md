<!--
Thanks for the PR! Keep it focused on one logical change.
Title should follow Conventional Commits, e.g. "feat(host): add cp command".
-->

## What & why

<!-- What does this change do, and why is it needed? -->

## Changes

<!-- Bullet the notable changes. -->

-

## How it was verified

<!--
This repo often can't build on the Windows dev box (Smart App Control).
Say WHERE you verified (Linux / Docker golang:1.23 / CI) and WHAT you ran.
-->

- [ ] `go build ./...`
- [ ] `go vet ./...`
- [ ] `gofmt -l .` (no output)
- [ ] `go test ./...`
- Verified in: <!-- Linux / Docker / CI -->

## Checklist

- [ ] Branched off `dev` and targets `dev` (not `main`/`staging` directly)
- [ ] Commits follow the [commit convention](../CONTRIBUTING.md#4-commit-convention)
- [ ] No secrets, keys, or build artifacts committed
- [ ] `CHANGELOG.md` updated if behavior changed
- [ ] Docs updated if needed

## Related issues

<!-- e.g. Closes #12 -->
