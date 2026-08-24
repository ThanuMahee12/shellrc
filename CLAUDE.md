# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo.

## What this repo is

`shellrc` — a personal **dotfiles** repo: shell configuration and command-line
shortcuts, versioned in one place and shared across machines. Currently Windows
PowerShell + SSH config; Linux/Bash is planned.

> 🔒 **PRIVATE REPO — keep it private.** It documents internal company
> infrastructure (jump-host IPs, production server IPs, service-account names,
> EC2 instance IDs, usernames). Do **not** change the GitHub visibility to public
> and do **not** paste its contents into any external/public service.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # THE real PowerShell profile (edit here)
├── ssh/
│   └── windows/
│       └── <PC-NAME>/                      # per-machine (e.g. SL-THANUMAHEE12)
│           └── config                      # THE real SSH config for that PC (edit here)
├── install.ps1                            # Wires up profile loader + ssh Include
├── .gitignore                             # Blocks keys / secrets / backups
├── README.md                              # Human setup + workflow
└── CLAUDE.md                              # This file
```

Planned (not yet added): `linux/` (bash aliases), `install.sh`.

## Single source of truth — how the profile loads

The real profile is **`windows/Microsoft.PowerShell_profile.ps1`** in this repo.
The machine's actual `$PROFILE`
(`~/OneDrive/Documents/WindowsPowerShell/Microsoft.PowerShell_profile.ps1`) is a
**3-line loader** that dot-sources the repo file. They are two separate files, NOT
a symlink and NOT synced.

- ✅ **Always edit the repo file** (`windows/...ps1`). Changes take effect on the
  next shell start because the loader sources it.
- ❌ **Never edit the OneDrive `$PROFILE`** — it is only the loader and does not
  copy back here.

`install.ps1` regenerates that loader on a new machine (and backs up any existing
profile to `*.bak-<timestamp>`).

## What's in the PowerShell profile

Helper functions for connecting to / managing remote servers. Each prints usage
when called with no arguments.

| Function | Purpose |
|----------|---------|
| `bench`  | List/connect/update-IP for bench servers (`sf`, `dev`, `cw`, `devr`, `stag`). `-c` connects; `-u root` (or the `devr` alias) does `ssh -t <host> "sudo su - root"`. Reads/writes IPs in this PC's repo config (`ssh/windows/$env:COMPUTERNAME/config`). |
| `alc`    | Connect to Alchemy production servers 1–9. `alc <n>` = yourself; `alc <n> P` / `alc <n> U` inject `ssh -t <host> "sudo su - svc_dat_alchemy"` / `svc_dat_alche_u`. |
| `sli`    | Connect to SLI reporting servers (`dev` / `prod`). |
| `xcp`    | `scp` wrapper for upload/download to the bench/alchemy hosts. |
| `xrsync` | `rsync` wrapper (download default, `-up` to upload; `-del`, `-dry`, `-exclude`). |
| `devhub` | Start/stop/status of EC2 devHub instances via AWS CLI (`on`/`off`/`status`/`ip`, `-u thanu|jana`). |

### Conventions to preserve when editing these functions
- **One SSH config entry per machine.** Different users are selected at connect
  time by injecting `ssh -t <host> "sudo su - <account>"` — do NOT reintroduce
  per-user `Host` aliases (`*_svcP`, `*_svcU`, `*-root`). Those break `scp`/`rsync`
  because `RemoteCommand` overrides the transfer command.
- `bench`'s `Get-HostIP` / `Set-HostIP` parse the per-PC repo config
  (`ssh/windows/$env:COMPUTERNAME/config`) with a regex that needs each managed host
  (`sf_bench`, `bench-dev-thanush`, `bench-dev-stag`) to stay a **standalone `Host`
  block with its own `HostName` line**. Don't group those onto multi-host `Host` lines.
- PowerShell `param()` blocks: every parameter needs a trailing comma. A missing
  comma is a parse error that stops the **entire** profile from loading.

## SSH config (in repo, PER-PC)

SSH config is **per-machine**: the real file is
**`ssh/windows/<COMPUTERNAME>/config`** (this machine: `SL-THANUMAHEE12`). Each PC
has its own full config folder — the shared hosts are intentionally duplicated per
machine (chosen over a shared+override model for full isolation). The machine's
`~/.ssh/config` is a stub: `Include ../shellrc/ssh/windows/<COMPUTERNAME>/config`
(relative path resolves from `~/.ssh`). Symlinks weren't used — they require admin
here; `Include` is the no-admin equivalent.

- ✅ **Edit `ssh/windows/<COMPUTERNAME>/config`** for the machine you're on.
  `~/.ssh/config` stays the one-line Include stub — don't put hosts there.
- `bench`'s `$sshConfig` uses `$env:COMPUTERNAME`, so `Get-HostIP` / `Set-HostIP`
  read/update **this PC's** config (so `bench sf <newip>` edits the per-PC file —
  commit it afterward). Because configs are per-PC, an IP change on one machine does
  NOT propagate to others; update each machine's config (or copy the file over).
- **New machine:** `install.ps1` detects `$env:COMPUTERNAME`; if that PC has no
  folder yet, it seeds one by copying an existing PC's config as a starting point,
  then you review + commit `ssh/windows/<NEWPC>/config`.

Key hosts: `sf_jump` (jump host), `bench-dev-thanush`, `bench-dev-stag`, `sf_bench`,
`alchmy_ny5p01`–`09`, `sliprod`. Global keep-alives (`ServerAliveInterval`,
`Compression`) are set via a top `Host *` block; Schonfeld hosts route through
`ProxyJump sf_jump`.

## Platform notes

- **Windows OpenSSH does not support connection multiplexing** (`ControlMaster` /
  `ControlPath` / `ControlPersist`). Don't add those — they error or are ignored.
- Shell is PowerShell 5.1. Prefer `if/else` over ternary/null-coalescing operators.

## Workflow

```powershell
cd $env:USERPROFILE\shellrc
git pull                      # ALWAYS pull first (see multi-device below)
# edit windows\Microsoft.PowerShell_profile.ps1  or  ssh\windows\<PC-NAME>\config
git add -A
git commit -m "tweak: <what changed>"
git push
```
Reload without restarting the shell: `. $PROFILE`.

## Multi-device usage

This repo is used on several machines. Git is the sync mechanism **and** the
backup — there are no manual `.bak` files to keep; roll back with
`git checkout <commit> -- <file>` or `git revert`.

### First-time setup on a new device
```powershell
git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"
```
- **Always clone to `~/shellrc`** (`$env:USERPROFILE\shellrc`). The profile loader
  and the `~/.ssh/config` Include both hard-assume that path.
- `install.ps1` is idempotent — safe to re-run after a `git pull`.

### Per-device SECRETS are NOT in the repo
The SSH config references key files by path, but the keys themselves are
`.gitignore`d and must be copied to each device manually into `~/.ssh/`:
`id_ed25519`, `id_gitlab`, `ivedha.pem`, `ec2-pair.pem`. Without them, host
definitions resolve but auth fails. Never commit these.

### Per-device OVERRIDES
Anything that must differ per machine goes in `windows\local.ps1`
(git-ignored; sourced at the end of the profile if present). Examples: a
machine-specific `$env:AWS_PROFILE`, extra aliases, a different default user.
Never put device-specific values directly in the committed profile.

### Keeping devices in sync (avoid conflicts)
- `git pull` **before** you start editing, and **before** using `bench <alias> <ip>`
  (which rewrites this PC's `ssh/windows/<COMPUTERNAME>/config`).
- `git commit` + `git push` as soon as you finish, so other devices can pull.
- The **profile** (`windows/...ps1`) is shared by all machines — edits there apply
  everywhere after a pull. **SSH configs are per-PC**, so a server-IP change on one
  machine does NOT reach the others automatically; update each machine's own config
  (or copy the file across) and commit.
- On a merge conflict, the profile is the only file all machines share (per-PC ssh
  configs rarely collide). Resolve it, re-run the profile parse check (below), then
  `. $PROFILE`.

## Line endings

`.gitattributes` pins `*.ps1` to CRLF and `ssh/**/config` + `*.sh` to LF so files
stay consistent across Windows and Linux checkouts. Don't "fix" line endings by
hand.

## Validating changes before commit

```powershell
# Parse-check the profile (catches missing commas etc.)
$e=$null; [System.Management.Automation.Language.Parser]::ParseFile(
  "$env:USERPROFILE\shellrc\windows\Microsoft.PowerShell_profile.ps1",[ref]$null,[ref]$e); $e
# Confirm functions load in a clean shell
powershell -Command "Get-Command alc,bench,xcp,xrsync,sli,devhub"
```

## Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, `*.bak*`. These are
already blocked by `.gitignore` — keep it that way.
