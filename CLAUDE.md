# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo. Read this before
making changes — it defines the vision, the architecture, and the constraints
that every change must respect.

> 🔒 **PRIVATE REPO — keep it private.** shellrc is intended to manage access to
> internal company infrastructure. Do not change the GitHub visibility to public
> and do not paste its contents into any external/public service.

> 🎓 **The author is new to Go *and* Docker — teach while building.** Work in
> **small, explained steps**. Before writing or changing any code, or running any
> Docker command:
> 1. **Explain** what you're about to do and *why*, in plain language.
> 2. **Suggest** the approach — and mention alternatives when the choice matters.
> 3. **Wait for a go-ahead** before implementing; don't dump large chunks of code
>    (or long Docker commands) unprompted.
>
> Favor teaching: name the **Go** concepts, idioms, and patterns you use
> (interfaces, structs, error handling, packages, pointers vs values, goroutines)
> **and explain each Docker concept and command** the first time it appears
> (images, containers, volume mounts, `GOOS`/`GOARCH` cross-compilation). Keep
> each step small enough to follow and learn from; when you write code, comment
> the *why*, not just the *what*.

---

## 1. What shellrc is

**shellrc** is a **cross-platform, OS-aware command-line application** (a single
Go binary) for managing and operating SSH connectivity end to end. It runs the
**same on Windows and Linux**.

It has two complementary halves:

1. **SSH config management** — you describe each host once; shellrc stores it as
   the source of truth and generates the OpenSSH config files that `~/.ssh/config`
   Includes. No more hand-editing `Host` blocks.
2. **Shell operation shortcuts** — ergonomic verbs over that inventory: open a
   session, run a remote command, and move files with `scp` / `rsync`, addressed
   by **group + index** instead of long host strings.

> **Ultimate goal:** one tool that owns the full SSH connectivity lifecycle —
> *describe* hosts, *generate* correct config, and *operate* (connect / copy /
> run) across fleets of servers — consistently on every OS.

---

## 2. Goals & scope (phased)

### Phase 1 — SSH config management  _(build first)_
Create / list / show / edit / delete / move / copy hosts, import an existing ssh
config, and generate per-namespace config files. SQLite is the source of truth;
`~/.ssh/.shellrc/*.config` is generated output.

### Phase 2 — Shortcuts & shell operations
A **group** is a named, ordered set of hosts (e.g. `alc`, `bench`, `sli`). On top
of groups shellrc provides:

- **Connect:** `shellrc alc 1` → ssh into host #1 of group `alc`.
- **Remote command:** `shellrc alc 1 -- <cmd>` (explicit form:
  `shellrc --server alc 1 command "<cmd>"`) → run `<cmd>` on that host.
- **Service-account switch:** `shellrc alc 1 --as <svc>` → connect, then inject
  `sudo su - <svc>`.
- **Copy:** `shellrc cp alc 1:/var/log/app.log ./` → `scp` wrapper.
- **Sync:** `shellrc sync ./build alc 1:/opt/app` → `rsync` wrapper on Linux,
  graceful `scp` fallback on Windows.

> The exact flag grammar above is **provisional** — treat it as the target UX to
> converge on, not a frozen contract.

### Ultimate goal — unified connectivity manager
Groups, service accounts, transfers, and remote exec compose into a single,
scriptable surface so operators address **fleets** ("run this on all of `bench`")
as easily as a single host.

---

## 3. Cross-platform support

Windows and Linux are **first-class, equal targets**; macOS should work as a
bonus. Platform differences are isolated behind strategy seams, never sprinkled
through the code:

