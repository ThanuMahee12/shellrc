#!/usr/bin/env bash
# =============================================================================
#  shellrc installer (Linux) - points ~/.bashrc at the repo's bashrc so the
#  repo is the single source of truth. Idempotent; safe to re-run.
#
#  Usage:  ./install.sh [machine-label]
#
#  The machine label keys this box's per-machine SSH config. It is stored in
#  ~/.shellrc-machine (not committed) rather than derived from the hostname,
#  because EC2 auto-hostnames change whenever the instance's IP changes.
# =============================================================================
set -euo pipefail

REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
STAMP="$(date +%Y%m%d-%H%M%S)"

# The shell helpers live in the kit submodule. Fetch it on a fresh clone.
if [[ ! -f "$REPO/kit/linux/bashrc" ]]; then
    git -C "$REPO" submodule update --init kit
fi

REPO_BASHRC="$REPO/kit/linux/bashrc"
[[ -f "$REPO_BASHRC" ]] || { echo "Repo bashrc not found at $REPO_BASHRC" >&2; exit 1; }

if [[ "$REPO" != "$HOME/shellrc" ]]; then
    echo "WARNING: repo is at $REPO but the loader assumes ~/shellrc." >&2
    echo "         Clone to ~/shellrc, or edit the loader path by hand." >&2
fi

# --- machine label -----------------------------------------------------------
LABEL_FILE="$HOME/.shellrc-machine"
if [[ $# -ge 1 && -n "$1" ]]; then
    LABEL="$1"
elif [[ -r "$LABEL_FILE" ]]; then
    LABEL="$(head -n1 "$LABEL_FILE" | tr -d '[:space:]')"
else
    DEFAULT="$(hostname -s)"
    read -r -p "Short label for this machine [$DEFAULT]: " LABEL || true
    LABEL="${LABEL:-$DEFAULT}"
fi
LABEL="$(printf '%s' "$LABEL" | tr -cd 'A-Za-z0-9._-')"
[[ -n "$LABEL" ]] || { echo "Empty machine label" >&2; exit 1; }
printf '%s\n' "$LABEL" > "$LABEL_FILE"
echo "Machine label: $LABEL  ($LABEL_FILE)"

# --- per-machine ssh config --------------------------------------------------
PC_DIR="$REPO/ssh/linux/$LABEL"
REPO_SSH="$PC_DIR/config"
if [[ ! -f "$REPO_SSH" ]]; then
    mkdir -p "$PC_DIR"
    # Seed from another machine's final config. That file is Include lines only,
    # and every Include points at ~/shellrc/registry/ssh/shared/... - no machine label in
    # any path - so a plain copy is correct for any box. Only the header comment
    # names the machine, so that is all we rewrite.
    TEMPLATE=""
    for d in "$REPO"/ssh/linux/*/ "$REPO"/ssh/windows/*/; do
        d="${d%/}"
        [[ -f "$d/config" ]] || continue
        [[ "$(basename "$d")" == "$LABEL" ]] && continue
        TEMPLATE="$d/config"
        break
    done
    if [[ -n "$TEMPLATE" ]]; then
        sed "s|^# FINAL SSH CONFIG - machine: .*|# FINAL SSH CONFIG - machine: $LABEL|" \
            "$TEMPLATE" > "$REPO_SSH"
        echo "Seeded final ssh config for '$LABEL' from: $TEMPLATE"
        echo "  Hosts come from registry/ssh/shared/ - nothing else to copy."
        echo "  Commit it:  git add ssh/linux/$LABEL/config"
    else
        printf '# SSH config for %s\n' "$LABEL" > "$REPO_SSH"
        echo "Created empty per-machine ssh config for '$LABEL'."
    fi
fi

# --- ~/.bashrc loader --------------------------------------------------------
BASHRC="$HOME/.bashrc"
BEGIN='# >>> shellrc >>>'
END='# <<< shellrc <<<'

[[ -f "$BASHRC" ]] || touch "$BASHRC"

# A loader written before the kit move still sources the removed linux/bashrc.
# Drop its block so the append below writes the kit version in its place.
if grep -qF "$BEGIN" "$BASHRC" && ! grep -qF 'shellrc/kit/linux/bashrc' "$BASHRC"; then
    cp "$BASHRC" "$BASHRC.bak-$STAMP"
    awk -v b="$BEGIN" -v e="$END" '$0 == b { skip = 1 } !skip { print } $0 == e { skip = 0 }' "$BASHRC.bak-$STAMP" > "$BASHRC"
    echo "Migrated the shellrc loader in $BASHRC to kit/ (backup: $BASHRC.bak-$STAMP)"
fi

if ! grep -qF "$BEGIN" "$BASHRC"; then
    cp "$BASHRC" "$BASHRC.bak-$STAMP"
    echo "Backed up existing bashrc -> $BASHRC.bak-$STAMP"

    # Retire the old root-owned ~/.bash_aliases_custom block. It defines the
    # same helpers and cannot be edited without sudo, so the repo copy must be
    # the only one that loads. Commenting is reversible; the file is untouched.
    if grep -q '^if \[ -f ~/\.bash_aliases_custom \]; then$' "$BASHRC"; then
        sed -i '/^if \[ -f ~\/\.bash_aliases_custom \]; then$/,/^fi$/ s/^/#shellrc-retired# /' "$BASHRC"
        echo "Retired the old ~/.bash_aliases_custom block in ~/.bashrc"
    fi

    cat >> "$BASHRC" <<LOADER

$BEGIN
#  Real helpers live in the git repo (single source of truth).
#  Repo: https://github.com/ThanuMahee12/shellrc
shellrc="\$HOME/shellrc/kit/linux/bashrc"
if [ -f "\$shellrc" ]; then
    . "\$shellrc"
else
    echo "shellrc bashrc not found at \$shellrc" >&2
fi
unset shellrc
$END
LOADER
    echo "Installed shellrc loader -> $BASHRC"
else
    echo "Loader already present in $BASHRC (no change)"
fi

# --- ~/.ssh/config Include stub ---------------------------------------------
SSH_DIR="$HOME/.ssh"
SSH_FILE="$SSH_DIR/config"
mkdir -p "$SSH_DIR"
chmod 700 "$SSH_DIR"

STUB="# =============================================================================
#  Managed by shellrc (git).  Real config lives in the repo (per-machine):
#      ~/shellrc/ssh/linux/$LABEL/config
#  Edit the REPO file, not this one. This just includes it.
# =============================================================================
Include ~/shellrc/ssh/linux/$LABEL/config"

if [[ -f "$SSH_FILE" ]] && ! grep -q 'shellrc/ssh/linux/' "$SSH_FILE"; then
    cp "$SSH_FILE" "$SSH_FILE.bak-$STAMP"
    echo "Backed up existing ssh config -> $SSH_FILE.bak-$STAMP"
fi
printf '%s\n' "$STUB" > "$SSH_FILE"
chmod 600 "$SSH_FILE"
echo "Wired ~/.ssh/config -> repo (per-machine: $LABEL)"

echo
echo "Done. Reload with:  . ~/.bashrc"
