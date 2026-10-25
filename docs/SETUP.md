# Setup

Find your situation, run the commands, and stop.

| I want to… | Go to |
|---|---|
| Set this up on a machine I've never used | [New machine](#new-machine) |
| Generate or update my ssh config | [Generated ssh config](#generated-ssh-config) |
| Add a host, a login or a person | [Changing the hosts](#changing-the-hosts) |
| Set it up for a **different person** | [New person](#new-person) |
| Check nothing is broken | [Verify](#verify) |
| Find out what is not done yet | [Not done yet](#not-done-yet) |
| Understand why it's shaped this way | [How it fits together](#how-it-fits-together) |

> ⚠️ **Private repository.** This documents internal infrastructure: jump-host
> and production IPs, EC2 instance IDs, service-account names and usernames. Do
> not make it public, and do not paste its contents anywhere external.

---

## What lives where

| Thing | Where | Committed? |
|---|---|---|
| Shell loaders (`install.sh`, `install.ps1`) | `shellrc/` | yes |
| Shell helpers (`bench`, `alc`, `sli`, `xcp`, `xrsync`, `devhub`) | `kit/` (bash_kit submodule) | yes, in kit |
| Host database and generator | `registry/` (ssh_registry submodule) | yes |
| Host source files (the input to `convert`) | `registry/ssh/shared/` | yes |
| Generated ssh config | `~/.shellrc/` on each machine | no, generated |
| This machine's final ssh config (Include lines only) | `ssh/linux/<label>/`, `ssh/windows/<PC>/` | yes |
| Per-device overrides | `ssh/local/*.config`, `local/local.sh`, `local/local.ps1` | no, git-ignored |
| Machine label | `~/.shellrc-machine` | no, git-ignored |
| Keys | `~/.ssh/` | never |

The three repositories:

```
shellrc         ThanuMahee12/shellrc         installers, docs, machine configs, sync workflow
├── kit/        ThanuMahee12/bash_kit        the shell helpers (bash and PowerShell)
├── registry/   ThanuMahee12/ssh_registry    the host database, its generator and checks
└── release/    ThanuMahee12/release-tools   release tooling (public)
```

**Submodules do not follow a plain `git pull`.** Always use
`git pull --recurse-submodules`, or set `git config submodule.recurse true`. A
fresh clone needs `git submodule update --init`.

---

## New machine

```bash
git clone --recurse-submodules git@github.com:ThanuMahee12/shellrc.git ~/shellrc
~/shellrc/install.sh <machine-label>        # Linux
```

```powershell
git clone --recurse-submodules git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"    # Windows; the label is $env:COMPUTERNAME
```

**Clone to `~/shellrc` exactly.** The loaders and the `~/.ssh/config` include
both assume that path.

The installer is idempotent, so re-run it after any `git pull`. It:

1. writes the machine label to `~/.shellrc-machine` (git-ignored). The label is
   not the hostname: these EC2 boxes rename themselves when their IP changes;
2. initialises the `kit` submodule if it's missing;
3. points `~/.bashrc` at `kit/linux/bashrc`, or `$PROFILE` at
   `kit/windows/Microsoft.PowerShell_profile.ps1`. An old loader that still
   points at the removed `linux/` or `windows/` is migrated in place, with a backup;
4. creates `ssh/<platform>/<label>/config` from an existing machine's file if this
   machine has none. Those files hold Include lines only, so a copy is correct anywhere;
5. points `~/.ssh/config` at this machine's final config.

Then:

```bash
. ~/.bashrc                                  # or . $PROFILE on Windows
cp /path/to/keys/id_ed25519 ~/.ssh/ && chmod 600 ~/.ssh/id_ed25519
~/shellrc/scripts/verify-ssh.sh
```

Commit the new machine's config if it was created:
`git add ssh/<platform>/<label>/config && git commit -m "add machine <label>"`.

**Keys are never in the repo** (`.gitignore` blocks them). Copy them by hand. The
config names a key **path**, never a key. Each machine keeps its own private key
at `~/.ssh/<name>`, and each server's `authorized_keys` must list that machine's
public key. On corporate hosts that list may be centrally managed, so a new
machine's key may need provisioning first. If hosts resolve but authentication
fails, check the key and the `authorized_keys` before the config.

---

## Generated ssh config

The host database lives in the registry. The ssh config is generated from it. The
files are written to `~/.shellrc/`, and `~/.ssh/config` includes one of them.

The generator needs a database. The database is built from the source files:

```bash
cd ~/shellrc/registry
export PYTHONPATH="$PWD/src"                    # PowerShell: $env:PYTHONPATH = "$PWD\src"
python -m ssh_registry.cli convert --db data/hosts.sqlite      # once, or after editing the sources
python -m ssh_registry.cli check --db data/hosts.sqlite        # integrity and foreign keys
```

Then generate. The wrapper checks every host with `ssh -G` before it replaces
anything:

```bash
~/shellrc/registry/scripts/generate_config.sh --db data/hosts.sqlite   # writes ~/.shellrc
```

For another person's logins, call the generator directly. The output goes to `~/.shellrc/<person>/`:

```bash
python -m ssh_registry.cli generate --db data/hosts.sqlite --dir ~/.shellrc --person thanujan
```

It writes four files:

| File | Contents |
|---|---|
| `cw.config` | Company hosts, and the `sudo su -` account blocks for the Alchemy hosts |
| `personal.config` | Your own git hosts (GitHub, GitLab) |
| `shared.config` | The `Host *` defaults |
| `shellrc.config` | Includes the three above, in that order, so the defaults stay last |

**To use the generated config, `~/.ssh/config` must include it:**

```
Include ~/.shellrc/shellrc.config
```

> **Not wired on this machine yet.** `~/.ssh/config` still includes the
> `ssh/<platform>/<label>/config` path, which includes the same hosts from the
> source files. Include both and every host is defined twice. Replace the one
> include with the other, not both. The change is a manual step, so back up
> `~/.ssh/config` first.

---

## Changing the hosts

There are no edit commands yet. The source of truth for changes is the source
files in `registry/ssh/shared/`:

1. Edit the file: `work/` for company hosts, `thanujan/` for personal ones.
2. Rebuild the database: `convert --db data/hosts.sqlite` into a fresh file, then
   copy it over. A changed schema needs a rebuild, not a migration.
3. Check it: `check`, then `list` to see the hosts.
4. Regenerate: `generate_config.sh`.
5. Commit the source file (and the database, if it is committed; see the registry
   README for the current decision).

Add a host to a file under `work/` or `thanujan/`, following the existing blocks.
Each server is a `Host` line with its `HostName`. A `ProxyJump`, `ForwardAgent`,
`User` or `IdentityFile` is a keyword in the same block.

**Logins:** a `User` line in a `work/` file is that host's shared login. A `User`
line in `thanujan/identity.config` is the person's login, and those hosts use it.

**Service accounts:** a `Host <group>_svcP` or `_svcU` block with a
`RemoteCommand sudo su - <account>` line becomes a `sudo` link. The account must
be a service login (`svc_*`). Anything else is refused.

---

## New person

Adding a person is only partly supported:

- `convert` reads the person files from `registry/ssh/shared/thanujan/` only, and
  `generate --person <name>` only works for people already in the database.
- A new person needs a folder `registry/ssh/shared/<name>/` with an
  `identity.config` that has their `User`. The converter then creates the person,
  and their hosts take their login. This needs `cli.source_files` to include the
  new folder, and that isn't done yet.

Until then, do not copy `thanujan/` to a new folder and edit the copy; the file
list in the code doesn't include it.

Ten hosts log in as somebody other than the person, and they stay on their own
logins: `git` (GitHub and GitLab hosts), `ec2-user` (`SF_SANDBOX`, `dev-alchmy`),
`svc_dshare_p` (`sf_bench_svc_dshare_p`), `thanumahee` (`bench-dev-thanush`) and
`bench` (`bench-dev-stag`). A blanket `Host * / User <name>` would break all ten.

### One box needs a different value

Put it in `ssh/local/` on that machine (git-ignored, and included first, so it
wins):

```
# ssh/local/thisbox.config
Host sf_bench
  HostName 10.0.0.99
```

---

## Verify

```bash
~/shellrc/scripts/verify-ssh.sh          # machine checks; exit 0 = clean
~/shellrc/scripts/verify-ssh.sh -q       # failures and the verdict only
~/shellrc/registry/scripts/verify-hosts.sh   # host definitions in registry/ssh/shared/
cd ~/shellrc/registry && python tests/test_equivalence.py   # generated config = source files
```

All of these are read-only, and `ssh -G` resolves settings without opening a
connection, so they are safe offline.

`verify-ssh.sh` checks the machine side: every host resolves on every machine,
machine configs hold no `Host` blocks, every `Include` target exists, there is no
cross-machine drift, `bench`'s IP-rewrite target is a real file, and there are no
shadowed `HostName` values. `verify-hosts.sh` checks the host definitions: names
resolve, every non-DNS alias has a HostName, and the username is declared once.

For the whole repository sweep (secrets, line endings, PowerShell parse), run
`/check-shellrc`.

### When something is wrong

| Symptom | Likely cause |
|---|---|
| `bench` says `not found` for every IP | The helper isn't finding the `Include` chain. Check `_shellrc_host_file` in `kit/linux/bashrc`. |
| `bench sf <ip>` succeeds but the IP doesn't change | The file it rewrote has no `HostName`, or `ssh/local/` shadows it. `verify-ssh.sh` sections 5 and 6 report this. |
| `Could not resolve hostname <alias>` | That host has no `HostName`. `verify-hosts.sh` section 2 reports it. |
| Two machines resolve a host differently | Drift. `verify-ssh.sh` section 2. |
| A host resolves but authentication fails | The key isn't at `~/.ssh/<name>`, or the public key isn't in the server's `authorized_keys`. |
| Every host is defined twice in `ssh -G` | Both the source-file config and `shellrc.config` are included. Keep only one. |
| `generate_config.sh` says a host does not resolve | The database has a bad value. The existing `~/.shellrc` files were left unchanged. |
| `generate` says `no database` or `schema v1` | Rebuild the database with `convert`. The current schema is v2. |
| `scp`/`rsync` hangs or transfers nothing | You targeted a `*_svcP` or `*_svcU` host. Their `RemoteCommand` takes over the transfer. Use your own account and `sudo` on the far side. |
| The shell loads old helpers after an update | Re-run the installer. Then open a new shell. |

---

## Not done yet

- **Edit commands:** no `add`, `update` or `remove` for hosts, logins or persons. Edits go through the source files and `convert`.
- **Change log:** the table exists, but nothing writes to it.
- **Direct logins:** the schema supports them, but `convert` doesn't create any.
- **New people:** the converter reads `thanujan/` only. See [New person](#new-person).
- **Wiring on machines:** `~/.ssh/config` still uses the source-file config. Switching to `~/.shellrc/shellrc.config` is manual.
- **The source files are still the input.** Making the database the only source is a later step.

---

## How it fits together

```
~/.ssh/config                          one include, on each machine
  ├── (today)  ssh/<platform>/<label>/config          Include lines only
  │              ├── ssh/local/*.config                per-device overrides (git-ignored, first)
  │              └── registry/ssh/shared/…             the source files
  └── (target) ~/.shellrc/shellrc.config              generated from the database
                 ├── cw.config
                 ├── personal.config
                 └── shared.config                    Host * defaults (last)
```

**Include order is precedence.** OpenSSH takes the first value it sees for each
keyword. So the per-device overrides come first and the `Host *` defaults last.
Measured on this repo: an override Included first wins, and the same override
Included last does nothing.

**Hosts are defined once.** A server is one row in the database, or one `Host`
block in the source files. A wildcard covers several names: `alchemy` declares
each server as `Host alchmy_ny5p0N alchmy_ny5p0N*` and the service accounts as
`Host alchmy_ny5p*_svcP|U`. The literal names matter for VS Code's Remote Explorer,
which lists only `Host` entries without `*` or `?`.

**A login is a row, not text.** Usernames are stored once in the database. A host
says which login it uses (`default`), which accounts it can switch to (`sudo`,
service only), and, for a person, that person's own login, which wins over the
shared one.

**Machine configs stay Include-only.** A `Host` block in a machine's config is
invisible to the installer and to the helpers. Keep hosts in the source files or
the database, never in a machine config.
