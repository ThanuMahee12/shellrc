# Git Workflow

How changes flow through this repo. See also
[BRANCHING_STRATEGY.md](BRANCHING_STRATEGY.md) and
[COMMIT_CONVENTION.md](COMMIT_CONVENTION.md).

## Branches

- **`main`** — stable. PRs target `main`.
- **`staging`** — integration branch for in-progress work.
- **feature/fix branches** — short-lived, branched off `staging` (or `main`).

## First-time setup

```bash
git clone git@github.com:ThanuMahee12/shellrc.git
cd shellrc
git config submodule.recurse true     # auto-update submodules on pull
git submodule update --init           # fetch the release-tools submodule
```

## Day-to-day

```bash
git pull --recurse-submodules          # pull FIRST, including submodules
git switch -c feat/<short-name>        # branch off the base

# ...make changes...
go build ./... && go vet ./...         # on Linux/CI — not the SAC Windows box

git add -A
git commit -m "feat(scope): summary"   # see COMMIT_CONVENTION.md
git push -u origin feat/<short-name>
```

Open a Pull Request into the base branch (usually `main`) using the
[PR template](PULL_REQUEST_TEMPLATE.md).

## Rules

- **Pull before you edit.** This repo is used on multiple machines.
- **Build and vet before pushing** — on a machine where Go runs. Do not push
  code you could not compile without saying so in the PR.
- **Submodules:** commit and push inside the submodule first, then commit the
  updated pointer here. A plain `git pull` does not update submodules — use
  `--recurse-submodules`.
- **No force-push** to `main` or `staging`.
- **No secrets.** Never commit keys, `known_hosts`, `.env`, or anything under a
  real `~/.shellrc`.

## Releases

Release builds are produced via the `release-tools` submodule
(`.github/workflows/release`). Tag versions per
[Semantic Versioning](https://semver.org/) and record them in
[CHANGELOG.md](CHANGELOG.md).
