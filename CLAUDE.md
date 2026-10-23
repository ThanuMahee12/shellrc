# CLAUDE.md

Guidance for Claude Code (and humans) working in this repo.

## What this repo is

`shellrc` — a personal **dotfiles** repo: shell configuration and command-line
shortcuts, versioned in one place and shared across machines. Covers Windows
PowerShell and Linux Bash, sharing one set of SSH host definitions.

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
│   ├── shared/                             # THE host definitions — ALL machines
│   │   ├── work/
│   │   │   ├── global.config               # Host * keepalives
│   │   │   ├── proxy.config                # sf_jump
│   │   │   ├── bench.config                # hosts `bench` rewrites IPs for
│   │   │   ├── alchemy.config              # alchmy_ny5p* + _svcP/_svcU + dev box
│   │   │   ├── cwiq-pipe.config
│   │   │   ├── sli.config                  # slidev, sliprod
│   │   │   ├── misc.config                 # databricks, sandbox, migration
│   │   │   └── github.config               # work remotes (via sf_jump)
│   │   └── thanujan/                       # ← the PERSON layer, glob-included
│   │       ├── identity.config             # the corporate username, declared ONCE
│   │       ├── github.config               # personal github.com
│   │       └── gitlab.config               # personal gitlab.com
│   ├── local/                              # per-device overrides (git-ignored)
│   ├── windows/<PC-NAME>/config            # FINAL config: Include lines only
│   └── linux/<LABEL>/config                # FINAL config: Include lines only
├── scripts/
│   ├── verify-ssh.sh                      # THE ssh audit (read-only, exit=failures)
│   └── new-person.sh                      # set the repo up for a different person
├── docs/
│   └── SETUP.md                            # new machine / new person / troubleshooting
├── .claude/
│   ├── agents/                             # repo-scoped subagents
│   │   ├── shellrc-setup.md                #   set up + diagnose a machine or person
│   │   ├── ssh-config-auditor.md
│   │   ├── ps1-validator.md
│   │   └── dotfiles-porter.md
│   └── skills/check-shellrc/               # /check-shellrc pre-commit sweep
├── registry/                              # SUBMODULE ssh_registry: hosts from S3 -> ssh config
├── kit/                                   # SUBMODULE bash_kit: the shortcuts (being moved here)
├── bin/shellrc                            # the one command; routes to the submodules
├── claude/CLAUDE.md                       # shared Claude instructions for bench-dev users
├── install.ps1                            # Windows: profile loader + ssh Include
├── install.sh                             # Linux:   bashrc loader + ssh Include
├── .gitmodules                            # registry/ + kit/
├── .gitattributes                         # Line-ending rules (ps1=CRLF, config/sh=LF)
├── .gitignore                             # Blocks keys / secrets / backups
├── README.md                              # Human setup + workflow
└── CLAUDE.md                              # This file
```

**Shell config is shared per platform; SSH config is per machine.** One
`kit/linux/bashrc` serves every Linux box, one `windows/…ps1` serves every PC, but
each machine gets its own `ssh/<platform>/<machine>/config`.

## The registry redesign

> **Current phase: submodule separation.** The S3-backed host data is deferred to
> the next version. This phase only separates code by owner, without changing
> what any machine runs:
>
> - `registry/` (ssh_registry) owns ssh-related code.
> - `kit/` (bash_kit) owns the shortcut helpers, refactored iteratively.
> - shellrc owns loaders, installers, docs, agents and the submodule pointers.
>
> Until that is complete, the `ssh/` tree in this repo is still what ssh uses,
> and no machine's `~/.ssh/config` changes. Each step must be non-production:
> existing helpers keep working at every commit.
>
> Background: the S3 design (`shellrc host create`, generated ssh config) is
> described below. Nothing in it is live for anyone yet.

**Why.** Host data was hardcoded and duplicated: the ssh configs, about 8
tables in `kit/linux/bashrc` and 11 in the PowerShell profile, and the copies had
already drifted (service-account servers, the `alc` 7-9 misprint). The redesign
keeps every server ONCE, in S3, and generates each user's ssh config from it.

### Three repos

```
ThanuMahee12/shellrc        main project: installers, docs, .claude/, bin/shellrc
├── registry/ -> ThanuMahee12/ssh_registry   servers in S3 -> ssh config (Python, uv)
└── kit/      -> ThanuMahee12/bash_kit       the shortcuts (Bash + PowerShell); README only so far
```

- All three are **private**. The submodule folders were renamed (`ssh_registry/`
  -> `registry/`, `bash_kit/` -> `kit/`); the GitHub repos keep their names.
- `ssh_registry` must never reference shellrc paths, so it works on its own.
- Submodules do not follow a plain `git pull`. Use
  `git pull --recurse-submodules` (or `git config submodule.recurse true`). A
  fresh clone needs `git submodule update --init`.
- Commit inside the submodule and push it FIRST, then commit the new pointer
  in shellrc (`git add registry`) and push that.

### Where things live

| What | Where | Notes |
|---|---|---|
| Servers (name, IP/URL, proxy, service users) | `s3://thanudev12/shellrc/ssh_registry/<module>.jsonl` | **No users, no keys.** Not in git (`*.jsonl` is git-ignored in the registry). |
| Repo settings: S3 location, cache, output, default logins | `registry/settings.toml` | No secrets. Per-user override: `~/.config/ssh_registry/settings.toml`. |
| Each user's login + key path | `~/.shellrc/cred.toml` | Written by `shellrc config`. Dir 0700, file 0600. Key **paths** only, never key material. |
| Generated ssh config | `~/.ssh/ssh_registry.config` | Never edit; regenerate. |
| Last good copy of the JSONL | `~/.cache/ssh_registry/` | Used when S3 is unreachable. |

