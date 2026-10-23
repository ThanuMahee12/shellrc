---
name: check-shellrc
description: Run the full pre-commit health check on this dotfiles repo — PowerShell profile validation, per-machine SSH config audit, helper-to-host cross-reference, line endings against .gitattributes, and a secret-leak scan of the working tree and full git history. Use before committing or pushing any change here, after a git pull that touched the profile or an ssh config, when a helper suddenly stops resolving a host, or whenever asked to "check the repo".
allowed-tools: Bash, Read, Grep, Glob, Agent
user-invocable: true
argument-hint: "[--quick | --full]  (default: --full)"
---

# Checking shellrc

The full check on this repo. `--quick` runs steps 1–3 only (syntax, secrets,
line endings); `--full` — the default — runs everything.

This repo has no test suite, so these checks *are* the test suite. A broken
profile takes out every helper on the machine at once, and a broken SSH config
is only discovered when a connection fails, so run this before pushing.

## Order matters

Run steps 1–3 first. They are fast and catch the failures that make everything
else moot. Do not skip ahead to the interesting audits.

## 1. Secret hygiene — the one non-negotiable step

This repo is private and documents internal infrastructure, but private keys
must never enter it regardless.

```bash
# Anything key-shaped ever added, in ANY commit
git log --all --diff-filter=A --name-only --pretty=format: | sort -u \
  | grep -Ei '\.pem$|\.key$|\.ppk$|^id_|/id_|known_hosts|\.env$|secret|credential'

# Key material or password literals in tracked content
git grep -nEi 'BEGIN (RSA|OPENSSH|EC|DSA) PRIVATE KEY|password\s*=|secret\s*=|api[_-]?key\s*='

# The named per-device keys must all report IGNORED
for f in id_ed25519 id_gitlab ivedha.pem ec2-pair.pem known_hosts \
         local/local.ps1 local/local.sh .credentials; do
  printf '%-22s %s\n' "$f" "$(git check-ignore -q "$f" && echo IGNORED || echo 'NOT IGNORED')"
done
```

A hit in the first two commands is a **stop-everything** finding: report it
immediately and do not proceed to cosmetic checks. Note that history is shared,
so a leak needs more than a follow-up commit to remove.

## 2. Line endings

`.gitattributes` pins `*.ps1` to CRLF and `ssh/**/config`, `ssh/**/*.config`
(the shared host files), `*.sh`, `kit/linux/bashrc` to LF. Mixed endings break the profile on Windows and `Include` on both.

```bash
for f in $(git ls-files); do
  case "$f" in
    *.ps1) want=CRLF ;;
    ssh/*/*/config|ssh/shared/*/*.config|*.sh|kit/linux/bashrc) want=LF ;;
    *) continue ;;
  esac
  crlf=$(cat -A "$f" | grep -c '\^M\$'); total=$(wc -l < "$f")
  got=LF; [ "$crlf" -gt 0 ] && got=MIXED; [ "$crlf" = "$total" ] && got=CRLF
  [ "$got" = "$want" ] || echo "MISMATCH $f: want $want got $got"
done
```

Never hand-fix line endings — correct `.gitattributes` and renormalise instead.

## 3. PowerShell profile

Dispatch the `ps1-validator` agent. It runs the real parser where PowerShell
exists and a static equivalent (brace balance, `param()` trailing commas,
function inventory) where it does not — which is the usual case, since most work
here happens from a Linux box.

Do not hand-roll this check; the agent already encodes the traps.

## 4. SSH configs

```bash
scripts/verify-ssh.sh
```

Run this before anything else in this step — it is the mechanical audit and it
is read-only. Report its verdict verbatim, then dispatch the
`ssh-config-auditor` agent for the judgement it cannot make (does an IP look
wrong, is a host obsolete, does a comment still tell the truth).

The old wording said to dispatch the agent for the mechanical checks. It proves every `Host` parses and
resolves via `ssh -G`, finds duplicate blocks and prefix collisions, verifies
the fragile `bench` IP regex against the real file, and flags `RemoteCommand`
hosts that will break `scp`/`rsync`.

Steps 3 and 4 are independent — dispatch both in one message so they run
concurrently.

## 5. Cross-reference and drift

- Every host a helper references must exist in that machine's config. The
  `ssh-config-auditor` covers this; confirm it reported on it.
- If `kit/linux/bashrc` exists, dispatch `dotfiles-porter` to diff the two helper
  sets. Drift between them is expected over time and worth surfacing early.

## 6. Repo state

```bash
git status --short --branch
git log --oneline -3
```

Report whether the tree is clean and whether it is ahead of or behind
`origin/main`. Being behind matters: the workflow here is pull-first, because
`bench <alias> <ip>` rewrites a tracked file and will conflict otherwise.

## Reporting

Open with a table of checks and their verdicts, then findings ranked by
severity — runtime-breaking first, then inconsistencies, then cosmetic. Give
`file:line` for each. Close with an explicit statement of what could **not** be
verified in this environment (most often the authoritative PowerShell parse).

State plainly that checks passed only where you have the output to show it. An
unverified check reported as a pass is worse than no check.
