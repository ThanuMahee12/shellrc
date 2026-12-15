# Branching Strategy

A lightweight trunk-based flow with a shared integration branch.

## Long-lived branches

- **`main`** — always buildable/stable. Release tags are cut here. Protected:
  no direct pushes, no force-push; changes land via PR.
- **`staging`** — integration branch where in-progress work is combined before
  it is promoted to `main`.

## Short-lived branches

Branch off `staging` (or `main` for an urgent fix), one branch per unit of work:

```
<type>/<short-kebab-description>
```

| Prefix      | For |
|-------------|-----|
| `feat/`     | a new feature (`feat/connect-shortcuts`) |
| `fix/`      | a bug fix (`fix/directive-cascade`) |
| `docs/`     | documentation (`docs/settings-schema`) |
| `refactor/` | restructuring (`refactor/settings-toml`) |
| `chore/`    | maintenance (`chore/bump-deps`) |
| `ci/`       | pipeline / release (`ci/release-matrix`) |

Keep names short, lowercase, kebab-case. Delete the branch after it merges.

## Lifecycle

```
staging ──▶ feat/xyz ──(PR)──▶ main
   ▲                              │
   └────────── merge back ────────┘
```

1. `git switch -c feat/xyz` off the latest base.
2. Commit using [COMMIT_CONVENTION.md](COMMIT_CONVENTION.md); build + vet before
   pushing (on a machine where Go runs).
3. Open a PR; squash or rebase to keep history readable.
4. Merge to `main`; tag + update [CHANGELOG.md](CHANGELOG.md) when releasing.

## Versioning

[Semantic Versioning](https://semver.org/): `MAJOR.MINOR.PATCH`. While pre-1.0,
breaking changes may land in `MINOR`. Tag releases on `main` (`v0.1.0`).
