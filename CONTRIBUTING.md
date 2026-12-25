# Contributing to shellrc

Thanks for working on **shellrc**. This document covers everything you need:
how to build (given this repo's unusual build constraint), the branching model,
the commit convention, and the pull-request process.

> 🔒 This is a **private** repository that manages access to internal company
> infrastructure. Do not make it public and do not paste its contents into any
> external service.

---

## 1. Prerequisites

- **Go 1.23+** (see `go.mod`).
- A POSIX shell for scripts; the project targets both **Windows and Linux**.
- Git with submodule support (if/when submodules return).

### ⚠️ You may not be able to build on your own machine

The primary dev machine has **Smart App Control (SAC)** enforced on Windows 11,
which blocks the Go toolchain (`go.exe` / `asm.exe`) from running. If you hit
`An Application Control policy has blocked this file`, that is SAC — not a bug.

Build and test in an environment where the Go toolchain is allowed to run:

- **Linux** (native or a VM / bench box),
- a **Docker container**: `docker run --rm -v "$PWD":/src -w /src golang:1.23 go build ./...`,
- or **CI**.

SAC can be turned off (Windows Security → Smart App Control → Off), but that is a
one-way switch and a security decision for the machine owner.

---

## 2. Local checks (run before every PR)

Wherever the toolchain runs, a change is not "done" until all of these pass:

```bash
go mod tidy        # keep go.mod / go.sum in sync
go build ./...     # it compiles
go vet ./...       # no obvious mistakes
gofmt -l .         # prints nothing = everything is formatted
go test ./...      # tests pass
```

Do **not** assume a change compiles because it "looks right" — prove it.

---

## 3. Branching strategy

```
main      ← stable / release. Protected. Only merges from staging via PR.
  ▲
staging   ← integration. Features land here first and soak together.
  ▲
dev       ← active development line (current rebuild).
  ▲
feat/*, fix/*, docs/*, chore/*   ← short-lived topic branches off dev
```

- Branch **off `dev`** for new work; name it by type: `feat/add-host`,
  `fix/import-glob`, `docs/readme`, `chore/ci`.
- Open a PR back into **`dev`**. Promote `dev → staging → main` by PR as changes
  stabilize.
- **Always `git pull` first** — this repo is used from multiple devices.
- `main` and `master` are treated as protected; never push to them directly.

---

## 4. Commit convention

shellrc uses **[Conventional Commits](https://www.conventionalcommits.org/)**:

```
<type>(<optional scope>): <short imperative summary>

<optional body: what & why, wrapped ~72 cols>

<optional footer: BREAKING CHANGE: …, refs #123>
```

**Types:**

| Type | Use for |
|------|---------|
| `feat` | a new user-facing capability |
| `fix` | a bug fix |
| `docs` | documentation only |
| `refactor` | code change that neither fixes a bug nor adds a feature |
| `test` | adding or fixing tests |
| `build` | build system, dependencies, `go.mod` |
| `ci` | CI configuration |
| `chore` | housekeeping that doesn't touch src or tests |

**Examples:**

```
feat(host): add `shellrc add` with --set for arbitrary directives
fix(import): skip multi-pattern Host blocks instead of erroring
docs: document the SAC build constraint
build(deps): pin modernc.org/sqlite to v1.34.4
```

**Attribution:** do **not** add `🤖 Generated with …` lines or
`Co-Authored-By:` trailers to commits or PRs in this repo. Write the message and
stop.

---

## 5. Pull requests

1. Rebase/merge the latest `dev` into your branch first.
2. Ensure the section-2 checks pass in a real toolchain environment.
3. Fill in the PR template (what changed, why, how it was verified).
4. Keep PRs focused — one logical change per PR.
5. Update `CHANGELOG.md` (Unreleased section) when behavior changes.

---

## 6. Never commit

- Private keys (`*.pem`, `id_*`), `known_hosts`, `authorized_keys`.
- `.env` / secrets / credentials.
- Build artifacts (`/shellrc`, `/shellrc.exe`, `/dist/`), `*.bak*`.
- Anything under `~/.shellrc` (the SQLite DB, logs, settings) — per-machine
  runtime state, not repo content.

These are already covered by `.gitignore`; keep it that way.
