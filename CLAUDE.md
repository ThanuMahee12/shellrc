# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo.

## What this repo is

`shellrc` — a personal **dotfiles** repo: shell configuration and command-line
shortcuts, versioned in one place and shared across machines. Covers Windows
PowerShell and Linux Bash, each with its own per-machine SSH config.

> 🔒 **PRIVATE REPO — keep it private.** It documents internal company
> infrastructure (jump-host IPs, production server IPs, service-account names,
> EC2 instance IDs, usernames). Do **not** change the GitHub visibility to public
> and do **not** paste its contents into any external/public service.

## Layout

```
shellrc/
├── windows/
│   └── Microsoft.PowerShell_profile.ps1   # THE real PowerShell profile (edit here)
├── linux/
│   ├── bashrc                             # THE real Bash helpers (edit here), shared
│   └── local.sh                           # per-device overrides (git-ignored)
├── ssh/
│   ├── windows/
│   │   └── <PC-NAME>/                      # per-machine (e.g. SL-THANUMAHEE12)
│   │       └── config                      # THE real SSH config for that PC (edit here)
│   └── linux/
│       └── <LABEL>/                        # per-machine (e.g. bench-dev)
│           ├── config                      # INDEX ONLY — Include lines, no hosts
│           └── conf.d/                     # THE real host blocks (edit here)
│               ├── 10-github.config
│               ├── 11-gitlab.config
│               ├── 20-jump.config          # sf_jump (ProxyJump target)
│               ├── 30-bench.config         # hosts `bench` rewrites IPs for
│               ├── 40-alchmy.config
│               └── 50-extra.config
├── .claude/
│   ├── agents/                             # repo-scoped subagents (validators, porter)
│   └── skills/check-shellrc/               # /check-shellrc pre-commit sweep
├── install.ps1                            # Windows: profile loader + ssh Include
├── install.sh                             # Linux:   bashrc loader + ssh Include
├── .gitattributes                         # Line-ending rules (ps1=CRLF, config/sh=LF)
├── .gitignore                             # Blocks keys / secrets / backups
├── README.md                              # Human setup + workflow
└── CLAUDE.md                              # This file
```

**Shell config is shared per platform; SSH config is per machine.** One
`linux/bashrc` serves every Linux box, one `windows/…ps1` serves every PC, but
each machine gets its own `ssh/<platform>/<machine>/config`.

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

### Linux: how the bashrc loads

Same shape. The real file is **`linux/bashrc`** in this repo; `~/.bashrc` gets a
guarded loader block between `# >>> shellrc >>>` and `# <<< shellrc <<<` that
sources it. `install.sh` writes that block and is idempotent — re-running it
after a `git pull` is a no-op.

- ✅ **Always edit `linux/bashrc`.** Reload with `. ~/.bashrc`.
- ❌ **Never edit `~/.bash_aliases_custom`** — the pre-repo copy of these
  helpers. It is root-owned, a generation behind, and `install.sh` comments out
  the block in `~/.bashrc` that sourced it. It is left on disk untouched.

**Machine label.** Per-machine paths key off a short label in
`~/.shellrc-machine` (git-ignored), written by `install.sh`. It is *not* derived
from the hostname: these boxes are EC2 instances whose auto-hostname changes
whenever the private IP does, which would orphan the config directory.

## What's in the shell helpers

The same helper functions exist twice — PowerShell in `windows/…ps1`, Bash in
`linux/bashrc`. Each prints usage when called with no arguments.

| Function | Purpose |
|----------|---------|
| `bench`  | List/connect/update-IP for bench servers (`sf`, `dev`, `cw`, `devr`, `stag`). `-c` connects; `-u root` (or the `devr` alias) does `ssh -t <host> "sudo su - root"`. Reads/writes IPs in this PC's repo config (`ssh/windows/$env:COMPUTERNAME/config`). |
| `alc`    | Connect to Alchemy production servers 1–9. `alc <n>` = yourself; `alc <n> P` / `alc <n> U` inject `ssh -t <host> "sudo su - svc_dat_alchemy"` / `svc_dat_alche_u`. |
| `sli`    | Connect to SLI reporting servers (`dev` / `prod`). |
| `xcp`    | `scp` wrapper for upload/download to the bench/alchemy hosts. |
| `xrsync` | `rsync` wrapper (download default, `-up` to upload; `-del`, `-dry`, `-exclude`). |
| `devhub` | Start/stop/status of EC2 devHub instances via AWS CLI (`on`/`off`/`status`/`ip`, `-u thanu|jana`). |

