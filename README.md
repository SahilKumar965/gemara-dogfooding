# gemara-dogfooding

By [Sahil Kumar](https://github.com/SahilKumar965) · Independent contributor

Can a breaking change turn a failed compatibility check green? This independent project uses Gemara's own governance model to test its compatibility checker. It is a learning project for the LFX “Dogfooding Gemara’s Onboarding” topic. OpenSSF and Gemara have neither adopted this proposed control nor endorsed the exercise.

**[Read the recorded audit](reports/audit-report.md)** · [Reproduce the run](#quick-start) · [Mentor walkthrough](docs/walkthrough.md) · [Onboarding friction](FRICTION_LOG.md)

## Why this case matters

In [issue #703](https://github.com/gemaraproj/gemara/issues/703), Sahil Kumar showed that removing the required `Control.objective` property could pass a compatibility check. An exception matches a **check ID and schema**. It can cover multiple properties. When the release baseline moved, exceptions left behind could silently cover an unrelated future removal.

[PR #731](https://github.com/gemaraproj/gemara/pull/731) cleaned up the file. [PR #743](https://github.com/gemaraproj/gemara/pull/743) proposes detecting unused entries. This project runs that implementation directly. Sahil's [PR #700](https://github.com/gemaraproj/gemara/pull/700) also improved duplicate-ID diagnostics, a separate example of making schemas easier to use.

**Key finding.** With nine exceptions, the unchanged schema exits 1. Deleting a required field makes the checker exit 0. Four exceptions now match the deletion. The local policy still holds that release because those four exceptions lack approval. [Compare the evidence](#observed-run).

## Quick start

On Ubuntu, install Git, Make, curl and CA certificates. Install [Go](https://go.dev/doc/install) 1.26.8 for your architecture and put it on PATH. From the project root run

```bash
sudo apt-get update
sudo apt-get install -y git make curl ca-certificates
go version
go install cuelang.org/go/cmd/cue@v0.18.0
export PATH="$(go env GOPATH)/bin:$PATH"
cue version
make verify
make demo
make verify
```

The first run needs access to Go modules and the CUE registry. A fresh demo also downloads the Gemara revision and release asset from GitHub. No GitHub login is required. Run one evaluation at a time. Each evaluation replaces the current evidence and reports. Save a copy first if you need history.

| Command | Purpose |
|---|---|
| `make setup` | Verify the release digest, fetch the pinned revision into a private cache and build its CLI |
| `make build` | Compile the local evaluator into `.cache/evaluator` |
| `make validate` | Run setup, CUE validation, an invalid-group test and SDK reference checks |
| `.cache/evaluator inspect` | Show both controls and their requirements |
| `make test` | Check formatting, Go vet, unit tests and recorded evidence |
| `make evaluate` | Validate, run six comparisons and generate reports |
| `make report` | Evaluate and print a fresh Markdown report |
| `make demo` | Run the six comparisons, report workflow and SDK summary experiment |
| `make verify` | Check saved evidence, all four artifacts and both logs without rebuilding the checker |
| `make gate CASE=TC-001` | Verify the recorded case and exit successfully for Allow |
| `make gate CASE=TC-005` | Demonstrate Hold with a nonzero exit despite a green upstream check |
| `make check-summary` | Change a summary in a temporary copy and compare CUE with an SDK consistency check |

## How dogfooding works

The exercise applies Gemara to its own release process. Each row follows one proposed risk from its source document to its automated check.

| [Risk](artifacts/risk.yaml) | [Guidance](artifacts/guidance.yaml) | [Control](artifacts/control-catalog.yaml) | [Policy plan](artifacts/policy.yaml) |
|---|---|---|---|
| R-01 · Obsolete exceptions persist | GL-01 · Review on baseline changes | GEM-BC-001 · Every exception must match | PLAN-01 reads unused entries from the CLI |
| R-02 · A matching exception hides a removal | GL-02 · Review active exceptions | GEM-BC-002 · Only approved pairs and no reported breaks | PLAN-02 compares each input with the pinned RACI pairs and checks removal diagnostics |

The exercise treats the five RACI pairs in the cleaned list as approved for this baseline. This is an illustrative policy choice. The approved list is pinned independently of each submitted list. Only a successful checker exit and two passing controls permit a simulated release. An unexpected diagnostic or execution error requires review.

The SDK decodes the four inputs, builds [EvaluationLog](evidence/evaluation.json) and [AuditLog](reports/audit.json) using typed structures, and aggregates assessment results with `UpdateAggregateResult`. The logs contain 12 assessments and 12 corresponding audit results across six inputs. Sahil is the exercise reviewer. This automated self-assessment has no effect on upstream releases.

## Observed run

| Input | Checker | Unused | Unapproved | Breaks reported | Policy decision |
|---|---:|---:|---:|---:|---|
| [TC-001](evidence/TC-001/check.log) · Clean list | 0 | 0 | 0 | 0 | Allow |
| [TC-002](evidence/TC-002/check.log) · Historical list | 1 | 70 | 70 | 0 | Hold |
| [TC-003](evidence/TC-003/check.log) · Clean list with deletion | 1 | 0 | 0 | 4 | Hold |
| [TC-004](evidence/TC-004/check.log) · Historical list with deletion | 1 | 66 | 70 | 0 | Hold |
| [TC-005-before](evidence/TC-005-before/check.log) · Nine pairs, unchanged schema | 1 | 4 | 4 | 0 | Hold |
| [TC-005](evidence/TC-005/check.log) · Same nine pairs with deletion | 0 | 0 | 4 | 0 | Hold |

**How to read the result.** All six detector predictions pass. The native policy aggregate is **Failed** because five deliberately unsafe inputs violate at least one control. A Hold returns a nonzero exit from `make gate`. The demonstration succeeds when these decisions match the expected behavior.

**Why did 70 become 66?** The four exceptions cover request and response removals on Control and ControlCatalog. TC-004 still fails for 66 other unused pairs. TC-005 isolates the four exceptions alongside the five approved pairs. Its [one-line patch](evidence/TC-005/change.patch) activates all four.

## Checking the SDK’s summary

[Issue #693](https://github.com/gemaraproj/gemara/issues/693) asks whether a log summary agrees with the individual assessments. Run `make check-summary`. The script flips the overall result in a disposable copy. The released schema accepts the altered document. The Go check recomputes both levels and rejects the mismatch. A consistent Failed log is valid evidence.

## Evidence and limitations

[results.json](reports/results.json) records UTC times, actual exit codes, commands, input and log hashes, expectations, recommendations and source commits. The combined command logs replace the absolute worktree prefix with `./`. The checker prints warnings about CUE rules OpenAPI cannot express. Passing this comparison covers only the projected contract. A live exception can still cover a new change with the same pair.

## Reproducibility

- [Pinned source](https://github.com/gemaraproj/gemara/tree/85c52e982094863160a9d6ad80784b22081d554d) supplies the checker, candidate schema and clean list. [The parent of #731](https://github.com/gemaraproj/gemara/blob/c74b1415b4dc3d770a31ef9d6e341fb5fa343f2c/.oasdiff-allow) supplies the historical list.
- [Gemara v1.6.0](https://github.com/gemaraproj/gemara/releases/tag/v1.6.0) supplies the OpenAPI baseline and the released CUE definitions used to validate the four exercise artifacts and two generated logs. The experimental policy format on the checker branch differs from the release. See [F-01](FRICTION_LOG.md#f-01).
- [go-gemara v0.13.0](https://pkg.go.dev/github.com/gemaraproj/go-gemara@v0.13.0) targets schema v1.5.0. It reads the four inputs directly, including the policy contacts. The tests cover the fields used here. Other v1.6.0 features may behave differently.
- Evidence records IDs, versions and SHA-256 hashes of all four input files. Changes invalidate previous evidence. The evaluator supports the exact requirements and method IDs in this version. Any new rule needs an implementation review. Hashes detect changes relative to a trusted snapshot. They do not authenticate the publisher.
- Tests compare the complete unused set and all four diagnostic identities. Unexpected execution errors, missing projection output and skipped checks cannot pass. Setup failures stop before reporting. Check timestamps before relying on previously saved results.
- The CLI parser is specific to this revision. Future work could use structured upstream diagnostics, compare successive releases and review the intent behind each approved exception. See the [walkthrough](docs/walkthrough.md) for review questions.

## License and attribution

[Apache-2.0](LICENSE). The historical allowlists and patch context come from [Gemara](https://github.com/gemaraproj/gemara) under Apache-2.0. The artifact structure follows its schemas and [test fixtures](https://github.com/gemaraproj/gemara/tree/85c52e982094863160a9d6ad80784b22081d554d/test/test-data). See [Gemara documentation](https://gemara.openssf.org), the [SDK](https://github.com/gemaraproj/go-gemara) and [contributor guidance](CONTRIBUTING.md).
