#!/usr/bin/env bash
# Reproduce the summary mismatch from Gemara #693 on a disposable copy.
set -euo pipefail
bad=$(mktemp --suffix=.json)
trap 'rm -f "$bad"' EXIT
.cache/evaluator check-log evidence/evaluation.json
sed '0,/^  "result": "Failed",/s//  "result": "Passed",/' evidence/evaluation.json > "$bad"
grep -q '^  "result": "Passed",' "$bad"
cue vet -c -d '#EvaluationLog' github.com/gemaraproj/gemara@v1.6.0 "$bad"
echo 'CUE accepted the altered summary.'
if msg=$(.cache/evaluator check-log "$bad" 2>&1) || [[ "$msg" != *'log reports Passed, controls aggregate to Failed'* ]]; then
  echo "Unexpected SDK verdict $msg" >&2
  exit 1
fi
echo "SDK check rejected the altered summary as expected — $msg"
