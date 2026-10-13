# Setup

Three situations. Find yours, run the commands, stop.

| I want to… | Go to |
|---|---|
| Use this on a machine I've never set it up on | [New machine](#new-machine) |
| Set it up for a **different person** | [New person](#new-person) |
| Check nothing is broken | [Verify](#verify) |
| Understand *why* it's shaped this way | [How it fits together](#how-it-fits-together) |

---

## New machine

```bash
git clone --recurse-submodules git@github.com:ThanuMahee12/shellrc.git ~/shellrc
~/shellrc/install.sh <machine-label>        # Linux
```

```powershell
git clone --recurse-submodules git@github.com:ThanuMahee12/shellrc.git "$env:USERPROFILE\shellrc"
& "$env:USERPROFILE\shellrc\install.ps1"    # Windows (label = $env:COMPUTERNAME)
```

**Clone to `~/shellrc` exactly.** Both loaders and both `~/.ssh/config` stubs
hard-assume that path.

`--recurse-submodules` also fetches `ssh/registry/` (ssh_registry) and `kit/`
(bash_kit). If you cloned without it, run `git submodule update --init` inside
`~/shellrc`. Submodules don't follow a plain `git pull`, so use
`git pull --recurse-submodules` after updating.

The installer is idempotent — re-run it after any `git pull`. It:

1. writes the machine label to `~/.shellrc-machine` (git-ignored; *not* the
   hostname, because these EC2 boxes rename themselves when their IP changes)
2. creates `ssh/<platform>/<label>/config` if this machine has none, by copying
   any existing machine's — that file is Include lines only, with no machine
   label in any path, so a plain copy is correct anywhere
3. points `~/.bashrc` (or `$PROFILE`) at the repo copy
4. points `~/.ssh/config` at this machine's final config

Then:

```bash
cp /path/to/keys/id_ed25519 ~/.ssh/ && chmod 600 ~/.ssh/id_ed25519
. ~/.bashrc
~/shellrc/scripts/verify-ssh.sh
git add ssh/<platform>/<label>/config && git commit -m "add machine <label>"
```

**Keys are never in the repo** (`.gitignore` blocks them). Copy them by hand:
`id_ed25519`, and only if you still need them, `id_gitlab`, `ivedha.pem`,
`ec2-pair.pem`. Without them the hosts resolve but authentication fails — which
looks like a config problem and isn't.

> The config names a key **path**, never a key. Each machine keeps its *own*
> private key at `~/.ssh/id_ed25519`, and every server's `authorized_keys` lists
> all your machines' public keys. On corporate hosts that list may be centrally
> managed, so a brand-new machine's key can need IT to provision — check before
> assuming a new laptop just works.

---

## New person

The corporate username is the only person-specific value in the whole config.
One command:

```bash
scripts/new-person.sh <name> --user <corporate-login>
scripts/new-person.sh <name> --user <login> --dry-run   # preview first
```

It copies the person layer, sets the username, repoints this machine's person
`Include`, and runs the verifier. Nothing under `ssh/shared/work/` is touched —
it holds no usernames.

Then finish by hand:

1. `ssh/shared/<name>/github.config` and `gitlab.config` still carry the previous
   person's `IdentityFile` paths — change them if theirs differ.
2. Copy their private keys into `~/.ssh/`.
3. `git add ssh/ && git commit`

**Ten hosts deliberately log in as somebody else** and are left alone:

| user | hosts |
|---|---|
| `git` | `github.com`, `gitlab.com`, `githubsf.com`, `githubsf.schonfeld.com`, `github.schonfeld.com` |
| `ec2-user` | `SF_SANDBOX`, `dev-alchmy` |
| `svc_dshare_p` | `sf_bench_svc_dshare_p` |
| `thanumahee` | `bench-dev-thanush` |
| `bench` | `bench-dev-stag` |

This is why a blanket `Host * / User <name>` override does **not** work — it
would silently break all ten. `identity.config` lists the nine corporate hosts
explicitly instead.

> ⚠️ Before handing this repo to anyone, re-read the privacy notice in
> `CLAUDE.md`. It documents jump-host IPs, production IPs, EC2 instance IDs and
> service-account names. Making it multi-person capable is not the same as
> deciding it should be shared.

### One box needs a different value

Don't make a person dir for that. Drop a file in `ssh/local/` (git-ignored, and
included *first*, so it wins):

```
# ssh/local/thisbox.config
Host sf_bench
  HostName 10.0.0.99
```

---

## Registry (generated host config)

`ssh/registry/` (ssh_registry) keeps each server once, in S3 under
`s3://thanudev12/shellrc/ssh_registry/`, and generates your ssh config from it.
It is opt-in for now. The installers don't wire it in yet, so `ssh` keeps using
`ssh/` until they do.

```bash
bin/shellrc config --global --user <your-login> --key ~/.ssh/id_ed25519   # once
bin/shellrc check                       # validate the S3 data
bin/shellrc generate --stdout           # preview ~/.ssh/ssh_registry.config
bin/shellrc generate                    # write it, after checking ssh -G resolves every host
```

Add a new host group with `bin/shellrc host create <module> [file.jsonl]`
(`--dry-run` to validate first). Without a file it creates an empty module.
`generate` refuses to replace the file unless every host resolves.

---

## Verify

```bash
scripts/verify-ssh.sh        # exit 0 = clean; exit N = N checks failed
scripts/verify-ssh.sh -q     # failures and verdict only
```

Read-only — it uses `ssh -G`, which resolves settings without opening a
connection. Safe offline, safe anywhere.

Nine checks: every host resolves on every machine · no host missing a
`HostName` · no cross-machine drift · machine configs hold no `Host` blocks ·
every `Include` target exists · the username is declared exactly once and never
on `Host *` · no duplicated IPs or shadowed blocks · `bench`'s IP-rewrite target
is a file that actually has a `HostName`.

It is tested against injected regressions, not just the happy path. For the
full repo sweep (secrets, line endings, PowerShell parse) run `/check-shellrc`.

### When something is wrong

| Symptom | Cause |
|---|---|
| `bench` prints `not found` for every IP | the helper isn't resolving the `Include` chain — check `_shellrc_host_file` (Bash) / `Get-HostFile` (PowerShell) |
| `bench sf <ip>` reports success, IP doesn't change | it edited a block with no `HostName`, or one that `ssh/local/` shadows. `verify-ssh.sh` check 8 catches this |
| `Could not resolve hostname <alias>` | that host has no `HostName`. Check 2 |
| a host works on one machine, not the other | drift. Check 3 |
| hosts resolve but auth fails | the key isn't at `~/.ssh/<name>` on this box, or its public half isn't in the server's `authorized_keys` |
| `scp`/`rsync` hangs or transfers nothing | you targeted a `*_svcP`/`*_svcU` host. Their `RemoteCommand` hijacks the transfer — use your own account and `sudo mv` on the far side |

---

## How it fits together

```
~/.ssh/config                      one-line stub -> the file below
ssh/<platform>/<machine>/config    FINAL config: Include lines ONLY, no hosts
  ├── ssh/local/*.config           per-device overrides   (git-ignored, WINS)
  ├── ssh/shared/<person>/*.config identity + personal git   (glob: one-line swap)
  └── ssh/shared/work/*.config     every host, username-free (explicit + ordered)
```

**Include order is precedence, and it is load-bearing.** OpenSSH takes the
**first** value it sees for each keyword. Measured on this repo: an override
Included *first* wins; the same override Included *last* does nothing. Hence
`ssh/local` first and `work/global.config` (`Host *`) last.

Missing `Include` targets and globs matching nothing are ignored without error,
which is what makes `ssh/local/` optional.

The person directory is glob-included so switching people is one line. `work/`
is explicit and ordered because `global.config` must come last and a glob would
sort it fifth of eight.

**Add a host** to the matching file under `ssh/shared/work/` — never to a
machine's `config`. Every machine picks it up on its next `git pull`.

**A wildcard defines several hosts at once.** `alchemy.config` declares each
server as `Host alchmy_ny5p0N alchmy_ny5p0N*` (the IP, once) and the service
accounts as `Host alchmy_ny5p*_svcP|U` (the `RemoteCommand`, once). Three
layers, disjoint keywords, so precedence never has to arbitrate.

The literal name on each server block is redundant to OpenSSH — the wildcard
already matches it — but **VS Code Remote Explorer lists only `Host` entries
containing no `*` or `?`**, so a wildcard-only block never appears in the
sidebar on any machine. Keep both names on the line. The service accounts stay
wildcard-only on purpose: they carry `RemoteCommand`, which Remote-SSH cannot
use as a connection target anyway.

Consequence: `grep "^Host "` finds 27 names and misses the 18 service accounts
— enumerate all 27, as `verify-ssh.sh` does, or an audit will under-report
while looking green.
