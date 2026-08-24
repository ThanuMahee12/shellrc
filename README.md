# shellrc

My personal shell configuration and command-line shortcuts, versioned in one place and shared across machines.

Includes:
- **PowerShell** profile with helper functions (`alc`, `bench`, `xcp`, `xrsync`, `devhub`) for connecting to and managing remote servers
- **Bash/Linux** aliases and shortcuts _(planned)_
- **SSH** config — host definitions, jump hosts, keep-alives _(planned)_

> ⚠️ **Private repo only.** Contains internal host IPs, usernames, and service-account names. Never make public. Private keys (`*.pem`, `id_*`) are excluded via `.gitignore` and must never be committed.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # PowerShell functions (single source of truth)
├── install.ps1                            # Wires up the loader on a Windows machine
└── .gitignore                             # Blocks keys / secrets / backups
```

## Setup on a new Windows machine

```powershell
git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"
```

`install.ps1` points your `$PROFILE` at `windows\Microsoft.PowerShell_profile.ps1` in this repo, so the repo is the single source of truth — edit the file here and every new shell picks it up.

## Daily workflow

Edit the profile in the repo, then commit:

```powershell
cd "$env:USERPROFILE\shellrc"
git add -A
git commit -m "tweak: <what changed>"
git push
```

To pull updates on another machine: `git pull` (then restart PowerShell).
