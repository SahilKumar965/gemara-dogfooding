# Onboarding friction

## From the tutorial to this exercise

The [earlier walkthrough and seven findings](https://github.com/SahilKumar965/gemara-onboarding-journey/blob/265389d676e82d9836854997717b741c0790c81e/friction-log.md) informed these choices. The tutorial findings describe a separate exercise.

| Tutorial observation | How this project responds |
|---|---|
| F01 · CUE missing from PATH | Quick start checks the CLI version before running the examples. |
| F02 · Confusing group diagnostic | A negative test verifies that the missing group appears in the diagnostic. |
| F03 · Missing FAQ explanation | Policy imports and the assessment plan make the chosen control explicit. |
| F04 · Different URLs between steps | A pinned revision and a release digest identify the comparison inputs. |
| F05 · Repeated validation instructions | The command table distinguishes replaying stored evidence from generating new evidence. |
| F06 · Incorrect references accepted | Go checks catalog, risk, guidance and assessment links after CUE checks their shape. |
| F07 · Unclear prerequisites | The demo includes all input documents and lists the required tools. |

<a id="f-01"></a>
## F-01 · A policy can pass the wrong schema

**Resolved locally.** The original exercise declared Gemara 1.6.0 but validated against the checker branch. That branch uses stakeholder role IDs. Released v1.6.0 expects inline contact objects, as does the pinned SDK. Direct SDK decoding of the earlier policy failed at `responsible: [reviewer]`.

**Reproduce the difference** after `make setup`. Run from the project root. The first command should succeed and the second should reject the released contact format.

```bash
cue vet -c -d '#Policy' github.com/gemaraproj/gemara@v1.6.0 artifacts/policy.yaml
(cd .cache/schema && cue vet -c -d '#Policy' . ../../artifacts/policy.yaml)
go test ./cmd/evaluator -run TestSDKContactFormat -v
```

**Resolution.** The exercise uses inline contacts and validates every artifact against the release declared in its metadata. The SDK reads the entire policy directly. The checker still compares its own candidate against the release OpenAPI baseline. A guide pairing each SDK with a tested policy would help newcomers choose a compatible example.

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

## F-04 · A passing test looked like approval

The initial report used Passed when the detector rejected an unsafe input as expected. A reviewer reading the native summary could mistake that for approval. Compare TC-001 and TC-005 in [the audit](reports/audit-report.md). Both return 0 from the detector. Only TC-001 uses approved pairs. The report separates test expectations, control outcomes and release recommendations.

## F-05 · A valid log can contain an inconsistent summary

Run `make check-summary` to reproduce [#693](https://github.com/gemaraproj/gemara/issues/693). CUE accepts a temporary copy with a passing summary and failed controls. The SDK check recomputes the aggregate and flags the disagreement. A tutorial could show this pair alongside the schema validation command to explain when to check the summary separately.

## F-06 · Stable IDs can conceal a changed requirement

The earlier verifier continued to pass when a requirement was replaced with a two-reviewer rule under the same ID. Run `go test ./cmd/evaluator -run 'TestReferences/requirement|TestEvidenceRejectsChanges' -v` to exercise the regression checks. The evaluator now matches requirement text to a supported method, and recorded evidence includes the version and digest of each source artifact.
