# Compatibility detector audit

**GEM-BC-001** · Passed — 3 passed, 0 failed, 0 inconclusive · 2026-12-15 16:46:55 UTC

[Source](https://github.com/gemaraproj/gemara/commit/85c52e982094863160a9d6ad80784b22081d554d) · v1.6.0 · baseline SHA-256 `2e9b5ee061fbd548c4aee108d3ee211d6f0f63b3ce15aa5c98794a93784c2a6b`

A pass means the checker behaved as expected. The stale input violates the policy. The removal tests whether a new break remains visible.

| Case | Expected | Observed | Verdict |
|---|---|---|---|
| [TC-001](../evidence/TC-001/check.log) | exit 0 with five exceptions | exit 0, 0 unused, 0 breaks | Passed |
| [TC-002](../evidence/TC-002/check.log) | exit 1 with 70 unused pairs | exit 1, 70 unused, 0 breaks | Passed |
| [TC-003](../evidence/TC-003/check.log) | exit 1 with four objective removals | exit 1, 0 unused, 4 breaks | Passed |

## Review actions

- TC-001 — Recheck retained entries when the baseline changes.
- TC-002 — Review and remove the unused pairs as in PR #731.
- TC-003 — Restore Control.objective before merging the simulated change.

This automated assessment covers only the pinned scenarios. An active exception can still mask another change sharing its check ID and schema.
