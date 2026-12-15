# shellrc 🐚

An interactive, OS-aware CLI for managing your **SSH config** — one source of
truth, generated into the files OpenSSH actually reads, the same way on Windows
and Linux.

> 🚧 **Work in progress.** Phase 1 (SSH config management) is implemented but has
> not been compiled yet — see [Status](#status). Phase 2 (connection shortcuts)
> is not built.
>
> 🔒 **Private repo.** Intended to manage access to internal company
> infrastructure — keep it private.

## What it does

You describe each host once; shellrc stores it in a local database and generates
OpenSSH config files that `~/.ssh/config` Includes. No more hand-editing `Host`
blocks.

- **Every SSH attribute supported** — `HostName`, `User`, `Port`, `IdentityFile`,
  `ProxyJump`, `ForwardAgent`, anything — stored generically, so new OpenSSH
  keywords just work.
- **Namespaces** — group hosts into separate files (`work`, `personal`, …),
  picked up by a single glob `Include`.
- **Import** — ingest the hosts already in your `~/.ssh/config`.
- **OS-aware** — detects the platform and behaves accordingly.
- **Single binary** — pure Go, no runtime, no cgo; cross-compiles to Windows and
  Linux.
- **Structured event log** — JSONL with rotation, retention and gzip.
- **One config file** — everything tunable lives in `~/.shellrc/settings.toml`.

## How it works

```
~/.shellrc/                        # shellrc's own home
├── settings.toml                  #   all settings (generated on first run)
├── shellrc.db                     #   SQLite store — the SOURCE OF TRUTH
└── logs/event_log.jsonl           #   rotating JSONL event log

~/.ssh/.shellrc/<namespace>.config # GENERATED from the store — never hand-edit
~/.ssh/config                      # gets: Include ~/.ssh/.shellrc/*.config
```

You run shellrc → it writes the database → it regenerates the `*.config` files →
OpenSSH reads them. The generated files are disposable; the database is truth.

## Install

Pure-Go, so a single build produces one binary:

```bash
git clone git@github.com:ThanuMahee12/shellrc.git
cd shellrc
go build -o shellrc .          # → ./shellrc (or shellrc.exe on Windows)
```

Then put it on your `PATH` and run `shellrc init`.

> **Windows note:** if your machine enforces **Smart App Control**, it will block
> an unsigned binary (including this one) from running. Build/run on Linux, or
> see [Status](#status).

## Usage

```bash
shellrc init                       # set up ~/.shellrc and link ~/.ssh/config

# add a host (common flags + any directive via --set)
shellrc add web1 --host 10.0.0.5 --user ec2-user --key ~/.ssh/id_ed25519 \
                 --proxy jump --ns work --set ForwardAgent=yes

shellrc list                       # list hosts (optionally --ns work)
shellrc show web1                  # print the generated Host block
shellrc set   web1 Port 2222       # set / change any attribute
shellrc unset web1 ForwardAgent    # remove an attribute
shellrc mv    web1 personal        # move to another namespace
shellrc cp    web1 web2            # copy under a new alias
shellrc rm    web1                 # delete

shellrc import                     # pull hosts out of ~/.ssh/config
shellrc generate                   # rewrite ~/.ssh/.shellrc/*.config
shellrc status                     # where things live + detected OS
```

After any change, just `ssh web1` — OpenSSH reads the generated config.

## Configuration

Everything is in `~/.shellrc/settings.toml`, generated with sensible defaults the
first time you run any command. Highlights:

```toml
[log]
max_size_mb    = 100      # rotate the event log at this size
retention_days = 30       # keep rotated .jsonl.gz archives this long
compress       = true

[ssh]
config_dir     = "~/.ssh/.shellrc"
user_config    = "~/.ssh/config"
manage_include = true

[ssh.defaults]
# directives applied to EVERY generated host unless it overrides them
# LogLevel = "VERBOSE"    # e.g. log how each connection authenticates
```

Edit the file and re-run any command (or `shellrc generate`) to apply.

## Status

Phase 1 is written but **not yet compiled** — the dependency tree hasn't been
fetched (`go mod tidy`) and it hasn't been built on a real toolchain. The
primary dev machine enforces Smart App Control, which blocks the Go compiler, so
building happens on Linux / CI. Expect to run `go mod tidy && go build ./...`
before first use.

**Roadmap — Phase 2 (not built):** connection shortcuts — group verbs, service
account `sudo su -` injection, and `scp`/`rsync` wrappers.

## Git setup

```bash
git clone git@github.com:ThanuMahee12/shellrc.git
cd shellrc
git config submodule.recurse true     # auto-update submodules on pull
git submodule update --init           # fetch the release-tools submodule
```

Branch off `staging`, build + vet on a machine where Go runs, then open a PR into
`main`. Full details in [docs/GIT_WORKFLOW.md](docs/GIT_WORKFLOW.md).

## Project docs

| Doc | What it covers |
|-----|----------------|
| [docs/CONTRIBUTING.md](docs/CONTRIBUTING.md) | Dev setup, architecture, invariants |
| [docs/GIT_WORKFLOW.md](docs/GIT_WORKFLOW.md) | Branching & day-to-day Git |
| [docs/BRANCHING_STRATEGY.md](docs/BRANCHING_STRATEGY.md) | Branch naming & strategy |
| [docs/COMMIT_CONVENTION.md](docs/COMMIT_CONVENTION.md) | Commit message standards |
| [docs/CHANGELOG.md](docs/CHANGELOG.md) | Version history |
| [docs/CODE_OF_CONDUCT.md](docs/CODE_OF_CONDUCT.md) | Contributor behavior |
| [LICENSE.md](LICENSE.md) | License (proprietary) |
| [CLAUDE.md](CLAUDE.md) | Working notes for Claude Code |

