# Demonstrating Gemara dogfooding

## A five-minute mentor demo

1. **Show the original failure.** Open [#703](https://github.com/gemaraproj/gemara/issues/703). Explain how a broad exception intended for one baseline could hide another property removal. Distinguish the cleanup in #731 from the recurring check in #743.
2. **Trace the decision.** Open [policy.yaml](../artifacts/policy.yaml). Follow BC-CONTROLS to GEM-BC-001 and match PLAN-01 to GEM-BC-001-AR01. Read its single sentence aloud. Explain why R-01 matters to a downstream client.
3. **Run the experiment.** Use `make demo`. Point out the invalid-group rejection. A successful schema check answers whether the document is valid. The Go checks answer whether the documents agree.
4. **Read the evidence.** Run the commands below. Point to the four diagnostics and explain why the negative cases are successful tests.
5. **Discuss onboarding.** Show F-01 and the adapter. Explain what a first-time contributor would need to know about SDK and schema releases. This demonstrates the mentorship skills of using the model, validating evidence and turning an obstacle into a reproducible documentation proposal.

```bash
grep -A 4 'unused allowlist entries' evidence/TC-002/check.log
cat evidence/TC-003/change.patch
grep '^ERR' evidence/TC-003/check.log
cat reports/audit-report.md
make verify
```

## Follow TC-002 through Go

Start with the question “Why does an error become a passing assessment?” Follow one input through the code.

1. [The policy](../artifacts/policy.yaml) imports BC-CONTROLS. Its plan selects GEM-BC-001-AR01. [The catalog](../artifacts/control-catalog.yaml) says every exception must match a detected change. The policy also links R-01, the risk of breaking downstream clients.
2. [readModel and check](../cmd/evaluator/model.go) decode the four files and confirm those identifiers agree. Try reading the policy with the pinned SDK directly by running `go test -count=1 -v ./cmd/evaluator -run TestSDKContactFormat`. A green test here means the expected decoder error was reproduced. The adapter leaves role validation to CUE.
3. [evaluate](../cmd/evaluator/main.go) runs the official checker with the historical list. Go returns an `exec.ExitError` for exit 1. The evaluator keeps the output and exit code so it can distinguish a correct rejection from a tool failure.
4. In the same file, `judge` sorts the historical pairs and removes the five retained pairs from a copy. It compares every remaining pair to the reported list. If one unrelated pair replaces a real one, the count still equals 70 but the test fails. See [TestDiagnostics](../cmd/evaluator/main_test.go).
5. [publish and nativeLogs](../cmd/evaluator/report.go) record a passing detector test while keeping exit 1 in the evidence. Find `EV-TC-002` in [the evaluation](../evidence/evaluation.json) and [the audit](../reports/audit.json). The shared log digest lets you compare the records to the saved command output.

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
| cmd/evaluator/main_test.go | Reject broken links, false successes, incorrect paths and inconsistent evidence |
| evidence/TC-*/allowlist.txt and check.log | Preserve the input and combined output per case |
| evidence/TC-003/change.patch | Record the exact schema mutation |
| evidence/evaluation.json | Store native assessment outcomes with inline evidence |
| reports/results.json, audit.json and audit-report.md | Supply detailed run data, a native audit and a human review |
| .gitignore | Keep the private build and source cache outside version control |

## Questions to prepare for

- **Why freeze the release?** Whether an exception is used depends on the comparison baseline. A moving baseline changes the experiment.
- **How do you know the 70 entries are correct?** The evaluator subtracts the five clean pairs from the historical input and compares the entire sorted result to the actual unused lines.
- **What does exit 1 prove?** Very little alone. The evaluator checks projection output, expected diagnostics and the exit code together. A missing baseline cannot earn a pass.
- **Why four changes for one deletion?** Control appears directly and nested under ControlCatalog. Both request and response contracts change.
- **How do you trust the summary?** CUE checks shape. The evidence tests recalculate verdicts from the logs, verify file hashes and compare the native summary with the assessments. A person with write access could replace both the logs and hashes. These local checks do not authenticate the publisher.
- **What remains undetected?** A still-used pair might mask another property. OpenAPI also omits some CUE rules. Review the projection warnings and the underlying schema diff.

## Small upstream proposals

Check for active work first. Reproduce F-01 against the latest SDK and suggest a version table or a paired example. Offer a short troubleshooting note showing the nested paths and the difference between stale entries and unapproved changes. Ask maintainers whether structured diagnostics would help downstream consumers before designing a new output format.
