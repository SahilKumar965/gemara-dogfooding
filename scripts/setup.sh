#!/usr/bin/env bash
set -euo pipefail
repo=https://github.com/gemaraproj/gemara
rev=85c52e982094863160a9d6ad80784b22081d554d
digest=2e9b5ee061fbd548c4aee108d3ee211d6f0f63b3ce15aa5c98794a93784c2a6b
mkdir -p .cache
cd .cache
if [[ ! -f openapi.yaml ]]; then
  curl -fLsS --retry 3 "$repo/releases/download/v1.6.0/openapi.yaml" -o baseline.tmp
  echo "$digest  baseline.tmp" | sha256sum -c -
  mv baseline.tmp openapi.yaml
fi
echo "$digest  openapi.yaml" | sha256sum -c -
[[ -d source.git ]] || git init --bare source.git
if ! git --git-dir=source.git cat-file -e "$rev^{commit}" 2>/dev/null; then
  git --git-dir=source.git fetch --depth=3 "$repo.git" "$rev"
fi
[[ -d schema ]] || git --git-dir=source.git worktree add --detach schema "$rev"
[[ $(git -C schema rev-parse HEAD) == "$rev" && -z $(git -C schema status --porcelain --ignored) ]] ||
  { echo 'Expected a clean pinned .cache/schema checkout' >&2; exit 1; }
git -C schema show HEAD~2:.oasdiff-allow > old
(cd schema/cmd && go build -mod=readonly -o ../../checker .)
