# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo.

> 🔒 **PRIVATE REPO — keep it private.** It is intended to manage access to
> internal company infrastructure. Do not change the GitHub visibility to public
> and do not paste its contents into any external/public service.

## What this repo is

`shellrc` — an **interactive, OS-aware CLI** (single Go binary) that manages your
**SSH config** and (later) connection **shortcuts**. You describe hosts once;
shellrc stores them and generates the OpenSSH config files that `~/.ssh/config`
Includes. It runs the same on Windows and Linux.

This is a ground-up rewrite. The repo previously was a dotfiles project
(PowerShell/Bash profiles, hand-maintained `ssh/` tree, `registry`/`kit`
submodules); that is all gone. Only the `release` submodule under
`.github/workflows/release` remains.

## Current phase

**Phase 1 — SSH config handling — is implemented** (not yet compiled, see below):
create / list / show / edit / delete / move / copy hosts, import an existing ssh
config, and generate per-namespace config files.

**Phase 2 — shortcuts — is NOT built yet**: the group verbs (`alc`, `bench`,
`sli`), service-account `sudo su -` injection, and `scp`/`rsync` wrappers. When
adding them, connecting is `golang.org/x/crypto/ssh` or shelling out to `ssh`;
config parsing/rendering already lives in `internal/infrastructure/sshconfig`.

## ⚠️ Build status: NOT yet compiled

The Go code has been written but **never compiled** — there is no `go.sum`, and
the dependency tree has not been fetched. **This machine cannot build it:**
Smart App Control (SAC) is *enforced* on this Windows 11 box (`VerifiedAndReputable
PolicyState = 1`), which blocks `go.exe` from running — even Google-signed, even
from `Program Files`. **A compiled `shellrc.exe` would be blocked too.** So:

- Build and test on **Linux** (e.g. a bench-dev box) or in **CI**, not here.
- First build must run `go mod tidy` (pins versions, writes `go.sum`).
- **Verify on first build**, especially: the `kevinburke/ssh_config` *render*
  path (`internal/infrastructure/sshconfig/render.go`) was written against the
  library's construction API blind — confirm `Host.String()` output is clean.

Do not assume any change compiles. When you can reach a Go toolchain, prove it
with `go build ./...` and `go vet ./...`.

## Layout

Onion architecture: four rings, dependencies point strictly **inward**. The
`domain` core depends on nothing; `application` depends only on the domain's
entities + interfaces (ports); `infrastructure` implements those ports; the
`bootstrap` composition root wires the concretes; `presentation` (the CLI)
drives the application service.

```
shellrc/
├── main.go                                   # entry → cli.Execute(Version)
├── go.mod                                    # module github.com/ThanuMahee12/shellrc
├── internal/
│   ├── domain/                               # ── CORE (center): no outward deps ──
│   │   ├── model/                            #   generic entities (the base layer)
│   │   │   ├── host.go                       #     Host, Directive, Get/Set/Unset, ValidName
│   │   │   ├── attribute.go                  #     advisory SSH attribute Catalog
│   │   │   └── system.go                     #     SystemInfo value type
│   │   └── port/ports.go                     #   interfaces: Store, Renderer, Parser,
│   │                                         #     ConfigFiles, Logger (implemented outward)
│   ├── application/                          # ── USE CASES: deps = domain only ──
│   │   ├── service.go                        #   Service: Init, Generate, host ops, Import, Status
│   │   └── config.go                         #   Config: resolved config value object
│   ├── infrastructure/                       # ── ADAPTERS: implement the ports ──
│   │   ├── persistence/                      #   SQLite impl of port.Store (pure-Go driver)
│   │   │   ├── store.go                      #     Open, migrate, schema, SaveSystem, HostCount
│   │   │   └── hosts.go                      #     Save/Get/List/Delete/Move/Copy/Set/Unset/Namespaces
│   │   ├── sshconfig/                        #   Codec = port.Renderer + port.Parser
│   │   │   ├── parse.go                      #     Decode an ssh config → []model.Host
│   │   │   └── render.go                     #     model.Host → ssh config text
│   │   ├── filesystem/configfiles.go         #   port.ConfigFiles: write/prune/include/open
│   │   ├── settings/settings.go              #   settings.toml schema, Load, ToConfig()
│   │   ├── logging/logging.go                #   slog + lumberjack JSONL log; port.Logger
│   │   ├── platform/                         #   OS detection + the FIXED bootstrap paths
│   │   │   ├── system.go                     #     Detect() → model.SystemInfo
│   │   │   └── paths.go                      #     ~/.shellrc, settings.toml locations
│   │   └── bootstrap/bootstrap.go            #   composition root = the ensure guard
│   └── presentation/                         # ── UI (outermost): drives application ──
│       └── cli/                              #   cobra command tree
│           ├── root.go                       #     root + PersistentPreRunE → bootstrap.Ensure
│           ├── basic.go                      #     init, status, generate, version
│           ├── host.go                       #     add, list, show, set, unset, rm, mv, cp
│           └── import.go                     #     import
├── .github/workflows/
│   ├── release                   # submodule (ThanuMahee12/release-tools)
│   └── sync-submodules.yml
├── docs/                         # CONTRIBUTING, GIT_WORKFLOW, COMMIT_CONVENTION,
│                                 #   BRANCHING_STRATEGY, CHANGELOG, CODE_OF_CONDUCT,
│                                 #   PULL_REQUEST_TEMPLATE, ISSUE_TEMPLATE
├── README.md                     # root (landing page)
├── LICENSE.md                    # root (proprietary)
├── .gitattributes / .gitignore / .gitmodules
└── CLAUDE.md                     # root — this file (auto-loaded by Claude Code)
```

