# Compatibility audit

**Detector tests** · Passed — 6 passed, 0 failed, 0 inconclusive · 2026-12-16 10:44:31 UTC

[Checker](https://github.com/gemaraproj/gemara/commit/85c52e982094863160a9d6ad80784b22081d554d) · v1.6.0 · OpenAPI SHA-256 `2e9b5ee061fbd548c4aee108d3ee211d6f0f63b3ce15aa5c98794a93784c2a6b`

The test column measures whether the checker behaved as predicted. The policy columns assess each input. A release needs both controls to pass and the checker to exit successfully.

| Case | CLI exit | Unused | Unapproved | Breaks reported | Test | BC-001 | BC-002 | Policy | Release |
|---|---:|---:|---:|---:|---|---|---|---|---|
| [TC-001](../evidence/TC-001/check.log) | 0 | 0 | 0 | 0 | Passed | Passed | Passed | Passed | **Allow** |
| [TC-002](../evidence/TC-002/check.log) | 1 | 70 | 70 | 0 | Passed | Failed | Failed | Failed | **Hold** |
| [TC-003](../evidence/TC-003/check.log) | 1 | 0 | 0 | 4 | Passed | Passed | Failed | Failed | **Hold** |
| [TC-004](../evidence/TC-004/check.log) | 1 | 66 | 70 | 0 | Passed | Failed | Failed | Failed | **Hold** |
| [TC-005-before](../evidence/TC-005-before/check.log) | 1 | 4 | 4 | 0 | Passed | Failed | Failed | Failed | **Hold** |
| [TC-005](../evidence/TC-005/check.log) | 0 | 0 | 4 | 0 | Passed | Passed | Failed | Failed | **Hold** |

**Policy aggregate across all fixtures** — Failed. Negative examples deliberately violate the policy. Each row is a separate simulated release decision.

## Why exit 0 can still mean Hold

TC-003 and TC-004 delete the same field. Four old exceptions hide the removal diagnostics in TC-004. The remaining 66 unused pairs still trigger exit 1.

TC-005-before and TC-005 use the same nine pairs. Deleting `Control.objective` activates all four unapproved pairs and changes the checker exit from 1 to 0. GEM-BC-001 passes, but GEM-BC-002 still blocks the simulated release.

## Review actions

- TC-001 — Recheck retained entries when the baseline changes.
- TC-002 — Review and remove the unused pairs as in PR #731.
- TC-003 — Restore Control.objective before merging the simulated change.
- TC-004 — The old list hides four removals. Reject the change, clean up the list and repeat TC-003.
- TC-005-before — Remove the four unused Control and ControlCatalog exceptions.
- TC-005 — Hold despite exit 0. Remove the four unapproved pairs and repeat the comparison.

## Evaluated documents

| Artifact | Version | SHA-256 |
|---|---|---|
| [BC-GUIDE](../artifacts/guidance.yaml) | 1.1.0 | `09693a3c7f50067ed9b50ccf6383f6343d94318cfe15530d15a1bb66a5fb2ab5` |
| [BC-RISKS](../artifacts/risk.yaml) | 1.1.0 | `6c6b914a09beeb2b94ffd240a63eb6318969e3bc71070591ce90f6444f9f94ed` |
| [BC-CONTROLS](../artifacts/control-catalog.yaml) | 1.1.0 | `81366c31f42e14d989bcbc6e33210a998fd7241ae17ec62b75defe5fb0549282` |
| [BC-POLICY](../artifacts/policy.yaml) | 1.1.0 | `b9ab114be326eb6e98c995ae65438ebf3f9f4645d6040be02ba83cee6f9d477d` |
