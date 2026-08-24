# shellrc

My personal shell configuration and command-line shortcuts, versioned in one place and shared across machines.

Includes:
- **PowerShell** profile with helper functions (`alc`, `bench`, `xcp`, `xrsync`, `devhub`) for connecting to and managing remote servers
- **SSH** config — host definitions, jump hosts, keep-alives (`ssh/windows/config`, wired into `~/.ssh/config` via `Include`)
- **Bash/Linux** aliases and shortcuts _(planned)_

> ⚠️ **Private repo only.** Contains internal host IPs, usernames, and service-account names. Never make public. Private keys (`*.pem`, `id_*`) are excluded via `.gitignore` and must never be committed.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # PowerShell functions (single source of truth)
├── ssh/
│   └── windows/
│       └── config                         # SSH config (single source of truth)
├── install.ps1                            # Wires up profile loader + ssh Include
└── .gitignore                             # Blocks keys / secrets / backups
```

## Setup on a new Windows machine

```powershell
git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"
```

`install.ps1` points your `$PROFILE` at `windows\Microsoft.PowerShell_profile.ps1` and your `~/.ssh/config` at `ssh\windows\config` (via `Include`), so the repo is the single source of truth — edit the files here and every new shell picks them up.

## Daily workflow

Edit the profile in the repo, then commit:

```powershell
cd "$env:USERPROFILE\shellrc"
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