The bucket blocks all public access; everything goes through the `aws` CLI with
the caller's own credentials (root: the EC2 instance role; thanumahee: IAM user
`bthanujan.mahendran`). Anonymous `https://` gets 403, deliberately. **Do not
use `/mnt/s3-thanudev12` for this:** on this box it is a JuiceFS mount, not the
bucket.

### Module format (JSONL)

One file per module (`cw_proxy`, `cw_alchmy`, `cw_github`, `cw_gitlab` so
far). Each line is a GROUP: shared settings plus a `servers` list. A field on a
server overrides the same field on its group.

```json
{"proxy":"sf_jump","forward_agent":true,
 "service_users":[{"flag":"P","user":"svc_dat_alchemy"},{"flag":"U","user":"svc_dat_alche_u"}],
 "servers":[{"host_name":"ny5-predpalch01","aliases":["alchmy_ny5p01"],"host":"10.202.210.141"}]}
```

- `host_name` is the name you type, `host` the IP or DNS name, `aliases` extra
  names. The alchemy servers keep `alchmy_ny5p0N` as an alias so `alc`, `xcp`
  and VS Code keep working.
- `service_users` generates `Host <name>_svc<FLAG>*` blocks with
  `RemoteCommand sudo su - <user>`. The trailing `*` keeps them out of VS
  Code's Remote Explorer; they hijack scp/rsync, so they are interactive only.
- Other group/server fields: `proxy`, `port`, `forward_agent`,
  `identities_only`, `options` (any ssh keyword), `note`. Unknown fields are
  rejected.
- Not uploaded yet: bench, SLI, `cwiq_pipe08`, databricks, sandbox, data
  migration, edpces03. A generated config is partial until they are.

### Who logs in, with which key

Most specific wins:

1. `settings.toml` `[hosts."<name>"]`: a fact about one box
   (`dev-alchmy` = `ec2-user`). Nothing overrides it.
2. `cred.toml` `[<module>]`: the user's own choice for a module.
3. `settings.toml` `[modules.<module>]`: a default (`cw_github`/`cw_gitlab` =
   `git`).
4. `cred.toml` `[global]`.

Keys come only from `cred.toml`, as one file path: `[<module>] key`, else
`[global] key`. A bare name (`id_ed25519`) is refused; a path that does not exist
yet is saved with a warning.

### The `shellrc` command

```bash
bin/shellrc config                                   # interactive menu (terminal); prints settings when piped
bin/shellrc config --global --user <login> --key ~/.ssh/id_ed25519
bin/shellrc config --module cw_alchmy --user <login> --key /path/to/key
bin/shellrc config --module cw_alchmy --unset key
bin/shellrc generate                                 # sync S3 -> cache, validate, write ~/.ssh/ssh_registry.config
bin/shellrc check | list | sync
```

`bin/shellrc` only routes to `registry/bin/ssh-registry`; the logic is in the
submodule. It is not on anyone's PATH yet (the installers do not know about it).

`generate` refuses to replace the old file unless every host resolves with
`ssh -G` (which never connects), and stops with a clear message when no login
is set. To try it without touching your real config:
`bin/shellrc generate --out /tmp/x.config` or `--stdout`.

