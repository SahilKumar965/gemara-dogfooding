#!/usr/bin/env bash
set -euo pipefail
work=$(mktemp -d "$PWD/.cache/run.XXXXXXXX")
trap 'git --git-dir=.cache/source.git worktree remove --force "$work"' EXIT
git --git-dir=.cache/source.git worktree add --detach "$work" "$(git -C .cache/schema rev-parse HEAD)"
sed -i '/^#Control: {$/,/^}$/ { /^\s*objective: string$/d; }' "$work/controlcatalog.cue"
[[ $(git -C "$work" diff --numstat) == $'0\t1\tcontrolcatalog.cue' ]]
.cache/evaluator evaluate "$work"