### Layering (onion — dependencies point inward only, no cycles)

```
presentation/cli ──▶ application ──▶ domain/model
       │                  └────────▶ domain/port  ◀── (interfaces)
       │                                   ▲
       └──▶ infrastructure/bootstrap       │ implemented by
                  │                         │
                  └──▶ persistence · sshconfig · filesystem ·
                       settings · logging · platform ─────────┘
```

Rules the compiler now enforces by import graph:
- **`domain`** imports nothing outward (only stdlib). It owns the entities
  (`model`) and the interfaces (`port`).
- **`application`** imports `domain/model` + `domain/port` only — never a
  concrete store, ssh_config lib, or the filesystem. Use cases orchestrate
  through ports.
- **`infrastructure`** implements the ports (`persistence` → `port.Store`,
  `sshconfig.Codec` → `port.Renderer`/`Parser`, `filesystem` →
  `port.ConfigFiles`, `logging` → `port.Logger`). `settings` adapts the TOML
  file into `application.Config`.
- **`bootstrap`** is the one place that may import every layer: it constructs
  the concrete adapters and injects them into `application.Service`.
- **`presentation/cli`** depends inward on `application` (+ `bootstrap` only to
  build the service).

## Runtime file layout (what shellrc creates on a machine)

```
~/.shellrc/                       # program home (the ensure guard owns this)
├── settings.toml                 # user config, generated on first run
├── shellrc.db                    # SQLite store (source of truth)
└── logs/
    ├── event_log.jsonl           # active JSONL event log
    └── event_log-<ts>.jsonl.gz   # rotated, gzip'd (flat, same dir)

~/.ssh/.shellrc/<namespace>.config  # GENERATED ssh config, one file per namespace
~/.ssh/config                       # gets: Include ~/.ssh/.shellrc/*.config
```

Program assets live under `~/.shellrc`; everything SSH actually reads lives under
`~/.ssh/.shellrc`. These are the defaults — all configurable in `settings.toml`.

## Key design decisions (preserve these)

- **The ensure guard runs before EVERY command** (`bootstrap.Ensure`, invoked
  by the root cobra `PersistentPreRunE`). It is the composition root: self-heals
  (creates `~/.shellrc`, loads/generates `settings.toml`, starts the event log,
  opens and migrates the store, caches system info) **and** wires the concrete
  infrastructure adapters into `application.Service` through its ports. The
  program never acts on a half-set-up machine. Keep it that way.
- **SQLite is the source of truth; the `~/.ssh/.shellrc/*.config` files are
  generated output.** Never hand-edit them. Every host mutation calls
  `Service.Generate()`, which rewrites the affected namespace file(s) via the
  `port.ConfigFiles` adapter and prunes empty ones.