### Working on the registry code

- Python >= 3.11 (needs `tomllib`), standard library only, run with **uv**. This
  box's default `python3` is 3.9; uv supplies 3.12/3.13. S3 goes through the
  `aws` CLI, so there is no boto3.
- `registry/bin/ssh-registry` runs `uv run --frozen` with
  `UV_PROJECT_ENVIRONMENT=~/.cache/ssh_registry/venv`, because `/opt/shellrc`
  is root-owned and shared: uv must not create `.venv` or rewrite `uv.lock`
  inside it. After changing dependencies, run `uv lock` and commit `uv.lock`.
- Code: `src/ssh_registry/` - `settings.py` (TOML + login order), `creds.py`
  (cred.toml), `hosts.py` (load + validate modules), `render.py` (ssh config
  text), `menu.py` (interactive config), `cli.py`.
- **Prove a change with `ssh -G`, not by reading the output.** Generate to a
  scratch file and diff `ssh -G <host>` against the current
  `ssh/linux/bench-dev/config` for every host, including the `_svcP`/`_svcU`
  variants. That check is how each step so far was accepted.
- Test interactive changes under a throwaway `HOME`, never your real one; the
  menu can be driven non-interactively with `script -qec 'bin/shellrc config'`.
- Writes to S3 must not clobber concurrent edits: use
  `aws s3api put-object --if-match <etag>` (or `--if-none-match '*'` for a new
  file). Supported by the installed aws-cli 2.34.

### Not done yet

1. Upload the remaining modules.
2. `shellrc host create` is on `feature/host-create` (MR open). Still to do:
   `shellrc module add|list|update|remove` and `shellrc host add|update|remove`
   (conditional S3 writes); `bench <alias> <ip>` becomes `host update`.
3. Installers: init submodules, set `submodule.recurse`, put `shellrc` on PATH,
   Include `~/.ssh/ssh_registry.config`.
4. Move the helpers into `kit/`, reading hosts from the registry instead of
   their own tables.
5. Automated tests; then retire `ssh/` and the `verify-ssh.sh` checks the
   generator now enforces.

## Single source of truth — how the profile loads

The real profile is **`kit/windows/Microsoft.PowerShell_profile.ps1`** in this repo.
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

Same shape. The real file is **`kit/linux/bashrc`** in this repo; `~/.bashrc` gets a
guarded loader block between `# >>> shellrc >>>` and `# <<< shellrc <<<` that
sources it. `install.sh` writes that block and is idempotent — re-running it
after a `git pull` is a no-op.

- ✅ **Always edit `kit/linux/bashrc`.** Reload with `. ~/.bashrc`.
- ❌ **Never edit `~/.bash_aliases_custom`** — the pre-repo copy of these
  helpers. It is root-owned, a generation behind, and `install.sh` comments out
  the block in `~/.bashrc` that sourced it. It is left on disk untouched.

**Machine label.** Per-machine paths key off a short label in
`~/.shellrc-machine` (git-ignored), written by `install.sh`. It is *not* derived
from the hostname: these boxes are EC2 instances whose auto-hostname changes
whenever the private IP does, which would orphan the config directory.

## What's in the shell helpers

The same helper functions exist twice — PowerShell in `windows/…ps1`, Bash in
`kit/linux/bashrc`. Each prints usage when called with no arguments.

| Function | Purpose |
|----------|---------|
| `bench`  | List/connect/update-IP for bench servers (`sf`, `dev`, `cw`, `devr`, `stag`). `-c` connects; `-u root` (or the `devr` alias) does `ssh -t <host> "sudo su - root"`. Reads/writes IPs in this PC's repo config (`ssh/windows/$env:COMPUTERNAME/config`). |
| `alc`    | Connect to Alchemy production servers 1–9. `alc <n>` = yourself; `alc <n> P` / `alc <n> U` inject `ssh -t <host> "sudo su - svc_dat_alchemy"` / `svc_dat_alche_u`. |
| `sli`    | Connect to SLI reporting servers (`dev` / `prod`). `sli dev S` injects `ssh -t slidev "sudo su - svc_cwiqsequent"`; the account exists on `dev` only, so `sli prod S` is refused. |
| `xcp`    | `scp` wrapper for upload/download to the bench/alchemy hosts. |
| `xrsync` | `rsync` wrapper (download default, `-up` to upload; `-del`, `-dry`, `-exclude`). |
| `devhub` | Start/stop/status of EC2 devHub instances via AWS CLI (`on`/`off`/`status`/`ip`, `-u thanu|jana`). |

