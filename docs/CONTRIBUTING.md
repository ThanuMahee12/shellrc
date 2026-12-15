# Contributing to shellrc

Thanks for working on shellrc. This is a private project; keep it private and
never paste its contents into external services.

For the full design rationale and invariants, read [CLAUDE.md](../CLAUDE.md) — this
file is the short version for getting set up and making changes.

## Prerequisites

- **Go 1.23+**
- No C toolchain needed — shellrc is **pure Go, no cgo** (SQLite is
  `modernc.org/sqlite`). Keep it that way; do not add cgo dependencies.

## Build & test

```bash
go mod tidy        # first time: fetch deps, write go.sum
go build ./...     # compile everything
go vet ./...       # static checks
go test ./...      # tests (as they are added)

go build -o shellrc .   # produce the binary
```

### ⚠️ You may not be able to build on Windows

The primary dev machine enforces **Smart App Control (SAC)**, which blocks
`go.exe` — and any unsigned binary — from running, even from `Program Files`.
If you hit "An Application Control policy has blocked this file", you cannot
build there. **Build and test on Linux or in CI instead.** A compiled
`shellrc.exe` is also blocked on such machines.

The code has **never been compiled yet** (no `go.sum`). The first person with a
working toolchain should run `go mod tidy && go build ./... && go vet ./...` and
fix whatever surfaces — especially the `kevinburke/ssh_config` render path in
`internal/sshconfig/render.go`, which was written against the library's
construction API without a compiler.

## Architecture in one picture

```
cmd ──▶ app ──▶ store ──▶ model          model is the base layer
          ├───▶ sshconfig ──▶ model      (everything depends on it)
          ├───▶ settings
          ├───▶ logx
          └───▶ paths / system
```

- `cmd/` — cobra commands (thin; parse flags, call `app`)
- `internal/app` — orchestration: the ensure guard, generate, host operations
- `internal/store` — SQLite repository over `model.Host`
- `internal/model` — generic data model (`Host`, `Directive`) + attribute catalog
- `internal/sshconfig` — parse/serialize ssh_config (kevinburke/ssh_config)
- `internal/settings` — `settings.toml` (the single source of configuration)
- `internal/logx` — reusable JSONL event log (slog + lumberjack)
- `internal/paths` — the few FIXED locations only
- `internal/system` — OS detection

## Invariants — don't break these

1. **The ensure guard runs before every command** (`app.Ensure`). It must leave
   `~/.shellrc`, settings, the store and the log ready. Never act on a
   half-initialized machine.
2. **SQLite is the source of truth.** The `~/.ssh/.shellrc/*.config` files are
   generated; never read them back as authoritative, never hand-edit. Any host
   mutation ends by calling `app.Generate()`.
3. **Keep the host model generic.** A host is an alias + namespace + ordered
   `(keyword, value)` directives. Don't add per-keyword columns or a fixed
   attribute enum — `model.Catalog` is advisory only.
4. **`settings.toml` is the only config source.** New configurable paths/values
   go in the `settings` package (and its `defaultTOML` + `Defaults()`), not
   hardcoded. `paths` stays limited to fixed bootstrap locations.
5. **Pure Go / single binary.** No cgo, no OS-specific build tags that break
   cross-compilation.

## How to…

- **Add a command:** create `cmd/<name>.go` returning a `*cobra.Command`,
  register it in `cmd/root.go`. Do work via `env` (the `*app.Env`), not by
  touching the store directly.
- **Add a setting:** add the field + toml tag in `internal/settings`, a default
  in `Defaults()`, a line in `defaultTOML` (keep them in sync), and wire it where
  it is used.
- **Support host behavior for an attribute:** usually nothing — the generic
  model already stores any keyword. Only add to `model.Catalog` for casing/help.

## Commits & PRs

- Branch off `staging`; PRs usually target `main`.
- Write clear, imperative commit subjects (e.g. "Add import command"). Keep the
  body focused on *what changed and why*.
- **Do not** add `🤖 Generated with [Claude Code]` lines or `Co-Authored-By:
  Claude …` trailers to commits or PRs.
- If you change the generated ssh output or a setting, say so in the message.

## Submodules

`.github/workflows/release` → `ThanuMahee12/release-tools`. Use
`git pull --recurse-submodules`; on a fresh clone run `git submodule update
--init`. Commit and push inside the submodule first, then the pointer here.

## Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, build artifacts
(`/shellrc`, `*.exe`, `/dist/`), and anything under a real `~/.shellrc` (the DB,
logs, settings are per-machine runtime state). `.gitignore` already blocks these.