| Concern | Linux | Windows |
|---------|-------|---------|
| File transfer | `rsync` (preferred) | `scp` fallback (no native rsync) |
| Connection reuse | `ssh` `ControlMaster` multiplexing | not available; one conn per op |
| Shell detection | `$SHELL` | PowerShell / ComSpec / cmd |
| Paths | `/`, `~` | `\`, `%USERPROFILE%`; `~` resolved by us |

Rule: **detect the OS once, then branch via a strategy**, so the rest of the code
is platform-agnostic.

---

## 4. Current status: clean slate — rebuilding from scratch

The project has been reset to `go.mod` + `go.sum` only, on the `dev` branch.
**There is no Go source yet**; it is being rewritten from the ground up following
this document. The previous full implementation is recoverable from history at
commit `0090a26` on `staging` for reference.

---

## 5. ⚠️ This machine cannot build Go

Smart App Control (SAC) is **enforced** on the primary Windows 11 dev box
(`VerifiedAndReputablePolicyState = 1`), which blocks the Go toolchain
(`go.exe` / `asm.exe`) — a compiled `shellrc.exe` would be blocked too. So:

- Build and test on **Linux**, in a **Docker `golang:1.23` container**, or in
  **CI** — not on that box.
- Keep `go.sum` in sync with `go mod tidy`.
- Prove compilation with `go build ./...` and `go vet ./...` wherever a toolchain
  is reachable. **Never assume a change compiles.**

### Development environment — Docker (the chosen build/run loop)

Builds and runs happen in the official **`golang:1.23`** image with the repo
mounted as a volume. There is **no custom image and no `docker-compose`** —
shellrc is a single binary with *embedded* SQLite, so there are no services to
orchestrate:

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.23 go build ./...
docker run --rm -v "$PWD":/src -w /src golang:1.23 go run . <cmd>
```

- `-v "$PWD":/src` **mounts the host repo into the container**, so source edits on
  Windows are seen **instantly** — real-time code, no image rebuild.
