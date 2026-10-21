#!/usr/bin/env bash
# =============================================================================
#  Set this repo up for a different person.
#
#  The corporate username is the ONLY person-specific value in the ssh config
#  (every IdentityFile is a machine-agnostic ~/.ssh/<name> path, so each device
#  keeps its own key there). This copies the person layer, sets that username,
#  and repoints this machine's final config at the new directory.
#
#  Usage:
#    scripts/new-person.sh <name> --user <corporate-login> [options]
#
#    --user <login>    the SSH username for the Schonfeld hosts   (required)
#    --from <name>     person dir to copy from       (default: first existing)
#    --machine <path>  machine config to repoint     (default: this machine's)
#    --dry-run         print what would change, touch nothing
#    --force           overwrite an existing person directory
#
#  Example:
#    scripts/new-person.sh asmith --user asmith.jones
#
#  Nothing under registry/ssh/shared/work/ is touched - it holds no usernames.
# =============================================================================
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO"
RED=$'\033[0;31m'; GRN=$'\033[0;32m'; YEL=$'\033[1;33m'; GRY=$'\033[0;90m'; NC=$'\033[0m'
die() { printf '%serror:%s %s\n' "$RED" "$NC" "$*" >&2; exit 1; }

NAME=""; USERLOGIN=""; FROM=""; MACHINE=""; DRY=0; FORCE=0
while [[ $# -gt 0 ]]; do
    case "$1" in
        --user)    USERLOGIN="${2:-}"; shift 2 ;;
        --from)    FROM="${2:-}";      shift 2 ;;
        --machine) MACHINE="${2:-}";   shift 2 ;;
        --dry-run) DRY=1;  shift ;;
        --force)   FORCE=1; shift ;;
        -h|--help) sed -n '2,25p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'; exit 0 ;;
        -*)        die "unknown option: $1" ;;
        *)         [[ -z "$NAME" ]] && NAME="$1" || die "unexpected argument: $1"; shift ;;
    esac
done

[[ -n "$NAME" ]]      || die "need a person name.  try: --help"
[[ -n "$USERLOGIN" ]] || die "need --user <corporate-login> (the SSH username)"
[[ "$NAME"      =~ ^[A-Za-z0-9._-]+$ ]] || die "person name has odd characters: $NAME"
[[ "$USERLOGIN" =~ ^[A-Za-z0-9._-]+$ ]] || die "username has odd characters: $USERLOGIN"
[[ "$NAME" != work && "$NAME" != local ]] || die "'$NAME' is reserved (registry/ssh/shared/work, ssh/local)"

# --- source person dir -------------------------------------------------------
if [[ -z "$FROM" ]]; then
    FROM="$(find registry/ssh/shared -mindepth 1 -maxdepth 1 -type d ! -name work -printf '%f\n' 2>/dev/null | sort | head -n1)"
    [[ -n "$FROM" ]] || die "no existing person directory to copy from; pass --from"
fi
SRC="registry/ssh/shared/$FROM"; DST="registry/ssh/shared/$NAME"
[[ -d "$SRC" ]] || die "source person dir not found: $SRC"
[[ -f "$SRC/identity.config" ]] || die "$SRC has no identity.config to copy"
if [[ -d "$DST" && $FORCE -eq 0 ]]; then die "$DST already exists (use --force to overwrite)"; fi

# --- machine config to repoint ----------------------------------------------
if [[ -z "$MACHINE" ]]; then
    if [[ -r "$HOME/.shellrc-machine" ]]; then
        label="$(head -n1 "$HOME/.shellrc-machine" | tr -d '[:space:]')"
        MACHINE="ssh/linux/$label/config"
    else
        MACHINE="$(ls ssh/linux/*/config 2>/dev/null | head -n1 || true)"
    fi
fi
[[ -f "$MACHINE" ]] || die "machine config not found: ${MACHINE:-<none>}  (pass --machine)"
grep -qE '^Include .*registry/ssh/shared/[^/]+/\*\.config' "$MACHINE" \
    || die "$MACHINE has no 'Include .../registry/ssh/shared/<person>/*.config' line to repoint"

printf '%splan%s\n' "$YEL" "$NC"
printf '  copy      %s  ->  %s\n' "$SRC" "$DST"
printf '  set       User %s   (was: %s)\n' "$USERLOGIN" "$(awk '/^[[:space:]]*User /{print $2; exit}' "$SRC/identity.config")"
printf '  repoint   %s  ->  registry/ssh/shared/%s/*.config\n' "$MACHINE" "$NAME"
printf '  untouched registry/ssh/shared/work/  (holds no usernames)\n'
if [[ $DRY -eq 1 ]]; then printf '\n%sdry run - nothing changed%s\n' "$GRY" "$NC"; exit 0; fi
printf '\n'

# --- do it -------------------------------------------------------------------
rm -rf "$DST"
cp -r "$SRC" "$DST"
# rewrite the single User line in identity.config
tmp="$(mktemp)"
awk -v u="$USERLOGIN" '
    /^[[:space:]]*User /  { sub(/User[[:space:]]+.*/, "User " u); print; next }
    { print }
' "$DST/identity.config" > "$tmp" && cat "$tmp" > "$DST/identity.config" && rm -f "$tmp"
# rewrite the person Include line in the machine config
tmp="$(mktemp)"
sed -E "s#^(Include .*registry/ssh/shared/)[^/]+(/\*\.config)#\1$NAME\2#" "$MACHINE" > "$tmp" \
    && cat "$tmp" > "$MACHINE" && rm -f "$tmp"

printf '%sdone%s\n' "$GRN" "$NC"
printf '  %s\n' "$(grep -E '^[[:space:]]*User ' "$DST/identity.config")"
printf '  %s\n' "$(grep -E '^Include .*registry/ssh/shared/[^/]+/\*\.config' "$MACHINE")"
printf '\n%sstill to do by hand:%s\n' "$YEL" "$NC"
printf '  1. %s/github.config and gitlab.config still carry the previous\n' "$DST"
printf '     person'"'"'s IdentityFile paths - change them if theirs differ.\n'
printf '  2. copy their private keys into ~/.ssh/ (git-ignored, never committed).\n'
printf '  3. review, then commit:  git add ssh/ && git commit\n'
printf '\n'
exec "$REPO/scripts/verify-ssh.sh"