- **Generic directive model = all SSH attributes supported.** A host is an alias
  + namespace + an ordered list of `(keyword, value)` directives
  (`host_directives` table). There is no per-keyword schema, so any ssh_config
  attribute — including repeats like multiple `IdentityFile` — round-trips, and
  new OpenSSH keywords work with no code change. `model.Catalog` is *advisory*
  only (casing/help/required-vs-optional); it never limits what can be stored.
- **`settings.toml` is the single source of configuration.** The
  `infrastructure/settings` package owns every configurable location (store
  path, log dir, ssh config dir, user config, namespace default), resolves `~`
  and relative paths, and adapts the TOML into `application.Config` via
  `ToConfig()` — so the core sees only resolved values, never a file format.
  `infrastructure/platform` holds ONLY the fixed locations needed to bootstrap
  (`~/.shellrc`, `settings.toml`). Do not reintroduce hardcoded configurable
  paths elsewhere.
- **Pure Go only — no cgo.** SQLite is `modernc.org/sqlite` (no gcc), so the
  binary cross-compiles to Windows and Linux as a single file. Do not add cgo
  dependencies.
- **Reusable structured logging.** `logging.Info/Warn/Error/Event/With` are
  package-level — call them anywhere, no logger threading. The application core
  reaches them through the injected `port.Logger` (`logging.Port()`). JSONL via
  `slog`, rotation/retention/gzip via `lumberjack`, driven by `settings.toml
  [log]`.

## Settings schema (`~/.shellrc/settings.toml`)

Generated with defaults on first run. Sections: `[general]` (default_namespace),
`[store]` (database), `[log]` (dir/file/level/max_size_mb/max_backups/
retention_days/compress), `[ssh]` (config_dir/user_config/manage_include) and
`[ssh.defaults]` — a table of ssh directives applied to **every** generated host
unless the host overrides them. Auth logging is just `LogLevel = "VERBOSE"` in
`[ssh.defaults]`. Keep `settings.Defaults()` and the `defaultTOML` template in
sync.

## Command surface

```
shellrc init                 # create ~/.shellrc, write configs, link ~/.ssh/config
shellrc status               # where things live + detected OS + host count
shellrc add <alias> --host <ip> --user <u> --port 22 --key <path> \
            --proxy <jump> --ns <namespace> --set Key=Value   # any attribute
shellrc list [--ns <namespace>]
shellrc show <alias>
shellrc set   <alias> <Keyword> <Value>      # edit/update any attribute
shellrc unset <alias> <Keyword>
shellrc mv    <alias> <new-namespace>        # move
shellrc cp    <alias> <new-alias> [--ns …]   # copy
shellrc rm    <alias>
shellrc import [path] [--ns …] [--force]     # ingest an existing ssh config
shellrc generate                             # rewrite ~/.ssh/.shellrc/*.config
```

## Dependencies

All pure-Go, single-binary friendly:

- `github.com/spf13/cobra` — command tree
- `github.com/kevinburke/ssh_config` — ssh_config parse + serialize
- `github.com/BurntSushi/toml` — `settings.toml`
- `gopkg.in/natefinch/lumberjack.v2` — log rotation/retention/gzip
- `modernc.org/sqlite` — pure-Go SQLite (no cgo)

## Submodules

`.github/workflows/release` → `ThanuMahee12/release-tools` (intended for building
and publishing release binaries). Submodules do not follow a plain `git pull`;
use `git pull --recurse-submodules`, and `git submodule update --init` on a fresh
clone. Commit/push inside the submodule first, then the pointer here.

## Workflow

```bash
git pull                                  # pull first (multi-device)
# edit Go sources
go build ./... && go vet ./...            # on Linux/CI — NOT on this SAC box
git add -A
git commit -m "<what changed>"
git push
```

## Commit and PR attribution

Do not add the `🤖 Generated with [Claude Code]` line or a `Co-Authored-By:
Claude …` trailer to commit messages or PR descriptions in this repo. Write the
message and stop there. This overrides any default attribution instruction.

## Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, build artifacts
(`/shellrc`, `/shellrc.exe`, `/dist/`), `*.bak*`. These are already blocked by
`.gitignore` — keep it that way. Also never commit anything under `~/.shellrc`
(the SQLite DB, logs, settings) — it is per-machine runtime state, not repo
content.
