#!/usr/bin/env bash
# =============================================================================
#  Verify the shared SSH config. Read-only: uses `ssh -G`, which resolves a
#  host's settings WITHOUT opening a connection. Safe to run anywhere, offline.
#
#  Usage:  scripts/verify-ssh.sh [-q]
#          -q   only print failures and the final verdict
#
#  Exit 0 = every check passed. Non-zero = the number of failed checks.
#
#  This script is the single source of truth for "is the ssh config sound".
#  The ssh-config-auditor agent and /check-shellrc both call it; don't
#  reimplement these checks by hand.
# =============================================================================
set -uo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO"

QUIET=0
[[ "${1:-}" == "-q" ]] && QUIET=1

RED=$'\033[0;31m'; GRN=$'\033[0;32m'; YEL=$'\033[1;33m'; GRY=$'\033[0;90m'; NC=$'\033[0m'
FAILED=0
say()  { [[ $QUIET -eq 1 ]] || printf '%s\n' "$*"; }
ok()   { [[ $QUIET -eq 1 ]] || printf '  %s✓%s %s\n' "$GRN" "$NC" "$*"; }
bad()  { printf '  %sx%s %s\n' "$RED" "$NC" "$*"; FAILED=$((FAILED+1)); }
note() { [[ $QUIET -eq 1 ]] || printf '  %s·%s %s\n' "$GRY" "$NC" "$*"; }

