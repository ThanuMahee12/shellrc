# shellrc

My personal shell configuration and command-line shortcuts, versioned in one place and shared across machines.

Includes:
- **PowerShell** profile with helper functions (`bench`, `alc`, `sli`, `xcp`, `xrsync`, `devhub`) for connecting to and managing remote servers
- **Bash/Linux** the same six helpers in `kit/linux/bashrc`, shared by every Linux box
- **SSH** config — host definitions, jump hosts, keep-alives, per machine (`ssh/windows/<PC-NAME>/config`, `ssh/linux/<LABEL>/config`), wired into `~/.ssh/config` via `Include`

> ⚠️ **Private repo only.** Contains internal host IPs, usernames, and service-account names. Never make public. Private keys (`*.pem`, `id_*`) are excluded via `.gitignore` and must never be committed.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # PowerShell functions (source of truth)
├── linux/
│   └── bashrc                             # Bash functions (source of truth)
├── ssh/
│   ├── shared/work/*.config                # host definitions — ALL machines
│   ├── shared/thanujan/*.config             # personal github / gitlab
│   ├── local/*.config                      # per-device overrides (git-ignored)
│   ├── windows/<PC-NAME>/config            # final config: Include lines only
│   └── linux/<LABEL>/config                # final config: Include lines only
├── registry/                              # SUBMODULE ssh_registry: S3 host data -> generated ssh config
├── kit/                                   # SUBMODULE bash_kit: shortcut helpers (in progress)
├── bin/shellrc                            # routes config/generate/host to the registry
├── scripts/verify-ssh.sh                  # ssh audit (read-only; exit = failures)
├── scripts/new-person.sh                  # set up for a different person
├── docs/SETUP.md                          # new machine / new person / troubleshooting
├── .claude/                               # repo agents + /check-shellrc skill
├── install.ps1                            # Windows: profile loader + ssh Include
├── install.sh                             # Linux:   bashrc loader + ssh Include
├── .gitignore                             # Blocks keys / secrets / backups
├── .gitattributes                         # Line-ending rules (ps1=CRLF, config/sh=LF)
├── README.md                              # This file
└── CLAUDE.md                              # Guidance for Claude Code / contributors
```

Shell config is shared per platform; SSH config is per machine.

## Setup on a new machine

```powershell
# Windows
git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"
```

```bash
# Linux - the label names this box's ssh config dir; omit it to be prompted
git clone --recurse-submodules git@github.com:ThanuMahee12/shellrc.git ~/shellrc
~/shellrc/install.sh bench-dev
```

Each installer points your shell config and your `~/.ssh/config` at the repo (the
latter via `Include`, per-machine), so the repo is the single source of truth —
edit the files here and every new shell picks them up. On a new machine it seeds
that machine's SSH config folder from an existing one. Both are idempotent and
back up whatever they replace to `*.bak-<timestamp>`.

`install.sh` additionally retires the old root-owned `~/.bash_aliases_custom`
block in `~/.bashrc`, since the repo copy supersedes it.

## Daily workflow

Edit the profile in the repo, then commit:

```powershell
cd "$env:USERPROFILE\shellrc"
git pull                          # pull first (multi-device)
# edit kit\windows\Microsoft.PowerShell_profile.ps1  or  ssh\windows\<PC-NAME>\config
git add -A
git commit -m "tweak: <what changed>"
git push
```

On Linux, edit `kit/linux/bashrc` or a host file under `ssh/shared/` (each
machine's own `config` is just `Include` lines — add hosts to the matching
shared file, never to that) and reload with
`. ~/.bashrc`.

To pull updates on another machine: `git pull` (then restart your shell).

Before committing, run `/check-shellrc` in Claude Code — it sweeps for leaked
secrets, wrong line endings, syntax errors, and unresolvable SSH hosts.

## Setup

Full guide, including a different person and troubleshooting: **[docs/SETUP.md](docs/SETUP.md)**.

```bash
git clone git@github.com:ThanuMahee12/shellrc.git ~/shellrc
~/shellrc/install.sh <machine-label>
cp /path/to/id_ed25519 ~/.ssh/ && chmod 600 ~/.ssh/id_ed25519
. ~/.bashrc
~/shellrc/scripts/verify-ssh.sh          # exit 0 = clean
```

Set it up for someone else — one command, `--dry-run` to preview:

```bash
scripts/new-person.sh <name> --user <corporate-login>
```

## Using on multiple devices

- **Clone to `~/shellrc` on every device** (the loader and SSH `Include` assume that path).
- `git pull` before editing; `git commit` + `git push` after. Git is both the sync and the backup.
- **Keys are not in the repo.** Copy them to `~/.ssh/` on each device manually: `id_ed25519`, `id_gitlab`, `ivedha.pem`, `ec2-pair.pem`.
- **Machine-specific settings** go in `local/local.ps1` or `local/local.sh` (git-ignored, auto-loaded) — never hard-code per-device values in the committed profile.
- **Linux machine label** lives in `~/.shellrc-machine` (git-ignored), written by `install.sh`. It keys the machine's final SSH config dir and is deliberately not the hostname, which on EC2 changes with the instance's IP.
- **SSH hosts are shared:** every machine reads the same `ssh/shared/**/*.config`, so a server-IP change reaches your other boxes on their next `git pull`. Only the Include-only `ssh/<platform>/<machine>/config` is per machine, and both installers generate it. Anything that must differ on one device goes in `ssh/local/*.config` (git-ignored).
