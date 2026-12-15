<!--
PR title should follow COMMIT_CONVENTION.md, e.g. "feat(cmd): add connect".
-->

## Summary

<!-- What does this change do, and why? -->

## Type of change

- [ ] feat — new feature
- [ ] fix — bug fix
- [ ] docs — documentation
- [ ] refactor — no behavior change
- [ ] build/ci/chore
- [ ] breaking change

## Related

<!-- Closes #… / relates to … -->

## Checklist

- [ ] Branched off `staging` (or justified otherwise)
- [ ] Commits follow [COMMIT_CONVENTION.md](COMMIT_CONVENTION.md)
- [ ] `go build ./...` passes (on a machine where Go runs)
- [ ] `go vet ./...` passes
- [ ] `go test ./...` passes (or no tests affected)
- [ ] Settings changes: `Defaults()` **and** `defaultTOML` kept in sync
- [ ] Docs updated (README / CLAUDE / CHANGELOG) if behavior changed
- [ ] No secrets, keys, or `~/.shellrc` runtime files committed
- [ ] No `Co-Authored-By: Claude` / "Generated with Claude Code" trailers

## Notes for reviewers

<!-- Anything unverified (e.g. couldn't build locally), risks, or follow-ups. -->
