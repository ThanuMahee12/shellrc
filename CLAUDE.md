# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo.

## What this repo is

`shellrc` — a personal **dotfiles** repo: shell configuration and command-line
shortcuts, versioned in one place and shared across machines. Currently Windows
PowerShell; Linux/Bash and SSH config are planned.

> 🔒 **PRIVATE REPO — keep it private.** It documents internal company
> infrastructure (jump-host IPs, production server IPs, service-account names,
> EC2 instance IDs, usernames). Do **not** change the GitHub visibility to public
> and do **not** paste its contents into any external/public service.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # THE real PowerShell profile (edit here)
├── install.ps1                            # Wires up the loader on a Windows machine
├── .gitignore                             # Blocks keys / secrets / backups
├── README.md                              # Human setup + workflow
└── CLAUDE.md                              # This file
```

Planned (not yet added): `ssh/config`, `linux/` (bash aliases), `install.sh`.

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
| `bench`  | List/connect/update-IP for bench servers (`sf`, `dev`, `cw`, `devr`, `stag`). `-c` connects; `-u root` (or the `devr` alias) does `ssh -t <host> "sudo su - root"`. Reads/writes IPs in `~/.ssh/config`. |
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
- `bench`'s `Get-HostIP` / `Set-HostIP` parse `~/.ssh/config` with a regex that
  needs each managed host (`sf_bench`, `bench-dev-thanush`, `bench-dev-stag`) to
  stay a **standalone `Host` block with its own `HostName` line**. Don't group
  those onto multi-host `Host` lines.
- PowerShell `param()` blocks: every parameter needs a trailing comma. A missing
  comma is a parse error that stops the **entire** profile from loading.

## SSH config relationship (external, not yet in repo)

The functions depend on `~/.ssh/config` host aliases: `sf_jump` (jump host),
`bench-dev-thanush`, `bench-dev-stag`, `sf_bench`, `alchmy_ny5p01`–`09`, `sliprod`,
etc. That file also sets global keep-alives (`ServerAliveInterval`, `Compression`)
and routes Schonfeld hosts through `ProxyJump sf_jump`. It is **not** in this repo
yet — when adding it, wire it via SSH `Include` (or a symlink) so the repo stays
the single source of truth, and repoint `bench`'s `$sshConfig` variable accordingly.

## Platform notes

- **Windows OpenSSH does not support connection multiplexing** (`ControlMaster` /
  `ControlPath` / `ControlPersist`). Don't add those — they error or are ignored.
- Shell is PowerShell 5.1. Prefer `if/else` over ternary/null-coalescing operators.

## Workflow

```powershell
cd $env:USERPROFILE\shellrc
# edit windows\Microsoft.PowerShell_profile.ps1
git add -A
git commit -m "tweak: <what changed>"
git push
```
Reload without restarting: `. $PROFILE`. On another machine:
`git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"` then
`& "$env:USERPROFILE\shellrc\install.ps1"`.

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