All six exist on both platforms. Known divergences, PowerShell side:

- `alc`'s server list misprints 7/8/9 as `alchmy_ny5p06` (display only — it
  connects to the right host).
- `xcp`/`xrsync` accept only `alc1-6`; the Bash side accepts `alc1-9` plus
  `bench-dev`, `sli-dev` and `sli-prod`.
- `sli dev` targets host `slidev`. Both platforms define it now that the SSH
  hosts are shared.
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
- `bench`'s IP helpers need each managed host (`sf_bench`, `bench-dev-thanush`,
  `bench-dev-stag`) to stay a **standalone `Host` block with its own `HostName`
  line** in `ssh/shared/work/bench.config`. Don't group those onto multi-host
  `Host` lines.
- PowerShell `param()` blocks: every parameter needs a trailing comma. A missing
  comma is a parse error that stops the **entire** profile from loading.
- **A file may name a host without giving it a `HostName`.**
  `identity.config` does exactly that — it names 9 hosts only to set `User`. So
  the IP-rewrite helpers must require **both** an exact `Host` match **and** a
  `HostName` line in that block before claiming a file. Matching on the `Host`
  line alone makes `_shellrc_host_file sf_bench` return `identity.config`, where
  the rewrite finds no `HostName`, changes nothing and still exits 0 — the
  update vanishes. Both `_shellrc_host_file` (Bash) and `Get-HostFile`
  (PowerShell) enforce this; keep it that way.
- **The IP-rewrite helpers must target the file ssh actually HONOURS.** Both
  platforms parse the final config's `Include` lines *in order* and pick the
  first file defining the host — Bash `_shellrc_ssh_include_files` /
  `_shellrc_host_file`, PowerShell `$script:includeFiles` / `Get-HostFile`.
  Two failure modes this avoids: aimed at the final config the rewrite matches
  no `Host` block, changes no line and still exits 0 (`bench sf <ip>` silently
  discards the update); aimed at any file *containing* the host it may edit a
  block that `ssh/local/` is shadowing, so the change appears to do nothing.
  Never hardcode the file list — parse it from the Includes.
- **`bench <alias> <ip>` now writes a SHARED file.** That is the win — one edit
  propagates to every machine by git instead of drifting. It also widens the
  blast radius: a wrong IP breaks every box, so commit and push promptly, and
  pull before you edit.
- **Never match SSH hosts by substring.** `grep "Host $name"` and
  `sed "/Host $name/,/HostName/"` also match longer names — `sf_bench` hits
  `sf_bench_svc_dshare_p` — and a `bench sf <ip>` built that way silently
  rewrote two hosts, losing the second one's real IP. `kit/linux/bashrc` uses
  exact-match `awk` helpers (`_shellrc_get_host_ip` / `_shellrc_set_host_ip`);
  keep it that way.
- Bash helpers must survive `set -u`: use `"${1:-}"`, never a bare `"$1"`, for
  optional arguments.

## SSH config (in repo, SHARED + per-machine final config)

**Host definitions are shared across every machine; only the *final config* is
per-machine.** This reverses the repo's original model (full per-PC duplication)
because that model drifted: `sf_bench` ended up on `10.74.234.196` on Windows and
`10.74.235.229` on Linux, and Windows had `sf_bench_svc_dshare_p` pointing at a
different box than `sf_bench` — same host, two service accounts, two IPs. One
definition, shared, is now the source of truth.

```
ssh/shared/work/*.config       hosts every machine needs
ssh/shared/thanujan/*.config   personal identities (github.com, gitlab.com)
ssh/local/*.config             per-device overrides, git-ignored, optional
ssh/<platform>/<machine>/config  the FINAL config: Include lines ONLY
```

- ✅ **Add or edit a host in the matching `ssh/shared/**/*.config` file.** That
  is what reaches your other machines through git.
- ❌ **Never put a Host block in a machine's `config`.** It holds Include lines
  only. A host block there is invisible to `install.sh`'s seeding and to the
  `bench` helpers.
- The machine's `~/.ssh/config` is a stub that Includes its final config.
  Symlinks weren't used — they need admin on Windows; `Include` is the no-admin
  equivalent.

### Include order IS precedence — verified, not folklore

