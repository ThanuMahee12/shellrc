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

REPO_BASHRC="$REPO/linux/bashrc"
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
    # Seed from another machine's directory. Copy the whole tree, not just the
    # index file: the real Host blocks live in conf.d/*.config, and an index
    # whose Include target does not exist resolves to zero hosts.
    TEMPLATE_DIR=""
    for d in "$REPO"/ssh/linux/*/; do
        d="${d%/}"
        [[ -f "$d/config" ]] || continue
        [[ "$(basename "$d")" == "$LABEL" ]] && continue
        TEMPLATE_DIR="$d"
        break
    done
    if [[ -n "$TEMPLATE_DIR" ]]; then
        SRC_LABEL="$(basename "$TEMPLATE_DIR")"
        cp "$TEMPLATE_DIR/config" "$REPO_SSH"
        if [[ -d "$TEMPLATE_DIR/conf.d" ]]; then
            mkdir -p "$PC_DIR/conf.d"
            cp "$TEMPLATE_DIR"/conf.d/*.config "$PC_DIR/conf.d/"
        fi
        # The index Include is an absolute path naming the SOURCE machine dir.
        # Repoint it at this machine, or every host would resolve from the other
        # box's conf.d. Escape regex metachars a label may legally contain.
        SRC_RE="$(printf '%s' "$SRC_LABEL" | sed 's/[.[\*^$\\]/\\&/g')"
        sed -i "s|ssh/linux/$SRC_RE/|ssh/linux/$LABEL/|g" "$REPO_SSH"
        echo "Seeded new per-machine ssh config for '$LABEL' from: $TEMPLATE_DIR"
        echo "  Review it, then commit:  git add ssh/linux/$LABEL"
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
shellrc="\$HOME/shellrc/linux/bashrc"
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
