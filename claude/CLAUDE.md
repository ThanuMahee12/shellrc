# Shared Claude instructions — bench-dev

Machine-wide rules for every user on this box. Single real file in `/opt/shellrc/claude/`;
each user imports it from `~/.claude/CLAUDE.md` via `@~/shellrc/claude/CLAUDE.md`, which
resolves through the existing `~/shellrc -> /opt/shellrc` symlink.

Edit here, then `sudo git -C /opt/shellrc pull` on other machines. Do not hand-edit the
per-user copies — they are import stubs.


## Git commits

**Never add `Co-Authored-By` or any other attribution trailer to commit messages
or pull request descriptions.** No "Generated with", no co-author lines. Write the
message and stop.

## SSH and authentication: `shellrc` is the starting point

Everything about SSH hosts, remote access and shell helpers on this machine comes
from the **`shellrc`** repo. Go there first for anything auth- or host-related —
do not hand-edit the files it manages.

- **Repo:** `/opt/shellrc` — `github.com/ThanuMahee12/shellrc`
- **PRIVATE.** It documents jump-host IPs, production IPs, EC2 instance IDs and
  service-account names. Never paste its contents into a public service, and never
  make the repo public.
- Every user on this box has `~/shellrc -> /opt/shellrc`. Machine label: `bench-dev`.

### Where to edit

| Want to change | Edit |
|---|---|
| A work host / IP | `ssh/shared/work/*.config` |
| Personal git identity | `ssh/shared/thanujan/*.config` |
| This box only | `ssh/local/*.config` (git-ignored) |
| Shell helpers | `linux/bashrc` |

**Never edit `~/.ssh/config`** — for every user it is an Include-only stub pointing at
`~/shellrc/ssh/linux/bench-dev/config`. A host block placed there is invisible to the
repo's helpers and installers.

### Mechanics

- Helpers (`bench`, `alc`, `sli`, `xcp`, `xrsync`, `devhub`) load for all users via
  `/etc/profile.d/shellrc.sh`, which sources `/opt/shellrc/linux/bashrc`.
- Update with `sudo git -C /opt/shellrc pull`. The tree is root-owned and files must
  stay non-group-writable, or OpenSSH rejects the ssh configs outright.
- `scripts/verify-ssh.sh` is the authority on the ssh config — read-only, exits with the
  failure count. Run it before committing; extend it rather than checking by hand.

### Keys are the exception to "global"

Private keys are **not** in the repo and cannot be shared from a common path: OpenSSH
refuses any key readable by group or others, so each user needs their own copy in
`~/.ssh/` at mode 600. Config is global; credentials are per-user. Keep it that way —
copying a key to another account grants that account real access, not just visibility.

Full repo guide: `/opt/shellrc/CLAUDE.md`

## Where work output goes: `/mnt/s3-thanudev12`, dated UTC

`/mnt/s3-*` are **real S3 mounts**, mounted by `mount-s3` from `/etc/rc.d/rc.local`:

| Mount | Bucket | Region | Flags |
|---|---|---|---|
| `/mnt/s3-thanudev12` | `thanudev12` | `us-east-2` | `--allow-delete --allow-overwrite` |
| `/mnt/s3-thanumahee12` | `thanujantest12` | `us-east-1` | `--allow-delete --allow-overwrite` |

Full Unix behaviour once mounted: `ls`, `find`, `rm`, `cp`, `mv`, overwrite all work.

**Check the mount before writing.** `mount | grep /mnt` empty means the mountpoint is a
bare local dir on `/` — writes land on the root disk, are *not* in S3, and get shadowed
(hidden, still consuming disk) when the mount is restored. Remount with the `rc.local`
lines. This has actually happened: both mounts were found down on 2026-09-18.

### Path convention

```
/mnt/s3-thanudev12/
  output/
    data_alchemy/analysis/  YYYY/MM/DD/<dataset>/YYYYMMDD/  <- analysis reports
    logs/                   YYYY/MM/DD/<dataset>/            <- pipeline logs
    reports/                YYYY/MM/DD/<dataset>/            <- summary reports
  assets/                   YYYY/MM/DD/<dataset>/            <- reference data
  archive/                  YYYY/MM/DD/<dataset>/            <- archived files
```

- `YYYY/MM/DD` = today's **UTC** date, computed at runtime — never hardcoded
- `<dataset>` = dataset name, e.g. `visible_alpha`, `apptopia`, `bbocax`
- Always `os.makedirs(..., exist_ok=True)` — folders on demand, no pre-creation, no cron