OpenSSH takes the **first** value it sees for each keyword. Tested on this repo:
an override Included *first* wins (`9.9.9.9`); the same override Included *last*
does nothing (`1.2.3.4`). So the final config's order is load-bearing:

1. `ssh/local/*.config` — per-device overrides, so they beat everything
2. `ssh/shared/thanujan/*` — personal identities
3. `ssh/shared/work/*` — work hosts (`proxy.config` early; it is the
   `ProxyJump` target for most of them, though name resolution is
   order-independent since all included files share one namespace)
4. `ssh/shared/work/global.config` **last** — `Host *` defaults, so anything
   above can still override them

Missing Include targets and globs matching nothing are ignored without error
(also verified), which is what makes `ssh/local/` genuinely optional.

### Why the final config is machine-agnostic

Every Include path is `~/shellrc/ssh/...` with **no machine label in it**, so the
file is identical on every box apart from a header comment. Both installers seed
a new machine by copying any existing machine's config and rewriting only that
comment — there is nothing else to copy, and no label to repoint.

### A different person using this repo

The corporate username is the **only** person-specific value left, and it lives
in exactly one line: `ssh/shared/thanujan/identity.config`. Everything under
`ssh/shared/work/` is username-free.

```bash
cp -r ssh/shared/thanujan ssh/shared/<their-name>
# edit the User line in <their-name>/identity.config
# edit the git IdentityFile lines if theirs differ
# in ssh/<platform>/<machine>/config, point the ONE person Include at their dir:
#   Include ~/shellrc/ssh/shared/<their-name>/*.config
```

That is why the person directory is **glob**-included while `work/` is
explicit: switching people is one line, and a person dir can grow files without
touching any machine config. `work/` stays explicit and ordered because
`global.config` must come last, and a glob would sort it 5th of 8.

Verified by simulation: with a second person dir the 9 corporate hosts pick up
their username while `sf_bench_svc_dshare_p` (`svc_dshare_p`), `SF_SANDBOX` and
`dev-alchmy` (`ec2-user`), `bench-dev-stag` (`bench`) and the git hosts (`git`)
stay untouched — everything except `user` resolves identically.

⚠️ A blanket `Host * / User <name>` override does **not** work: ten host entries
deliberately log in as something other than the person. Use the pattern list in
`identity.config`, or `ssh/local/` for a one-box exception.

⚠️ Before handing this repo to anyone, re-read the privacy warning at the top —
it documents jump-host IPs, production IPs, EC2 instance IDs and service-account
names.

### What is genuinely per-machine

Almost nothing, which is the point. Every `IdentityFile` is already a
machine-agnostic `~/.ssh/<name>` path: each device keeps its **own** key at that
path (keys are git-ignored and copied per device) and the server side authorizes
it. Users, hostnames and proxy chains are identical everywhere.

`gitlab.com` is the one host that differed — Windows used `id_gitlab`, Linux
`id_ed25519`. It now lists **both** `IdentityFile` lines: ssh tries listed
identities in order and skips ones absent on the machine, so a single shared
block serves both boxes. Retire whichever key GitLab does not actually hold.

Anything that truly must differ goes in `ssh/local/*.config` on that box only.

## Platform notes

- **Windows OpenSSH does not support connection multiplexing** (`ControlMaster` /
  `ControlPath` / `ControlPersist`). Don't add those — they error or are ignored.
- Shell is PowerShell 5.1. Prefer `if/else` over ternary/null-coalescing operators.

## Workflow

```powershell
# Windows
cd $env:USERPROFILE\shellrc
git pull                      # ALWAYS pull first (see multi-device below)
# edit kit\windows\Microsoft.PowerShell_profile.ps1  or  ssh\windows\<PC-NAME>\config
git add -A
git commit -m "tweak: <what changed>"
git push
```
Reload without restarting the shell: `. $PROFILE`.

