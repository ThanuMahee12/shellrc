# shellrc (Go CLI)

Refactor of the setup tooling into one cross-platform binary, `shellrc` (`shellrc.exe` on Windows).

## Goal
- One binary per platform: `shellrc.exe` for Windows, `shellrc` for Linux.
- Replaces the install scripts and the setup steps: ssh config, shell loaders, machine label.
- Generates the ssh config from the registry database, and the shell shortcuts from kit.

## Planned commands
- `shellrc init` — machine label, key search or generation, ssh config include.
- `shellrc generate` — wraps the registry generator, writes `~/.shellrc` files.
- `shellrc verify` — machine checks (the current `verify-ssh.sh` checks).
- `shellrc update` — fetch the latest release binary.

## Stack
- Go, standard library for files, processes (`ssh -G`, `ssh-keygen`) and HTTP.
- SQLite through `modernc.org/sqlite` (pure Go, no C compiler).
- Releases: GitHub Actions builds both platforms per tag, with SHA-256 checksums.

## Status
Planning only. The Python registry remains the reference for the behaviour until the port is done.
