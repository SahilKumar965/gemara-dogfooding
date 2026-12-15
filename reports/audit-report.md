# Compatibility audit

**Detector tests** · Passed — 6 passed, 0 failed, 0 inconclusive · 2026-12-15 19:50:28 UTC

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
| [BC-GUIDE](../artifacts/guidance.yaml) | 1.1.0 | `7d14d620443e5f7cbc6fea15e1bf456139ac316ebc291192b2daffeeea819def` |
| [BC-RISKS](../artifacts/risk.yaml) | 1.1.0 | `eaa6ad97b8bad1fb313173eac03467e978dcfea282eb8e9d372a6b004ca943a1` |
| [BC-CONTROLS](../artifacts/control-catalog.yaml) | 1.1.0 | `50d39ff52a324c3d56bbdbe255af97d40fca2c585c7905636fb585ce48f682fc` |
| [BC-POLICY](../artifacts/policy.yaml) | 1.1.0 | `e223d050b126afeab78d4fcbfa5a163ddfa4e278132c5b800f5a5796a5dc6cff` |