```bash
# Linux
cd ~/shellrc
git pull
# edit kit/linux/bashrc  or  ssh/linux/<LABEL>/config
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
`local/local.sh` (both git-ignored; sourced at the end of the respective shell
config if present). Examples: a machine-specific `$env:AWS_PROFILE`, extra
aliases, a different default user. Never put device-specific values directly in
the committed profile or bashrc.

### Keeping devices in sync (avoid conflicts)
- `git pull` **before** you start editing, and **before** using `bench <alias> <ip>`
  (which rewrites this PC's `ssh/windows/<COMPUTERNAME>/config`).
- `git commit` + `git push` as soon as you finish, so other devices can pull.
- The **profile** (`windows/...ps1`) is shared by all machines — edits there apply
  everywhere after a pull. **SSH host definitions are shared too** — a server-IP
  change made anywhere reaches every machine on its next pull. That is the point
  of `ssh/shared/`, and the reason to pull before running `bench <alias> <ip>`.
- On a merge conflict, the profile and `ssh/shared/` are shared by all machines
  (only each machine's Include-only `config` is private, and it rarely changes). Resolve it, re-run the profile parse check (below), then
  `. $PROFILE`.

## Line endings

`.gitattributes` pins `*.ps1` to CRLF and `ssh/**/config` + `*.sh` to LF so files
stay consistent across Windows and Linux checkouts. Don't "fix" line endings by
hand.

## Validating changes before commit

**`scripts/verify-ssh.sh` is the authority on the ssh config.** Read-only (it
uses `ssh -G`, which never opens a connection), exits with the number of failed
checks, and is itself tested against injected regressions — a Host block left in
a machine config, a duplicated alchemy IP, the username copied back into
`shared/work/`, a blanket `User` on `Host *`, a dangling `Include`, a host with
no `HostName`, and real cross-machine drift.

```bash
scripts/verify-ssh.sh        # full output
scripts/verify-ssh.sh -q     # failures + verdict only
```

Do not reimplement its checks by hand — extend the script instead, so the agents
and `/check-shellrc` inherit the fix. Setup and troubleshooting live in
`docs/SETUP.md`.

Run `/check-shellrc` for the whole-repo sweep (secrets, line endings, PowerShell
parse), or by hand:

```powershell
# Windows: parse-check the profile (catches missing commas etc.)
$e=$null; [System.Management.Automation.Language.Parser]::ParseFile(
  "$env:USERPROFILE\shellrc\kit\windows\Microsoft.PowerShell_profile.ps1",[ref]$null,[ref]$e); $e
# Confirm functions load in a clean shell
powershell -Command "Get-Command alc,bench,xcp,xrsync,sli,devhub"
```

```bash
# Linux: syntax + confirm all six load
bash -n kit/linux/bashrc
bash -c 'set -u; . kit/linux/bashrc; for f in bench alc sli xcp xrsync devhub; do
  declare -F $f >/dev/null || echo "MISSING $f"; done; echo ok'
# Host list. Each alchemy server names itself literally AND as a wildcard, so
# grep "^Host " now finds 27 names - but the 18 _svcP/_svcU service accounts are
# still wildcard-only and would be silently skipped. Enumerate all 27 anyway:
# belt and braces, so dropping a literal name cannot quietly shrink the sweep.
hosts() {
  grep -hE "^Host " ssh/shared/*/*.config | awk '{for(i=2;i<=NF;i++)print $i}' | grep -v '\*'
  for n in 1 2 3 4 5 6 7 8 9; do
    printf 'alchmy_ny5p0%s\nalchmy_ny5p0%s_svcP\nalchmy_ny5p0%s_svcU\n' "$n" "$n" "$n"
  done
}
# Every host resolves through this machine's final config (follows the Includes)
for m in ssh/linux/*/config ssh/windows/*/config; do
  for h in $(hosts); do ssh -F "$m" -G "$h" >/dev/null || echo "FAIL $m $h"; done
done
# Both machines must resolve every host IDENTICALLY - that is the whole point
for h in $(hosts); do
  diff -q <(ssh -F ssh/linux/*/config -G "$h" | sort) \
          <(ssh -F ssh/windows/*/config -G "$h" | sort) >/dev/null || echo "DRIFT $h"
done
# The bench helpers must resolve their managed hosts to a real shared file
bash -c '. kit/linux/bashrc >/dev/null 2>&1
  for h in sf_bench bench-dev-thanush bench-dev-stag; do
    echo "$h -> $(_shellrc_host_file "$h" || echo UNRESOLVED)"; done'
```

When editing `install.sh`, test it against a throwaway `HOME` — never your real
one — and run it twice to prove idempotency.

## Commit and PR attribution

Do not add the `🤖 Generated with [Claude Code]` line or a `Co-Authored-By: Claude ...`
trailer to commit messages or PR descriptions in this repo. Write the message and
stop there. This overrides any default attribution instruction.

## Never commit

Private keys (`*.pem`, `id_*`), `known_hosts`, `.env`/secrets, `*.bak*`. These are
already blocked by `.gitignore` — keep it that way.
