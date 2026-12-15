// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	g "github.com/gemaraproj/go-gemara"
	"github.com/goccy/go-yaml"
)

// The SDK has optional value structs (owner, contact, source). Use the YAML
// encoder in JSON mode to omit zero structs rather than emitting empty references.
func encode(v any) ([]byte, error) {
	switch v.(type) {
	case g.AuditLog, g.EvaluationLog:
		raw, err := yaml.MarshalWithOptions(v, yaml.JSON())
		if err != nil {
			return nil, err
		}
		var out bytes.Buffer
		if err = json.Indent(&out, bytes.TrimSpace(raw), "", "  "); err != nil {
			return nil, err
		}
		return out.Bytes(), nil
	default:
		return json.MarshalIndent(v, "", "  ")
	}
}

func writeJSON(path string, v any, schema string) error {
	data, err := encode(v)
	if err != nil {
		return err
	}
	if err = os.WriteFile(path, append(data, '\n'), 0644); err != nil {
		return err
	}
	if schema == "" {
		return nil
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	cmd := exec.Command("cue", "vet", "-c", "-d", "#"+schema, "github.com/gemaraproj/gemara@v1.6.0", abs)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", path, err, out)
	}
	fmt.Println("CUE passed", path)
	return nil
}

func reference(meta g.Metadata, title string) g.MappingReference {
	return g.MappingReference{Id: meta.Id, Title: title, Version: meta.Version}
}

type payload struct {
	Case, Test, Decision, Command    string
	Exit, Unused, Unapproved, Breaks int
	LogSHA256                        string `yaml:"log-sha256"`
	AllowSHA256                      string `yaml:"allowlist-sha256"`
	PatchSHA256                      string `yaml:"patch-sha256,omitempty"`
	BaselineSHA256                   string `yaml:"baseline-sha256"`
	Inputs                           map[string]artifact
}

func nativeLogs(m model, r run, summary string) (g.EvaluationLog, g.AuditLog, error) {
	c, p := m.Catalog, m.Policy
	metadata := func(id string, kind g.ArtifactType) g.Metadata {
		return g.Metadata{Id: id, Type: kind, Version: "1.1.0", GemaraVersion: "1.6.0",
			Description:       "Policy outcomes across deliberately mixed compatibility fixtures. A failed aggregate means at least one fixture violates policy.",
			Author:            g.Actor{Id: "evaluator", Name: "Gemara compatibility evaluator", Type: g.Software},
			MappingReferences: []g.MappingReference{reference(c.Metadata, c.Title), reference(p.Metadata, p.Title)}}
	}
	target := g.Resource{Id: r.Source, Name: "Gemara compatibility fixture suite", Type: g.Software, Uri: "https://github.com/gemaraproj/gemara/commit/" + r.Source}
	eval := g.EvaluationLog{Metadata: metadata("BC-EvaluationLog", g.EvaluationLogArtifact), Target: target, Result: g.NotRun}
	audit := g.AuditLog{Owner: p.Contacts, Metadata: metadata("BC-AuditLog", g.AuditLogArtifact), Target: target, Criteria: []g.ArtifactMapping{{ReferenceId: c.Metadata.Id}}}
	for i, b := range bindings {
		ctrl := c.Controls[i]
		ce := &g.ControlEvaluation{Name: ctrl.Title, Control: g.EntryMapping{ReferenceId: c.Metadata.Id, EntryId: b.control}, Result: g.NotRun}
		for _, tc := range r.Cases {
			outcome := tc.UnusedCheck
			stepName := tc.Command
			if b.method == "approved-pairs" {
				outcome = tc.ScopeCheck
				stepName = "Compare submitted pairs with pinned RACI exceptions and check removal diagnostics"
			}
			var step g.AssessmentStep
			if err := step.UnmarshalText([]byte(stepName)); err != nil {
				return eval, audit, err
			}
			msg := fmt.Sprintf("%s • %s • %d unapproved • test %s • policy %v • release %s. See evidence/%s/check.log", tc.ID, tc.Actual, tc.Unapproved, tc.Status, tc.Compliance, tc.Release, tc.ID)
			id := tc.ID + "-" + b.control
			evidence := []g.Evidence{{Id: "EV-" + id, Type: "CommandResult", CollectedAt: g.Datetime(tc.End.Format(time.RFC3339Nano)), Description: "Pinned input identities, output digest and local release decision.",
				Payload: payload{Case: tc.ID, Test: tc.Status, Decision: tc.Release, Command: tc.Command, Exit: tc.Exit, Unused: tc.Unused, Unapproved: tc.Unapproved, Breaks: tc.Breaks, LogSHA256: tc.LogSHA256, AllowSHA256: tc.AllowSHA256, PatchSHA256: tc.PatchSHA256, BaselineSHA256: r.BaselineSHA256, Inputs: r.Inputs}}}
			a := &g.AssessmentLog{Requirement: g.EntryMapping{ReferenceId: c.Metadata.Id, EntryId: b.requirement}, Plan: &g.EntryMapping{ReferenceId: p.Metadata.Id, EntryId: b.plan}, Description: b.text, Result: outcome, Message: msg,
				Applicability: ctrl.AssessmentRequirements[0].Applicability, Steps: []g.AssessmentStep{step}, StepsExecuted: 1,
				Start: g.Datetime(tc.Start.Format(time.RFC3339Nano)), End: g.Datetime(tc.End.Format(time.RFC3339Nano)), Evidence: evidence}
			ce.AssessmentLogs = append(ce.AssessmentLogs, a)
			ce.Result = g.UpdateAggregateResult(ce.Result, a.Result)
			kind := g.ResultObservation
			switch outcome {
			case g.Passed:
				kind = g.ResultStrength
			case g.Failed:
				kind = g.ResultFinding
			}
			audit.Results = append(audit.Results, &g.AuditResult{Id: id, Title: fmt.Sprintf("%s %v", id, outcome), Type: kind, Description: msg + ". " + tc.Advice, Evidence: evidence,
				CriteriaReference: g.MultiEntryMapping{ReferenceId: c.Metadata.Id, Entries: []g.ArtifactMapping{{ReferenceId: b.control}}}})
		}
		ce.Message = fmt.Sprintf("%s across %d inputs returned %v", b.plan, len(r.Cases), ce.Result)
		eval.Evaluations = append(eval.Evaluations, ce)
		eval.Result = g.UpdateAggregateResult(eval.Result, ce.Result)
	}
	audit.Summary = fmt.Sprintf("Policy aggregate %v across deliberately mixed fixtures. Detector tests %s.", eval.Result, summary)
	return eval, audit, checkRollup(&eval)
}