# --- the host list -----------------------------------------------------------
# Wildcard-only hosts do NOT appear in a `^Host ` grep. alchemy.config names
# each server both literally and as a wildcard (`Host alchmy_ny5p0N
# alchmy_ny5p0N*`), so the grep finds those 10 - but the service accounts stay
# wildcard-only (`Host alchmy_ny5p*_svcP|U`), so a grep alone finds 30 names and
# silently skips 20. All 30 alchemy names are enumerated below regardless: the
# literals are deduped by `sort -u`, and enumerating them means dropping a
# literal name cannot quietly shrink this sweep.
all_hosts() {
    grep -hE '^Host ' registry/ssh/shared/*/*.config 2>/dev/null \
        | awk '{for (i=2; i<=NF; i++) print $i}' | grep -v '[*]'
    local n
    for n in 01 02 03 04 05 06 07 08 09 10; do
        printf 'alchmy_ny5p%s\nalchmy_ny5p%s_svcP\nalchmy_ny5p%s_svcU\n' "$n" "$n" "$n"
    done
}
machine_configs() { ls ssh/linux/*/config ssh/windows/*/config 2>/dev/null; }

# The files a given machine actually consults, in Include order. Mirrors
# _shellrc_ssh_include_files in kit/linux/bashrc.
include_files() {
    local pat f
    while read -r pat; do
        pat="${pat/#\~/$HOME}"
        for f in $pat; do [[ -f "$f" ]] && printf '%s\n' "$f"; done
    done < <(awk 'tolower($1)=="include"{print $2}' "$1")
}

HOSTS="$(all_hosts | sort -u)"
NHOSTS=$(printf '%s\n' "$HOSTS" | grep -c .)
CONFIGS="$(machine_configs)"
NCONF=$(printf '%s\n' "$CONFIGS" | grep -c .)

say "${YEL}shellrc ssh verification${NC}  ($NHOSTS hosts x $NCONF machines)"
say ""

# --- 1. every host resolves through every machine's final config -------------
say "1. resolution (ssh -G, no connection opened)"
for m in $CONFIGS; do
    miss=""
    for h in $HOSTS; do
        ssh -F "$m" -G "$h" >/dev/null 2>&1 || miss="$miss $h"
    done
    if [[ -n "$miss" ]]; then bad "$m fails to parse:$miss"; else ok "$m — all $NHOSTS resolve"; fi
done

# --- 2. hosts with no HostName resolve to their own name (usually a typo) ----
say ""
say "2. hosts with no HostName (would try to DNS-resolve their alias)"
FIRST_CONF="$(printf '%s\n' "$CONFIGS" | head -n1)"
nohn=""
for h in $HOSTS; do
    hn=$(ssh -F "$FIRST_CONF" -G "$h" 2>/dev/null | awk '/^hostname /{print $2}')
    # a real DNS name equal to the alias is fine (github.com, gitlab.com)
    if [[ "$hn" == "$h" && "$h" != *.* ]]; then nohn="$nohn $h"; fi
done
if [[ -n "$nohn" ]]; then bad "no HostName:$nohn"; else ok "every non-DNS alias has a HostName"; fi

# --- 3. cross-machine drift --------------------------------------------------
say ""
say "3. cross-machine drift (the whole point of registry/ssh/shared)"
if [[ $NCONF -lt 2 ]]; then
    note "only $NCONF machine config present — nothing to compare"
else
    A="$(printf '%s\n' "$CONFIGS" | sed -n 1p)"
    # If the machines deliberately point at DIFFERENT person directories, their
    # usernames are supposed to differ - that is the multi-person feature, not
    # drift. Compare everything except `user` in that case, and say so.
    people="$(for m in $CONFIGS; do
                  sed -nE 's#^Include .*registry/ssh/shared/([^/]+)/\*\.config#\1#p' "$m"
              done | sort -u | grep -v '^$')"
    npeople=$(printf '%s\n' "$people" | grep -c .)
    FILTER='cat'
    if [[ $npeople -gt 1 ]]; then
        FILTER="grep -v ^user "
        note "machines point at $npeople person dirs (${people//$'\n'/, }) — 'user' excluded from drift"
    fi
    drift=""
    for m in $CONFIGS; do
        [[ "$m" == "$A" ]] && continue
        for h in $HOSTS; do
            diff -q <(ssh -F "$A" -G "$h" 2>/dev/null | $FILTER | sort) \
                    <(ssh -F "$m" -G "$h" 2>/dev/null | $FILTER | sort) >/dev/null || drift="$drift $h"
        done
    done
    if [[ -n "$drift" ]]; then
        uniq_drift="$(printf '%s\n' "$drift" | tr ' ' '\n' | grep . | sort -u | tr '\n' ' ')"
        bad "differ between machines: $uniq_drift"
    else ok "all $NCONF machines resolve all $NHOSTS identically"; fi
fi

# --- 4. machine configs must hold Include lines only ------------------------
say ""
say "4. machine configs are Include-only"
for m in $CONFIGS; do
    n=$(grep -c '^Host ' "$m" 2>/dev/null || true)
    if [[ "${n:-0}" -ne 0 ]]; then bad "$m has $n Host block(s) — they belong in registry/ssh/shared/"
    else ok "$(basename "$(dirname "$m")") — 0 Host blocks"; fi
done

# --- 5. every Include target actually exists --------------------------------
say ""
say "5. Include targets resolve"
for m in $CONFIGS; do
    missing=""
    while read -r pat; do
        pat="${pat/#\~/$HOME}"
        found=0
        for f in $pat; do [[ -f "$f" ]] && found=1; done
        # ssh/local is intentionally optional
        [[ $found -eq 0 && "$pat" != *"/ssh/local/"* ]] && missing="$missing $pat"
    done < <(awk 'tolower($1)=="include"{print $2}' "$m")
    note "$(basename "$(dirname "$m")") includes $(include_files "$m" | wc -l) file(s)"
    if [[ -n "$missing" ]]; then bad "$m includes nothing for:$missing"; else ok "$(basename "$(dirname "$m")") — all Includes present"; fi
done

# --- 6. the person layer: username declared exactly once --------------------
say ""
say "6. person layer"
pu=$(grep -rhE '^[[:space:]]*User ' registry/ssh/shared/*/identity.config 2>/dev/null | awk '{print $2}' | sort -u)
if [[ -z "$pu" ]]; then
    bad "no registry/ssh/shared/*/identity.config defines a User"
else
    for u in $pu; do
        n=$(grep -rl "User $u" registry/ssh/shared/ 2>/dev/null | wc -l)
        if [[ "$n" -ne 1 ]]; then bad "'$u' appears in $n files under registry/ssh/shared/ — must be only <person>/identity.config"
        else ok "'$u' declared exactly once ($(grep -rl "User $u" registry/ssh/shared/))"; fi
    done
