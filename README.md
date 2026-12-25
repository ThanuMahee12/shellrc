# shellrc 🐚

An interactive, OS-aware CLI for managing your **SSH config** — one source of
truth, generated into the files OpenSSH actually reads, the same way on Windows
and Linux.

> 🚧 **Work in progress — clean slate.** The project is being rebuilt from
> scratch; only the Go module setup is in place so far. No commands are wired yet.
>
> 🔒 **Private repo.** Intended to manage access to internal company
> infrastructure — keep it private.

## The idea

You describe each host once; shellrc stores it in a local database and generates
OpenSSH config files that `~/.ssh/config` Includes. No more hand-editing `Host`
blocks.

- **Every SSH attribute supported** — hosts are a generic, ordered list of
  `(keyword, value)` directives, so anything OpenSSH understands round-trips.
- **One source of truth** — a local SQLite store; the `~/.ssh/.shellrc/*.config`
  files are generated output, never hand-edited.
- **Single binary, pure Go** — no cgo, cross-compiles to Windows and Linux.

## Planned commands

```
shellrc init                 # set up ~/.shellrc and link ~/.ssh/config
shellrc status               # where things live + detected OS + host count
shellrc add <alias> --host <ip> --user <u> --port 22 --key <path> --ns <namespace>
shellrc list [--ns <namespace>]
shellrc show <alias>
shellrc set   <alias> <Keyword> <Value>
shellrc unset <alias> <Keyword>
shellrc mv    <alias> <new-namespace>
shellrc cp    <alias> <new-alias> [--ns …]
shellrc rm    <alias>
shellrc import [path] [--ns …] [--force]
shellrc generate             # rewrite ~/.ssh/.shellrc/*.config
```

## Building

This repo's dev machine has Smart App Control enforced, which blocks the Go
toolchain — so builds run on **Linux**, in a **Docker `golang` container**, or in
**CI**, not on that box.

```bash
go mod tidy
go build ./...
go vet ./...
```

## Status

| Phase | Scope | State |
|-------|-------|-------|
| 0 | Go module + tooling | ✅ in place |
| 1 | SSH config management (add/list/show/edit/import/generate) | 🚧 to build |
| 2 | Connection shortcuts (groups, service accounts, scp/rsync) | ⏳ later |

## License

Proprietary. See `LICENSE.md` (to be restored).
