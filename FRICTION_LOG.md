# Onboarding friction

## F-01 · Reading the policy with the Go SDK

**Status** — Reproduced. Local workaround in place. Version compatibility issue, no upstream defect assumed.

**Task and expectation** — Read the same role-based Policy with CUE and the latest published SDK.

**Reproduce** — Run `make validate`, then `go test ./cmd/evaluator -run TestSDKContactFormat -v`. The regression test calls the decoder on the original file and expects the diagnostic below.

**Observed** — CUE accepts the document. Direct decoding returns `[23:17] string was used where mapping is expected` at `responsible: [reviewer]`.

**Cause** — [SDK schema version](https://github.com/gemaraproj/go-gemara/blob/v0.13.0/version.go) is v1.5.0. Its [RACI type](https://github.com/gemaraproj/go-gemara/blob/v0.13.0/generated_types.go) uses inline contacts. The [PR policy](https://github.com/gemaraproj/gemara/blob/85c52e982094863160a9d6ad80784b22081d554d/policy.cue) references stakeholder roles.

**Workaround and suggestion** — Validate the original using CUE. Drop only contacts and stakeholders in the SDK projection. Add a schema-to-SDK compatibility table with a role-based policy example to onboarding materials. Retest the original file before removing the adapter.

## F-02 · Checking a nested removal

**Status** — Fixed locally. This was an evaluator assumption.

**Task and expectation** — In TC-003, match the removed field in all four diagnostics. The first parser expected the literal property path `objective` throughout.

**Reproduce** — Run `make evaluate` and `grep '^ERR' evidence/TC-003/check.log`. Compare the Control and ControlCatalog paths.

**Observed** — The first verdict was `exit 1, 0 unused, 4 breaks | Failed`. Two diagnostics report `controls/items/objective`. The [upstream diff command](https://github.com/gemaraproj/gemara/blob/85c52e982094863160a9d6ad80784b22081d554d/cmd/internal/cmd/diff/cmd.go) prints the underlying change text.

**Workaround and suggestion** — Check each schema's exact path. TestDiagnostics also changes the nested path to title and checks rejection. Show both paths in a tutorial example.

## F-03 · Obtaining dependencies inside the sandbox

**Status** — Resolved locally. Environment restriction.

**Task and expectation** — Fetch the public revision and verify Go checksums during first setup.

**Reproduce** — In a network-restricted sandbox, run `git ls-remote https://github.com/gemaraproj/gemara HEAD` or run `go mod tidy` without cached checksums.

**Observed and cause** — Git returned `Could not resolve host: github.com`. Go returned `socket: operation not permitted` during DNS lookup. The sandbox blocked network access.

**Workaround and suggestion** — Approved network access completed both steps. Document first-run access to [GitHub](https://github.com/gemaraproj/gemara) and the Go module proxy. Keep checksum verification enabled.