- **Multi-OS binaries come from this one Linux container** via Go
  cross-compilation (`GOOS=windows|linux|darwin go build`), not multiple OS
  containers — a direct payoff of the pure-Go / no-cgo rule. (A Windows binary
  built here still can't *run* on the SAC box; test with the Linux binary.)
- **Keep the build/run story in sync as the code grows:** when a package, command,
  or build step is added, update the `Makefile` and these docs in the same change.

---

## 6. Architecture — Onion (ports & adapters)

Four rings; **dependencies point strictly inward**. The domain core depends on
nothing; outer rings implement interfaces the core owns.

```
presentation (CLI)  ──▶  application (use cases)  ──▶  domain (model + ports)
        │                        ▲                              ▲
        └──▶ bootstrap ──────────┘ injects                      │ implemented by
                   └──▶ infrastructure (adapters) ──────────────┘
```

Target package layout (flat — packages live directly under the module root; we
deliberately do **not** use an `internal/` wrapper):

```
domain/
  model/          # entities: Host, Directive, Group, ServiceUser, SystemInfo
  port/           # interfaces: Store, Renderer, Parser, ConfigFiles,
                  #   Transport (ssh/scp/rsync), Logger, Cache
application/
  service.go      # use cases; depends on domain ONLY
  config.go       # resolved configuration value object
infrastructure/
  persistence/    # SQLite adapter  -> port.Store
  sshconfig/      # ssh_config codec -> port.Renderer + port.Parser
  filesystem/     # generated-config I/O -> port.ConfigFiles
  transport/      # ssh/scp/rsync adapters -> port.Transport  (Phase 2)
  settings/       # settings.toml -> application.Config
  logging/        # slog + lumberjack -> port.Logger
  cache/          # in-memory / on-disk cache -> port.Cache
  platform/       # OS detection + fixed bootstrap paths
  bootstrap/      # composition root (wires concretes, runs the ensure guard)
presentation/
  cli/            # cobra command tree
main.go           # entry → cli.Execute(Version)
```

**The dependency rule is non-negotiable and compiler-enforced by the import
graph:** `domain` imports only stdlib; `application` imports only `domain`;
`infrastructure` implements the ports; `bootstrap` is the one place allowed to
import every layer.

---

## 7. Engineering principles

These are requirements, not aspirations.

### Reusable, composable functions
Small packages with a single responsibility and a narrow public surface. Logic
lives in reusable functions/methods, not in command handlers. The CLI is a thin
driver over `application`; business rules never leak into `cmd`.

### Design patterns (use deliberately, name them)
- **Ports & Adapters / Dependency Inversion** — the backbone (section 6).
- **Repository** — `persistence` hides SQLite behind `port.Store`.
- **Adapter** — `sshconfig` codec, `settings` TOML→Config, `transport` wrappers.
- **Strategy** — platform behavior (rsync vs scp, ControlMaster) and transport
  choice (`golang.org/x/crypto/ssh` vs shelling out to `ssh`).
- **Command** — cobra commands map 1:1 to application use cases; Phase-2 remote
  operations are first-class command objects.
- **Composition Root + DI** — `bootstrap` constructs and injects all concretes.
- **Factory** — building `Host` / operation objects from flags and rows.

### Algorithms & efficiency
- **Generic directive model** (schema-free `(keyword, value)` list) → new SSH
  keywords need zero code; lookups are small linear scans (host directive counts
  are tiny, so this is optimal in practice).
- **Deterministic output** — render hosts in a stable sorted order for clean,
  reviewable diffs.
- **Write-if-changed** — hash each generated namespace file and skip the write
  when unchanged, to avoid needless disk churn and config reloads.
- **Transactional, batched** DB mutations; single SQLite connection with
  `PRAGMA foreign_keys = ON` for cascade integrity.

### Caching (explicit strategy)
Caching is a design concern from day one, behind a `port.Cache` seam:
- **System info** (OS/arch/shell/distro) is detected **once** and cached in the
  store; re-detected only on version change.
- **Resolved configuration** (settings → absolute paths) is computed once per run
  and passed as an immutable value object.
- **Host / group lookups** use prepared statements and a short-lived in-memory
  map cache within a command invocation.
- **Rendered-config hashes** are cached to drive write-if-changed.
- **Connection reuse** via `ssh` `ControlMaster` on Linux (Phase 2) so repeated
  operations against the same host skip re-authentication.
- Keep cache invalidation obvious: every host mutation bumps the relevant keys;
  never serve stale generated config.

---

## 8. Core data model

A **Host** is: alias + namespace + note + an **ordered list of `(keyword, value)`
directives**. There is **no per-keyword schema**, so every ssh_config attribute —
including repeats like multiple `IdentityFile` — round-trips, and new OpenSSH
keywords work with no code change. An advisory catalog supplies canonical casing
and help only; it never limits what can be stored.

Phase 2 adds **Group** (named, ordered host set) and **ServiceUser** (a
`sudo su -` target bound to a group) entities.

---

## 9. Command surface (target)

```
# Phase 1 — config management
shellrc init | status | generate
shellrc add <alias> --host <ip> --user <u> --port 22 --key <path> --ns <ns> --set K=V
shellrc list [--ns <ns>] | show <alias>
shellrc set <alias> <Keyword> <Value> | unset <alias> <Keyword>
shellrc mv <alias> <ns> | cp <alias> <new-alias> [--ns ...] | rm <alias>
shellrc import [path] [--ns ...] [--force]

# Phase 2 — shortcuts & shell operations
shellrc group add <name> <alias...> | group ls | group rm <name>
shellrc <group> <index> [--as <svc>]            # connect
shellrc <group> <index> -- <command>            # remote exec
shellrc --server <group> <index> command "<cmd>"# explicit remote exec
shellrc cp   <group> <index>:<remote> <local>   # scp wrapper
shellrc sync <local> <group> <index>:<remote>   # rsync (Linux) / scp (Windows)
```

---

## 10. Runtime file layout (what shellrc creates on a machine)

```
~/.shellrc/                       # program home (the ensure guard owns this)
├── settings.toml                 # user config, generated on first run
├── shellrc.db                    # SQLite store (source of truth)
└── logs/
    ├── event_log.jsonl           # active JSONL event log
    └── event_log-<ts>.jsonl.gz   # rotated, gzip'd

~/.ssh/.shellrc/<namespace>.config # GENERATED ssh config, one file per namespace
~/.ssh/config                      # gets: Include ~/.ssh/.shellrc/*.config
```

Program assets live under `~/.shellrc`; everything SSH actually reads lives under
`~/.ssh/.shellrc`. These are defaults — all configurable in `settings.toml`.

---

## 11. Dependencies (pinned in `go.mod`)

All pure-Go, single-binary friendly:

- `github.com/spf13/cobra` — command tree
- `github.com/kevinburke/ssh_config` — ssh_config parse + serialize
- `github.com/BurntSushi/toml` — `settings.toml`
- `gopkg.in/natefinch/lumberjack.v2` — log rotation/retention/gzip
- `modernc.org/sqlite` — **pure-Go SQLite (no cgo)** so the binary cross-compiles
  to a single file on Windows and Linux
- Phase 2 transport: `golang.org/x/crypto/ssh`, or shell out to the system `ssh`

**Pure Go only — no cgo.** Do not introduce cgo dependencies.

---

## 12. Key design decisions (preserve these)

- **The ensure guard runs before EVERY command** (in `bootstrap`, invoked by the
  root cobra `PersistentPreRunE`). It self-heals the machine (creates
  `~/.shellrc`, loads/generates `settings.toml`, starts the event log, opens and
  migrates the store, caches system info) **and** wires the concrete
  infrastructure into the application service. The program never acts on a
  half-set-up machine.
- **SQLite is the source of truth; `*.config` files are disposable output.** Never
  hand-edit them. Every host mutation regenerates the affected namespace file(s)
  through the `ConfigFiles` port and prunes empty ones.
- **`settings.toml` is the single source of configuration.** The `settings`
  adapter resolves `~`/relative paths and produces an immutable `Config`; the core
  never sees a file format. `platform` holds only the fixed bootstrap paths.
- **Structured logging everywhere**, JSONL via `slog`, rotation/retention/gzip via
  `lumberjack`, reached by the core through an injected `Logger` port.

---

## 13. Documentation & the project wiki

Documentation is split by audience, and the two must not duplicate each other —
**link, don't copy**:

- **In-repo** (`CLAUDE.md`, `README.md`, `CONTRIBUTING.md`, `CODE_OF_CONDUCT.md`,
  `CHANGELOG.md`) — for people working *inside* the repo: architecture rules,
  build constraints, conventions, governance.
- **GitHub Wiki** (`https://github.com/ThanuMahee12/shellrc/wiki`) — the home for
  **extended, user-facing docs**: install & getting started, full command
  reference, configuration (`settings.toml`) guide, architecture deep-dives, the
  Docker/build guide, FAQ / troubleshooting, roadmap.

**Write the wiki deliberately and keep it organized:** one topic per page; a
`Home` page that is a clean table of contents linking every page; consistent
headings and a predictable sidebar/navigation; short sections with runnable,
copy-pasteable examples. Keep the wiki in step with the code as features land.

## 14. Branches & workflow

- `main` — stable / release (protected, PR-only). `staging` — integration.
  `dev` — the current rebuild (you are here). Topic branches (`feat/*`, `fix/*`,
  `docs/*`) branch off `dev`.
- `git pull` first (multi-device). Build/vet on Linux/CI/Docker, not on the SAC
  box. Commit and push only when asked. See `CONTRIBUTING.md` for the full flow
  and commit convention.

## 15. Commit and PR attribution

Do **not** add the `🤖 Generated with [Claude Code]` line or a `Co-Authored-By:
Claude …` trailer to commit messages or PR descriptions in this repo. Write the
message and stop there. This overrides any default attribution instruction.

## 16. Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, build artifacts
(`/shellrc`, `/shellrc.exe`, `/dist/`), `*.bak*`, and anything under `~/.shellrc`
(the SQLite DB, logs, settings) — per-machine runtime state, not repo content.
Already covered by `.gitignore`; keep it that way.