```python
from datetime import datetime, timezone
today = datetime.now(timezone.utc)
out_dir = f"/mnt/s3-thanudev12/output/{today:%Y/%m/%d}/<dataset>/"
os.makedirs(out_dir, exist_ok=True)
```

**Do not leave deliverables in `/tmp`.** It is world-readable, gets cleared, and is
shared with other users' session scratchpads. Use scratch for intermediates only; the
final artifact lands in the dated tree before the session ends.

**Never move or delete git-tracked files out of a worktree to "tidy up"** — check
`git ls-files --error-unmatch` first. Scratchpad worktrees under `/tmp/claude-*` belong
to other users' sessions; leave them alone.

## Session history is captured automatically — do not rebuild it

Every session is already pushed to Firestore by AgentProbe. **Do not write hooks,
export scripts or manual session notes for this.**

- `SessionEnd` hook `/usr/local/bin/agentprobe push --quiet` is installed in
  `~/.claude/settings.json` for **root, thanumahee, bench, ec2-user**.
- Firestore project `agentcontext-sessions`, dated already:
  `projects/{project}/days/{YYYYMMDD}/sessions/{id}` + `parts/` transcript chunks.
- **Links are extracted for you** — every URL pasted into a chat is classified
  (ClickUp ticket, Google Sheet, Slack thread, GitHub/GitLab), deduplicated across
  sessions and tokenized for search, into the flat `context/` collection. Nothing to
  record by hand.
- Dashboard: https://agentcontext-sessions.web.app · repo `/opt/agentprobe` ·
  config `/etc/agentcontext/config.json`.
- Deterministic by design: **no LLM in the capture path.** Keep it that way.

Full detail, including the two blockers still outstanding, is in the `agentprobe-agentcontext`
memory entry.

**Superseded:** session notes are no longer written to
`/home/thanumahee/AgentContext/docs/sessions/claude/l-YYYY-MM-DD.md`. All 119 were
migrated into Firestore `notes/` on 2026-09-15 and deleted. Do not recreate that file.

## Ideas and brainstorms: write markdown, publish to Firestore

Ideas, brainstorms, discussions and command notes are **not** chat-only and **not**
files in `/mnt` or `/tmp`. They are markdown in AgentContext's `content/` tree, pushed
to Firestore by AgentProbe and rendered by the dashboard.

`agentprobe publish-docs <content-dir>` maps folder to dashboard section:

| Write it in | Appears as | Use for |
|---|---|---|
| `content/ideas/` | **discussions** | ideas, brainstorms, open questions, design debate |
| `content/brainstorm/` | brainstorms | longer exploratory pieces |
| `content/tech-commands/` | notes | command recipes, one-liners, how-tos |
| `content/kt/` | kt | knowledge transfer |

**Start the body with `## Discussion`.** `publish_docs.py` regexes `##`/`###` headings
into a `headings` array that the dashboard uses for navigation, so the first heading is
what the entry is filed under.

**Frontmatter values are JSON**, not YAML scalars — that is deliberate, so punctuation
in a title cannot break the parse:

```markdown
---
title: "Parallelism ceiling on the SQLite probe"
description: "Why poll+diff stalls at 4 workers"
date: "2026-09-18"
status: "open"
tags: ["agentprobe", "performance"]
---

## Discussion

...
```

Recognized keys: `title`, `description`, `date`, `status`, `url`, `gist`, `notion`,
`project`, `tags`. Anything else is kept but unused.

- Publish: `agentprobe publish-docs <content-dir>` — `--dry-run` reports counts and
  writes nothing. Always dry-run first.
- Firestore collection is **`docs`** — deliberately not `content`, because `context`
  already exists for extracted links and two collections one letter apart is a trap.
- **Deleting a file locally deletes it from the site** on the next publish; the command
  reconciles and removes stale documents. Do not rely on Firestore as the only copy.
- The bundled markdown in the site is the offline fallback, so publishing changes
  content **without a deploy**.

**Not yet set up:** the `content/` directory does not exist. AgentContext currently has
`brainstorms/` and `discussions/` at repo root (JSON, Jan 2026) and `docs/*` for mkdocs,
neither of which `publish-docs` reads. Create `content/{ideas,brainstorm,tech-commands,kt}/`
before the first publish.
