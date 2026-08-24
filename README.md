# shellrc

My personal shell configuration and command-line shortcuts, versioned in one place and shared across machines.

Includes:
- **PowerShell** profile with helper functions (`alc`, `bench`, `xcp`, `xrsync`, `devhub`) for connecting to and managing remote servers
- **SSH** config — host definitions, jump hosts, keep-alives (per-PC: `ssh/windows/<PC-NAME>/config`, wired into `~/.ssh/config` via `Include`)
- **Bash/Linux** aliases and shortcuts _(planned)_

> ⚠️ **Private repo only.** Contains internal host IPs, usernames, and service-account names. Never make public. Private keys (`*.pem`, `id_*`) are excluded via `.gitignore` and must never be committed.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # PowerShell functions (single source of truth)
├── ssh/
│   └── windows/
│       └── <PC-NAME>/                      # per-machine (e.g. SL-THANUMAHEE12)
│           └── config                      # SSH config for that PC
├── install.ps1                            # Wires up profile loader + per-PC ssh Include
├── .gitignore                             # Blocks keys / secrets / backups
├── .gitattributes                         # Line-ending rules (ps1=CRLF, config/sh=LF)
├── README.md                              # This file
└── CLAUDE.md                              # Guidance for Claude Code / contributors
```

## Setup on a new Windows machine

```powershell
git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"
```

`install.ps1` points your `$PROFILE` at `windows\Microsoft.PowerShell_profile.ps1` and your `~/.ssh/config` at `ssh\windows\<PC-NAME>\config` (via `Include`, per-machine), so the repo is the single source of truth — edit the files here and every new shell picks them up. On a new PC it seeds that machine's config folder from an existing one.

## Daily workflow

Edit the profile in the repo, then commit:

```powershell
cd "$env:USERPROFILE\shellrc"
git pull                          # pull first (multi-device)
# edit windows\Microsoft.PowerShell_profile.ps1  or  ssh\windows\<PC-NAME>\config
git add -A
git commit -m "tweak: <what changed>"
git push
```

To pull updates on another machine: `git pull` (then restart PowerShell).

## Using on multiple devices

- **Clone to `~/shellrc` on every device** (the loader and SSH `Include` assume that path).
- `git pull` before editing; `git commit` + `git push` after. Git is both the sync and the backup.
- **Keys are not in the repo.** Copy them to `~/.ssh/` on each device manually: `id_ed25519`, `id_gitlab`, `ivedha.pem`, `ec2-pair.pem`.
- **Machine-specific settings** go in `windows/local.ps1` (git-ignored, auto-loaded) — never hard-code per-device values in the committed profile.
- **SSH config is per-PC:** each machine has its own `ssh/windows/<PC-NAME>/config`. `install.ps1` seeds a new machine's folder from an existing one. A server-IP change made on one PC won't auto-apply to others — update each machine's config (or copy the file across).