All six exist on both platforms. Known divergences, PowerShell side:

- `alc`'s server list misprints 7/8/9 as `alchmy_ny5p06` (display only — it
  connects to the right host).
- `xcp`/`xrsync` accept only `alc1-6`; the Bash side accepts `alc1-9` plus
  `bench-dev`, `sli-dev` and `sli-prod`.
- `sli dev` targets host `slidev`, which the Windows SSH config does not define
  (the Linux config does).
- `xcp`/`xrsync` `-u P|U` build `*_svcP`/`*_svcU` hosts. Those carry
  `RemoteCommand`, which hijacks a transfer, so that path cannot work as written.
  The Bash side warns on stderr when you use it; PowerShell fails silently.

The `dotfiles-porter` agent in `.claude/agents/` exists to diff these two and
port a helper across.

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
- **The IP-rewrite helpers must target the file that OWNS the host.**
  `_shellrc_host_file` resolves a host name to the `conf.d/*.config` file
  defining it; `_shellrc_get_host_ip` / `_shellrc_set_host_ip` go through it.
  Do not point them back at `_shellrc_ssh_config` (the index): the awk rewrite
  would match no `Host` block, change no line and still exit 0, so
  `bench sf <ip>` would silently discard the update.
- **Never match SSH hosts by substring.** `grep "Host $name"` and
  `sed "/Host $name/,/HostName/"` also match longer names — `sf_bench` hits
  `sf_bench_svc_dshare_p` — and a `bench sf <ip>` built that way silently
  rewrote two hosts, losing the second one's real IP. `linux/bashrc` uses
  exact-match `awk` helpers (`_shellrc_get_host_ip` / `_shellrc_set_host_ip`);
  keep it that way.
- Bash helpers must survive `set -u`: use `"${1:-}"`, never a bare `"$1"`, for
  optional arguments.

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

On Linux the same model applies with `ssh/linux/<LABEL>/config`, wired by
`install.sh` as `Include ~/shellrc/ssh/linux/<LABEL>/config`. The Linux config is
a generation ahead of the Windows one: it additionally defines `slidev`,
`github.schonfeld.com`, and 15 `*_svcP`/`*_svcU` hosts carrying `RemoteCommand`
(the model Windows dropped).

### Linux: the config is SPLIT into conf.d/

`ssh/linux/<LABEL>/config` is an **index only** — one `Include` line, zero Host
blocks. The 42 host definitions live in `ssh/linux/<LABEL>/conf.d/*.config`,
grouped by purpose (github / gitlab / jump / bench / alchmy / extra).

- ✅ **Add or edit a host in the matching `conf.d/*.config` file.**
- ❌ **Never put a Host block in the index `config`.** OpenSSH takes the *first*
  value it sees per keyword, so anything below the `Include` can only override
  what the parts already set.
- Numeric prefixes fix include order — `Include` expands its glob lexically.
  All included files share one namespace, so `ProxyJump sf_jump` in
  `40-alchmy.config` resolves against `20-jump.config` regardless of file.
- The Include path is **absolute and names the machine dir**
  (`~/shellrc/ssh/linux/<LABEL>/conf.d/*.config`). `install.sh` rewrites that
  label when it seeds a new machine — if you copy a machine dir by hand, fix
  the Include line yourself or every host resolves from the other box.
- Windows is **not** split yet; `ssh/windows/<PC>/config` is still one flat
  file. Known divergence, not an oversight.
- The Linux config still has **no `Host *` block** (Windows has one with
  keepalives). Pre-existing divergence, deliberately untouched so the split
  resolves byte-identically to the flat file it replaced.

Key hosts: `sf_jump` (jump host), `bench-dev-thanush`, `bench-dev-stag`, `sf_bench`,
`alchmy_ny5p01`–`09`, `slidev`, `sliprod`. Global keep-alives (`ServerAliveInterval`,
`Compression`) are set via a top `Host *` block; Schonfeld hosts route through
`ProxyJump sf_jump`.

