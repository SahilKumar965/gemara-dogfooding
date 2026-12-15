# Contributing

Reproduce the current run with `make demo && make verify`. Keep inputs pinned. For a new baseline, verify its published digest, identify the corresponding allowlist history and explain any changed expectations. Include a negative test for a plausible false positive. Inspect the generated diff and avoid committing unrelated timestamp churn.

Use `gofmt -w cmd`, descriptive Conventional Commit titles and DCO sign-off with `git commit -s` when you can certify the contribution. Document AI assistance and review every change you submit. This project was created with OpenAI Codex assistance.

For any separate upstream proposal, read [Gemara's contribution guide](https://github.com/gemaraproj/gemara/blob/main/CONTRIBUTING.md), its [PR checklist](https://github.com/gemaraproj/gemara/blob/main/.github/pull_request_template.md) and the [Linux Foundation generative AI policy](https://www.linuxfoundation.org/legal/generative-ai). Check for existing work and discuss the smallest reproducible finding. Never claim an upstream review or human certification on someone else's behalf.

When changing a requirement, update its version, bindings, method tests and references together. Run `make evaluate` to replace stale evidence after reviewing the changes, then `make verify` and `make demo`. Review the policy decisions and the patch hashes before committing. The negative fixtures should produce policy failures even when the detector tests all pass.
