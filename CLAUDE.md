# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo.

> 🔒 **PRIVATE REPO — keep it private.** It is intended to manage access to
> internal company infrastructure. Do not change the GitHub visibility to public
> and do not paste its contents into any external/public service.

## What this is

`shellrc` — an **interactive, OS-aware CLI** (single Go binary) that manages your
**SSH config** and, later, connection **shortcuts**. You describe each host once;
shellrc stores it and generates the OpenSSH config files that `~/.ssh/config`
Includes. It runs the same on Windows and Linux.

## Status: clean slate — rebuilding from scratch

The project has been **reset to a blank slate** on the `dev` branch: only
`go.mod` + `go.sum` remain. **There is no Go source yet** — it is being rewritten
from the ground up. The previous implementation (a full onion-architecture build)
is recoverable from history at commit `0090a26` on `staging` if you want to
reference it, but nothing here depends on it.

## ⚠️ This machine cannot build Go

Smart App Control (SAC) is **enforced** on this Windows 11 box
(`VerifiedAndReputablePolicyState = 1`), which blocks the Go toolchain
(`go.exe` / `asm.exe`) from running — even a compiled `shellrc.exe` would be
blocked. So:

- Build and test on **Linux**, in a **Docker `golang` container**, or in **CI** —
  not here.
- Keep `go.sum` in sync with `go mod tidy` on the first build.
- Prove changes compile with `go build ./...` and `go vet ./...` wherever a
  toolchain is reachable. **Do not assume anything compiles.**

To build natively here instead, SAC can be turned off (Windows Security → Smart
App Control → Off) — but that is a one-way switch and a security decision for the
owner, not something to do casually.

## Product vision (what to build toward)

- **SQLite is the source of truth**; the `~/.ssh/.shellrc/*.config` files are
  **generated output**, pulled in by an `Include` line in `~/.ssh/config`. Never
  hand-edit the generated files.
- **Generic directive model**: a host is an alias + namespace + an ordered list
  of `(keyword, value)` directives — no per-keyword schema — so every ssh_config
  attribute (including repeats like multiple `IdentityFile`) round-trips and new
  OpenSSH keywords need no code change.
- **Pure Go only — no cgo** (SQLite via `modernc.org/sqlite`) so the binary
  cross-compiles to Windows and Linux as a single file.
- **`settings.toml`** (`~/.shellrc/settings.toml`) is the single source of
  configuration.

Provisional command surface to aim for:

```
shellrc init | status | generate
shellrc add <alias> --host <ip> --user <u> --port 22 --key <path> --ns <ns> --set K=V
shellrc list | show <alias> | set <alias> K V | unset <alias> K
shellrc mv <alias> <ns> | cp <alias> <new> | rm <alias>
shellrc import [path] [--ns ...] [--force]
```

## Dependencies (already pinned in `go.mod`)

- `github.com/spf13/cobra` — command tree
- `github.com/kevinburke/ssh_config` — ssh_config parse + serialize
- `github.com/BurntSushi/toml` — `settings.toml`
- `gopkg.in/natefinch/lumberjack.v2` — log rotation/retention/gzip
- `modernc.org/sqlite` — pure-Go SQLite (no cgo)

## Branches & workflow

- `main` — default branch / PR target. `staging` — integration. `dev` — the
  current rebuild (you are here).
- `git pull` first (multi-device). Build/vet on Linux/CI/Docker, not on this box.
  Commit and push only when asked.

## Commit and PR attribution

Do **not** add the `🤖 Generated with [Claude Code]` line or a `Co-Authored-By:
Claude …` trailer to commit messages or PR descriptions in this repo. Write the
message and stop there. This overrides any default attribution instruction.

## Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, build artifacts
(`/shellrc`, `/shellrc.exe`, `/dist/`), `*.bak*`. Also never commit anything under
`~/.shellrc` (the SQLite DB, logs, settings) — it is per-machine runtime state,
not repo content.
