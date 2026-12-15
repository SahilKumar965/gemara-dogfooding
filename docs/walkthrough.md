# Demonstrating Gemara dogfooding

## A five-minute mentor demo

1. **Show the original failure.** Open [#703](https://github.com/gemaraproj/gemara/issues/703). Explain how a broad exception intended for one baseline could hide another property removal. Distinguish the cleanup in #731 from the recurring check in #743.
2. **Trace both controls.** Start with [the policy](../artifacts/policy.yaml). PLAN-01 checks whether exceptions match. PLAN-02 checks whether they are approved and whether any breaks remain visible. An active exception can still lack approval.
3. **Run the experiment.** Run `make verify` and `make demo`. The overall policy result is Failed because this suite deliberately contains unsafe inputs. All six detector predictions should pass.
4. **Compare the inputs.** The first two commands below print nothing on success. They establish that the nine pairs stay fixed and that TC-005 uses the exact removal from TC-003. The next two show the four removals and their matching exceptions.
5. **Show the decision.** TC-001 passes the local gate. TC-005 returns Hold even though the underlying checker exits 0. Explain why reading only the exit code would hide the deletion.

```bash
cmp evidence/TC-005-before/allowlist.txt evidence/TC-005/allowlist.txt
cmp evidence/TC-003/change.patch evidence/TC-005/change.patch
grep '^ERR' evidence/TC-003/check.log
grep -A 4 'unused allowlist entries' evidence/TC-005-before/check.log
cat reports/audit-report.md
make gate CASE=TC-001
# This final command should print Hold and exit nonzero.
make gate CASE=TC-005
```

## A second exercise with the Go SDK

Run `make check-summary`. The SDK should accept the recorded Failed outcome as consistent, then reject a copy that reports Passed. Walk through [the roll-up check](../cmd/evaluator/consistency.go). Point out the difference between a structurally valid document and a reliable summary. See [the friction log](../FRICTION_LOG.md) for examples and reproduction steps.

## What each part does

| Location | Purpose |
|---|---|
| README, CONTRIBUTING, LICENSE and FRICTION_LOG | Setup, contribution practices, reuse rights and reproducible observations |
| artifacts/guidance.yaml and risk.yaml | State the objective and describe how consumers might be affected |
| artifacts/control-catalog.yaml and policy.yaml | Define the testable requirement and assign review responsibility |
| go.mod and go.sum | Select modules and authenticate downloaded versions |
| Makefile and .github/workflows/ci.yml | Run the same checks locally and on a hosted runner |
| scripts/setup.sh | Fetch three generations of Git history, check the release SHA-256 and build upstream's command |
| scripts/validate.sh | Check each YAML definition and one intentionally invalid copy |
| scripts/evaluate.sh | Create and remove the disposable worktree for the one-line deletion |
| cmd/evaluator/model.go | Decode artifacts with the SDK and verify the exercise's cross-document links |
| cmd/evaluator/main.go | Invoke the checker, collect output and classify the exact diagnostics |
| cmd/evaluator/report.go | Write and validate native logs and render the JSON and Markdown summaries |
| cmd/evaluator/verify.go | Recompute the decision from pinned inputs, compare reports and enforce a selected case |
| cmd/evaluator/consistency.go and scripts/check-summary.sh | Read typed SDK logs and challenge the summary with a conflicting example |
| cmd/evaluator/main_test.go | Reject broken links, false successes, incorrect paths and inconsistent evidence |
| evidence/TC-*/allowlist.txt and check.log | Preserve the input and combined output per case |
| TC-003, TC-004 and TC-005 patches | Record the exact schema mutation |
| evidence/evaluation.json | Store native assessment outcomes with inline evidence |
| reports/results.json, audit.json and audit-report.md | Supply detailed run data, a native audit and a readable report |
| .gitignore | Keep the private build and source cache outside version control |

## Questions to prepare for

- **Why freeze the release?** Whether an exception is used depends on the comparison baseline. A moving baseline changes the experiment.
- **How do you know the 70 entries are correct?** The evaluator subtracts the five clean pairs from the historical input and compares the entire sorted result to the actual unused lines.
- **What does exit 1 prove?** Very little alone. The evaluator checks projection output, expected diagnostics and the exit code together. A missing baseline cannot earn a pass.
- **Why four changes for one deletion?** Control appears directly and nested under ControlCatalog. Both request and response contracts change.
- **How do you trust the summary?** CUE checks shape. The evidence tests recalculate verdicts from the logs, verify file hashes and compare the native summary with the assessments. A person with write access could replace both the logs and hashes. These local checks do not authenticate the publisher.
- **What remains undetected?** A still-used pair might mask another property. OpenAPI also omits some CUE rules. Review the projection warnings and the underlying schema diff.

## Small upstream proposals

Check for active work first. Retest the released and candidate contact formats with the latest SDK and suggest a version table or a paired example. Offer a short troubleshooting note showing the nested paths and the difference between stale entries and unapproved changes. Ask maintainers whether structured diagnostics would help downstream consumers before designing a new output format.
