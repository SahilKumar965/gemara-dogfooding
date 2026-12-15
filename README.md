# gemara-dogfooding

Can Gemara catch an obsolete schema exception before it hides a future breaking change? This independent project uses Gemara's own governance model to test its compatibility checker. It is a learning project for the LFX “Dogfooding Gemara’s Onboarding” topic. OpenSSF and Gemara have neither adopted this proposed control nor endorsed the exercise.

**[Read the recorded audit](reports/audit-report.md)** · [Reproduce the run](#quick-start) · [Mentor walkthrough](docs/walkthrough.md) · [Onboarding friction](FRICTION_LOG.md)

## Why this case matters

In [issue #703](https://github.com/gemaraproj/gemara/issues/703), Sahil Kumar showed that removing the required `Control.objective` property could pass a compatibility check. An exception matches a **check ID and schema**. It can cover multiple properties. When the release baseline moved, exceptions left behind could silently cover an unrelated future removal.

[PR #731](https://github.com/gemaraproj/gemara/pull/731) cleaned up the file. [PR #743](https://github.com/gemaraproj/gemara/pull/743) proposes detecting unused entries. This project runs that implementation directly. Sahil's [PR #700](https://github.com/gemaraproj/gemara/pull/700) also improved duplicate-ID diagnostics, a separate example of making schemas easier to use.

**Key finding.** Removing the very same field produces four diagnostics with the cleaned list and zero with the historical list. Both runs exit 1. Reading only the exit code would miss the difference. [Compare the evidence](#observed-run).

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
| `.cache/evaluator inspect` | Print the policy, control and requirement after building |
| `make test` | Check formatting, Go vet, unit tests and recorded evidence |
| `make evaluate` | Validate, run all four comparisons and generate reports |
| `make report` | Evaluate and print a fresh Markdown report |
| `make demo` | Run tests and the full report workflow |
| `make verify` | Check saved evidence, all four artifacts and both logs without rebuilding the checker |

## How dogfooding works

Dogfooding means applying the model to its own engineering process. Each YAML file has a distinct purpose. The policy's assessment plan identifies the exact requirement tested by the checker.

```mermaid
flowchart LR
  G[Guidance GL-01] --> C[Control GEM-BC-001]
  R[Risk R-01] --> P[Policy BC-POLICY]
  P -->|imports| C
  C --> A[Requirement AR01]
  P -->|plan| A
  A --> E[Go evaluator]
  E --> B[PR 743 breaking-check]
  B --> L[EvaluationLog and evidence]
  L --> D[AuditLog and report]
```

| Artifact | Question answered |
|---|---|
| [Guidance](artifacts/guidance.yaml) | Why preserve stable contracts? |
| [Risk](artifacts/risk.yaml) | How could stale exceptions harm downstream clients? |
| [Control](artifacts/control-catalog.yaml) | Does every exception match an actual change? |
| [Policy](artifacts/policy.yaml) | Who reviews exceptions and when must they be removed? |
| [EvaluationLog](evidence/evaluation.json) | What happened in each detector test? |
| [AuditLog](reports/audit.json) | Did the detector satisfy the test criteria? |

The proposed policy assigns Sahil the exercise reviewer role. Severity and risk appetite are illustrative judgments. The evaluator performs an automated self-assessment. It neither enforces a merge gate upstream nor supplies an independent audit opinion.

## Observed run

| Case | Input | Checker outcome | Test verdict |
|---|---|---|---|
| [TC-001](evidence/TC-001/check.log) | Five retained RACI pairs | Exit 0, no unused entries or breaks | Passed |
| [TC-002](evidence/TC-002/check.log) | 75 pairs from before #731 | Exit 1, exactly 70 unused pairs | Passed |
| [TC-003](evidence/TC-003/check.log) | Five pairs and [one deleted field](evidence/TC-003/change.patch) | Exit 1, four removals | Passed |
| [TC-004](evidence/TC-004/check.log) | Historical 75 pairs and [the same deletion](evidence/TC-004/change.patch) | Exit 1, 66 unused pairs, no removal diagnostics | Passed |

**Why did the count fall from 70 to 66?** Four historical exceptions now match the deleted property. They cover request and response removals on both Control and ControlCatalog. An exception counts as used even if the new change was never intended to be allowed. The checker rejects TC-004 because of the other 66 unused entries. The audit records this limitation as an observation.

**What passed?** All four tests predicted the checker’s behavior correctly. Only TC-001 is acceptable under the exercise’s release criteria. The other three require review. The checker alone cannot decide whether an active exception is justified.

[results.json](reports/results.json) records UTC times, actual exit codes, commands, input and log hashes, expectations, recommendations and source commits. The combined command logs replace the absolute worktree prefix with `./`. The checker prints warnings about CUE rules OpenAPI cannot express. Passing this comparison covers only the projected contract. A live exception can still cover a new change with the same pair.

## Reproducibility and limitations

- [Pinned source](https://github.com/gemaraproj/gemara/tree/85c52e982094863160a9d6ad80784b22081d554d) supplies the checker, candidate schema and clean list. [The parent of #731](https://github.com/gemaraproj/gemara/blob/c74b1415b4dc3d770a31ef9d6e341fb5fa343f2c/.oasdiff-allow) supplies the historical list.
- [Gemara v1.6.0](https://github.com/gemaraproj/gemara/releases/tag/v1.6.0) supplies the OpenAPI baseline and the released CUE definitions used to validate the four exercise artifacts and two generated logs. The experimental policy format on the checker branch differs from the release. See [F-01](FRICTION_LOG.md#f-01).
- [go-gemara v0.13.0](https://pkg.go.dev/github.com/gemaraproj/go-gemara@v0.13.0) targets schema v1.5.0. It reads the four inputs directly, including the policy contacts. The tests cover the fields used here. Other v1.6.0 features may behave differently.
- Tests compare the complete unused set and all four diagnostic identities. Unexpected execution errors, missing projection output and skipped checks cannot pass. Setup failures stop before reporting. Check timestamps before relying on previously saved results.
- The CLI parser is specific to this revision. Future work could use structured upstream diagnostics, test a single active exception and compare successive releases. See the [walkthrough](docs/walkthrough.md) for review questions.

## License and attribution

[Apache-2.0](LICENSE). The historical allowlists and patch context come from [Gemara](https://github.com/gemaraproj/gemara) under Apache-2.0. The artifact structure follows its schemas and [test fixtures](https://github.com/gemaraproj/gemara/tree/85c52e982094863160a9d6ad80784b22081d554d/test/test-data). See [Gemara documentation](https://gemara.openssf.org), the [SDK](https://github.com/gemaraproj/go-gemara) and [contributor guidance](CONTRIBUTING.md). OpenAI Codex assisted with implementation, documentation and local testing.
