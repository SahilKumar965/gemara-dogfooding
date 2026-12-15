export GOFLAGS ?= -buildvcs=false
export GOCACHE ?= $(CURDIR)/.cache/build
.PHONY: setup build validate test evaluate report demo
setup:
	@bash scripts/setup.sh
	@go mod download
build:
	go build -mod=readonly -o .cache/evaluator ./cmd/evaluator
validate: setup build
	@bash scripts/validate.sh
	@.cache/evaluator inspect
test:
	@test -z "$$(gofmt -l cmd)" || { gofmt -l cmd; exit 1; }
	go vet ./...
	go test -count=1 -v ./...
evaluate: validate
	@bash scripts/evaluate.sh
report: evaluate
	@cat reports/audit-report.md
demo: test report
	@bash scripts/check-summary.sh

.PHONY: verify
verify:
	@bash scripts/validate.sh
	go test -count=1 -run TestEvidence ./...
	@cue vet -c -d '#EvaluationLog' github.com/gemaraproj/gemara@v1.6.0 evidence/evaluation.json
	@cue vet -c -d '#AuditLog' github.com/gemaraproj/gemara@v1.6.0 reports/audit.json

.PHONY: gate
gate: verify build
	@.cache/evaluator gate "$(CASE)"

.PHONY: check-summary
check-summary: build
	@bash scripts/check-summary.sh
