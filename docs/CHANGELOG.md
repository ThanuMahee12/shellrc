# Changelog

All notable changes to this project are documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project aims to follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

Ground-up rewrite from a dotfiles repo into a Go CLI. **Not yet compiled or
released** — see `README.md` → Status.

### Added
- Go CLI `shellrc` (module `github.com/ThanuMahee12/shellrc`), cobra command
  tree: `init`, `status`, `generate`, `version`, `add`, `list`, `show`, `set`,
  `unset`, `rm`, `mv`, `cp`, `import`.
- SQLite store (`internal/store`, pure-Go `modernc.org/sqlite`) as the source of
  truth, with a generic `host_directives` model supporting every SSH attribute.
- `internal/model` — generic `Host`/`Directive` types and an advisory SSH
  attribute catalog (required / recommended / optional).
- SSH config parse + render via `kevinburke/ssh_config` (`internal/sshconfig`).
- `~/.shellrc/settings.toml` (`internal/settings`, `BurntSushi/toml`) generated
  on first run — the single source of configuration: `[general]`, `[store]`,
  `[log]`, `[ssh]` + `[ssh.defaults]`.
- Reusable JSONL event log (`internal/logx`, `slog` + `lumberjack`) with size
  rotation, retention and gzip, configurable from settings.
- The "ensure guard" (`app.Ensure`) that self-heals `~/.shellrc` before every
  command.
- OS detection (`internal/system`).
- Project docs: `CLAUDE.md`, `README.md`, `CONTRIBUTING.md`, and this changelog.

### Removed
- The previous dotfiles project: PowerShell/Bash profiles, the hand-maintained
  `ssh/` tree, installers (`install.ps1`/`install.sh`), `scripts/`, `docs/`,
  `.claude/` agents, and the `registry`/`kit` submodules. The `release`
  submodule is retained.

### Known issues
- The Go code has **never been compiled** (no `go.sum`). It must be built on a
  machine where Go runs (not the Smart-App-Control-enforced Windows box). The
  `internal/sshconfig` render path needs verifying on first build.

[Unreleased]: https://github.com/ThanuMahee12/shellrc/commits/staging