## Platform notes

- **Windows OpenSSH does not support connection multiplexing** (`ControlMaster` /
  `ControlPath` / `ControlPersist`). Don't add those — they error or are ignored.
- Shell is PowerShell 5.1. Prefer `if/else` over ternary/null-coalescing operators.

## Workflow

```powershell
# Windows
cd $env:USERPROFILE\shellrc
git pull                      # ALWAYS pull first (see multi-device below)
# edit windows\Microsoft.PowerShell_profile.ps1  or  ssh\windows\<PC-NAME>\config
git add -A
git commit -m "tweak: <what changed>"
git push
```
Reload without restarting the shell: `. $PROFILE`.

```bash
# Linux
cd ~/shellrc
git pull
# edit linux/bashrc  or  ssh/linux/<LABEL>/config
git add -A
git commit -m "tweak: <what changed>"
git push
```
Reload without restarting the shell: `. ~/.bashrc`.

## Multi-device usage

This repo is used on several machines. Git is the sync mechanism **and** the
backup — there are no manual `.bak` files to keep; roll back with
`git checkout <commit> -- <file>` or `git revert`.

### First-time setup on a new device
```powershell
# Windows
git clone git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"
```

```bash
# Linux  (the label keys this box's ssh config dir; omit it to be prompted)
git clone git@github.com:ThanuMahee12/shellrc.git ~/shellrc
~/shellrc/install.sh <machine-label>
```
- **Always clone to `~/shellrc`** (`$env:USERPROFILE\shellrc` on Windows). Both
  loaders and both `~/.ssh/config` Includes hard-assume that path.
- Both installers are idempotent — safe to re-run after a `git pull`. Each backs
  up what it replaces to `*.bak-<timestamp>`.

### Per-device SECRETS are NOT in the repo
The SSH config references key files by path, but the keys themselves are
`.gitignore`d and must be copied to each device manually into `~/.ssh/`:
`id_ed25519`, `id_gitlab`, `ivedha.pem`, `ec2-pair.pem`. Without them, host
definitions resolve but auth fails. Never commit these.

### Per-device OVERRIDES
Anything that must differ per machine goes in `windows\local.ps1` or
`linux/local.sh` (both git-ignored; sourced at the end of the respective shell
config if present). Examples: a machine-specific `$env:AWS_PROFILE`, extra
aliases, a different default user. Never put device-specific values directly in
the committed profile or bashrc.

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

Run `/check-shellrc` (the skill in `.claude/skills/`) for the full sweep, or by
hand:

```powershell
# Windows: parse-check the profile (catches missing commas etc.)
$e=$null; [System.Management.Automation.Language.Parser]::ParseFile(
  "$env:USERPROFILE\shellrc\windows\Microsoft.PowerShell_profile.ps1",[ref]$null,[ref]$e); $e
# Confirm functions load in a clean shell
powershell -Command "Get-Command alc,bench,xcp,xrsync,sli,devhub"
```

```bash
# Linux: syntax + confirm all six load
bash -n linux/bashrc
bash -c 'set -u; . linux/bashrc; for f in bench alc sli xcp xrsync devhub; do
  declare -F $f >/dev/null || echo "MISSING $f"; done; echo ok'
# Every host resolves THROUGH the index, so the Include is followed.
# Inventory comes from conf.d/*.config; resolution goes through config.
for m in ssh/linux/*/; do
  for h in $(grep -hE "^Host " "$m"config "$m"conf.d/*.config 2>/dev/null \
             | awk '{for(i=2;i<=NF;i++)print $i}' | grep -v '\*'); do
    ssh -F "$m/config" -G "$h" >/dev/null || echo "FAIL $m $h"
  done
done
# The bench helpers must resolve their managed hosts to a real conf.d file
bash -c '. linux/bashrc >/dev/null 2>&1
  for h in sf_bench bench-dev-thanush bench-dev-stag; do
    echo "$h -> $(_shellrc_host_file "$h" || echo UNRESOLVED)"; done'
```

When editing `install.sh`, test it against a throwaway `HOME` — never your real
one — and run it twice to prove idempotency.

## Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, `*.bak*`. These are
already blocked by `.gitignore` — keep it that way.