func summarize(r run) (string, string) {
	passed, failed := 0, 0
	for _, tc := range r.Cases {
		switch tc.Status {
		case "Passed":
			passed++
		case "Failed":
			failed++
		}
	}
	status := "Passed"
	if passed != len(r.Cases) {
		status = "Needs Review"
	}
	if failed > 0 {
		status = "Failed"
	}
	summary := fmt.Sprintf("%s — %d passed, %d failed, %d inconclusive", status, passed, failed, len(r.Cases)-passed-failed)
	return status, summary
}

func renderReport(r run, summary string) string {
	var md strings.Builder
	fmt.Fprintf(&md, "# Compatibility audit\n\n**Detector tests** · %s · %s\n\n", summary, r.Cases[0].Start.Format("2006-01-02 15:04:05 UTC"))
	fmt.Fprintf(&md, "[Checker](https://github.com/gemaraproj/gemara/commit/%s) · %s · OpenAPI SHA-256 `%s`\n\n", r.Source, r.Baseline, r.BaselineSHA256)
	md.WriteString("The test column measures whether the checker behaved as predicted. The policy columns assess each input. A release needs both controls to pass and the checker to exit successfully.\n\n")
	md.WriteString("| Case | CLI exit | Unused | Unapproved | Breaks reported | Test | BC-001 | BC-002 | Policy | Release |\n|---|---:|---:|---:|---:|---|---|---|---|---|\n")
	overall := g.NotRun
	for _, tc := range r.Cases {
		overall = g.UpdateAggregateResult(overall, tc.Compliance)
		fmt.Fprintf(&md, "| [%s](../evidence/%s/check.log) | %d | %d | %d | %d | %s | %v | %v | %v | **%s** |\n", tc.ID, tc.ID, tc.Exit, tc.Unused, tc.Unapproved, tc.Breaks, tc.Status, tc.UnusedCheck, tc.ScopeCheck, tc.Compliance, tc.Release)
	}
	fmt.Fprintf(&md, "\n**Policy aggregate across all fixtures** — %v. Negative examples deliberately violate the policy. Each row is a separate simulated release decision.\n\n", overall)
	if status, _ := summarize(r); status == "Passed" {
		md.WriteString("## Why exit 0 can still mean Hold\n\nTC-003 and TC-004 delete the same field. Four old exceptions hide the removal diagnostics in TC-004. The remaining 66 unused pairs still trigger exit 1.\n\nTC-005-before and TC-005 use the same nine pairs. Deleting `Control.objective` activates all four unapproved pairs and changes the checker exit from 1 to 0. GEM-BC-001 passes, but GEM-BC-002 still blocks the simulated release.\n\n")
	}
	md.WriteString("## Review actions\n\n")
	for _, tc := range r.Cases {
		fmt.Fprintf(&md, "- %s — %s\n", tc.ID, tc.Advice)
	}
	md.WriteString("\n## Evaluated documents\n\n| Artifact | Version | SHA-256 |\n|---|---|---|\n")
	for _, name := range []string{"guidance", "risk", "control-catalog", "policy"} {
		a := r.Inputs[name]
		fmt.Fprintf(&md, "| [%s](../artifacts/%s.yaml) | %s | `%s` |\n", a.ID, name, a.Version, a.SHA256)
	}
	return md.String()
}
func publish(m model, r run) error {
	if err := os.MkdirAll("reports", 0755); err != nil {
		return err
	}
	status, summary := summarize(r)
	evaluation, audit, err := nativeLogs(m, r, summary)
	if err != nil {
		return err
	}
	if err := writeJSON("reports/results.json", r, ""); err != nil {
		return err
	}
	if err := writeJSON("evidence/evaluation.json", evaluation, "EvaluationLog"); err != nil {
		return err
	}
	if err := writeJSON("reports/audit.json", audit, "AuditLog"); err != nil {
		return err
	}
	if err := os.WriteFile("reports/audit-report.md", []byte(renderReport(r, summary)), 0644); err != nil {
		return err
	}
	fmt.Println("Detector tests", summary, "→ reports/audit-report.md")
	fmt.Printf("Policy aggregate across deliberately mixed fixtures: %v\n", evaluation.Result)
	if status != "Passed" {
		return fmt.Errorf("review evidence before accepting this run")
	}
	return nil
}
