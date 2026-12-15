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

.PHONY: verify
verify:
	go test -count=1 -run TestEvidence ./...
	@cd .cache/schema && cue vet -c -d '#EvaluationLog' . ../../evidence/evaluation.json
	@cd .cache/schema && cue vet -c -d '#AuditLog' . ../../reports/audit.json