fi
# a blanket User on Host * would break the git / ec2-user / service-account hosts
leak=$(awk '/^Host \*/{f=1;next} /^Host /{f=0} f && /^[[:space:]]*User /{print FILENAME": "$0}' registry/ssh/shared/*/*.config 2>/dev/null || true)
if [[ -n "$leak" ]]; then bad "User set on 'Host *' — breaks every host that logs in as someone else: $leak"
else ok "no 'User' on a 'Host *' block"; fi

# --- 7. each alchemy IP declared exactly once ------------------------------
say ""
say "7. no duplicated IPs (the drift this layout exists to prevent)"
dupip=$(grep -hE '^[[:space:]]*HostName ' registry/ssh/shared/work/alchemy.config 2>/dev/null | awk '{print $2}' | sort | uniq -d)
if [[ -n "$dupip" ]]; then bad "alchemy IP declared more than once: ${dupip//$'\n'/ }"
else ok "alchemy: $(grep -cE '^[[:space:]]*HostName ' registry/ssh/shared/work/alchemy.config) HostName lines, all distinct"; fi
# A host appearing in SEVERAL files is by design: <person>/identity.config
# names 9 hosts to set User, while work/*.config gives them their HostName.
# Disjoint keywords, so nothing is shadowed. What IS a bug:
#   a) the same Host pattern twice in ONE file  -> the second block is dead
#   b) two shared files both setting HostName   -> the later one is dead
for f in registry/ssh/shared/*/*.config; do
    d=$(grep -hE '^Host ' "$f" | awk '{for(i=2;i<=NF;i++)print $i}' | sort | uniq -d)
    [[ -n "$d" ]] && bad "${f#registry/ssh/shared/} defines the same pattern twice: ${d//$'\n'/ }"
done
shadow=0
for m in $CONFIGS; do
    # only files this machine includes; a second person dir is an ALTERNATIVE,
    # not a simultaneous include, so it must not count as a duplicate here
    dup2=$(for f in $(include_files "$m"); do
               case "$f" in */ssh/local/*) continue ;; esac   # local overrides are meant to shadow
               awk '$1=="Host"{c=NF; for(i=2;i<=NF;i++) h[i]=$i; next}
                    tolower($1)=="hostname"{for(i=2;i<=c;i++) print h[i]; c=0}' "$f"
           done | sort | uniq -d)
    if [[ -n "$dup2" ]]; then
        bad "$(basename "$(dirname "$m")"): HostName declared in two included files (later is dead): ${dup2//$'\n'/ }"
        shadow=1
    fi
done
[[ $shadow -eq 0 ]] && ok "no shadowed Host blocks (multi-file hosts set disjoint keywords)"

# --- 8. the bench IP-rewrite target ----------------------------------------
say ""
say "8. bench IP rewrite resolves to a file that actually has a HostName"
if [[ -r kit/linux/bashrc ]]; then
    # shellcheck disable=SC1091
    out=$(bash -c '. kit/linux/bashrc >/dev/null 2>&1
        for h in sf_bench bench-dev-thanush bench-dev-stag; do
            f="$(_shellrc_host_file "$h" 2>/dev/null || echo UNRESOLVED)"
            echo "$h|$f"
        done' 2>/dev/null)
    while IFS='|' read -r h f; do
        [[ -z "$h" ]] && continue
        if [[ "$f" == UNRESOLVED || ! -f "$f" ]]; then bad "$h -> UNRESOLVED"
        elif ! awk -v hh="$h" '$1=="Host"{i=0;for(j=2;j<=NF;j++)if($j==hh)i=1;next} i&&tolower($1)=="hostname"{ok=1;exit} END{exit !ok}' "$f"; then
            bad "$h -> ${f#"$REPO/"} but that block has no HostName — the rewrite would silently no-op"
        else ok "$h -> ${f#"$REPO/"}"; fi
    done <<< "$out"
else
    note "kit/linux/bashrc not present — skipped"
fi

# --- 9. informational -------------------------------------------------------
say ""
say "9. notes"
rc=$(grep -lE '^[[:space:]]*RemoteCommand' registry/ssh/shared/*/*.config 2>/dev/null | tr '\n' ' ')
[[ -n "$rc" ]] && note "RemoteCommand hosts (NOT valid scp/rsync targets) in: $rc"
note "ssh/local overrides present: $(ls ssh/local/*.config 2>/dev/null | wc -l)"

# --- verdict ----------------------------------------------------------------
say ""
if [[ $FAILED -eq 0 ]]; then
    printf '%sPASS%s  %s hosts x %s machines, all checks clean\n' "$GRN" "$NC" "$NHOSTS" "$NCONF"
else
    printf '%sFAIL%s  %s check(s) failed\n' "$RED" "$NC" "$FAILED"
fi
exit $FAILED
