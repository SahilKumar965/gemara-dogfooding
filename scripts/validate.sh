#!/usr/bin/env bash
set -eu
root=$PWD
schema=github.com/gemaraproj/gemara@v1.6.0
for pair in guidance:GuidanceCatalog risk:RiskCatalog control-catalog:ControlCatalog policy:Policy; do
  cue vet -c -d "#${pair#*:}" "$schema" "$root/artifacts/${pair%:*}.yaml"
  echo "CUE passed ${pair#*:}"
done
bad=$(mktemp --suffix=.yaml)
trap 'rm -f "$bad"' EXIT
sed 's/^    group: schema-compatibility$/    group: missing/' "$root/artifacts/control-catalog.yaml" > "$bad"
if msg=$(cue vet -c -d '#ControlCatalog' "$schema" "$bad" 2>&1) || [[ $msg != *_groupValidation* || $msg != *missing* ]]; then
  echo "Unexpected negative validation result $msg" >&2
  exit 1
fi
echo 'CUE rejected the undefined group as expected'
