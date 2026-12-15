// SPDX-License-Identifier: Apache-2.0
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	g "github.com/gemaraproj/go-gemara"
)

type object = map[string]any

func writeJSON(path string, v any, schema string) error {
	data, err := json.MarshalIndent(v, "", "  ")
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

func reference(meta g.Metadata, title string) object {
	return object{"id": meta.Id, "title": title, "version": meta.Version}
}

func entry(doc, id string) object { return object{"reference-id": doc, "entry-id": id} }

func nativeLogs(m model, r run, status, summary string) (object, object) {
	c, p := m.Catalog, m.Policy
	log := func(kind string) object {
		return object{
			"metadata": object{"id": "BC-" + kind, "type": kind, "version": "1.0.0", "gemara-version": "1.6.0",
				"description":        "Historical checker behavior against " + r.Baseline,
				"author":             object{"id": "evaluator", "name": "gemara-dogfooding evaluator", "type": "Software"},
				"mapping-references": []object{reference(c.Metadata, c.Title), reference(p.Metadata, p.Title)}},
			"target": object{"id": r.Source, "name": "Gemara breaking-check", "type": "Software", "uri": "https://github.com/gemaraproj/gemara/commit/" + r.Source},
		}
	}
	var assessments, findings []object
	for _, tc := range r.Cases {
		outcome, kind := tc.Status, "Strength"
		if tc.ID == "TC-004" {
			kind = "Observation"
		}
		if outcome != "Passed" {
			kind = "Finding"
		}
		if outcome == "Inconclusive" {
			outcome = "Needs Review"
			kind = "Observation"
		}
		msg := fmt.Sprintf("%s expected %s. Observed %s. See evidence/%s/check.log", tc.ID, tc.Expected, tc.Actual, tc.ID)
		evidence := []object{{
			"id": "EV-" + tc.ID, "type": "CommandResult", "collected-at": tc.End,
			"description": "Checker outcome and SHA-256 digests of the stored inputs and normalized output.",
			"payload":     object{"exit": tc.Exit, "log": "evidence/" + tc.ID + "/check.log", "log-sha256": tc.LogSHA256, "allowlist-sha256": tc.AllowSHA256, "baseline-sha256": r.BaselineSHA256},
		}}
		if tc.PatchSHA256 != "" {
			evidence[0]["payload"].(object)["patch-sha256"] = tc.PatchSHA256
		}
		assessments = append(assessments, object{
			"evidence":    evidence,
			"requirement": entry(c.Metadata.Id, r.Requirement), "plan": entry(p.Metadata.Id, p.Adherence.AssessmentPlans[0].Id),
			"description": "Check detector behavior for " + tc.ID, "result": outcome, "message": msg,
			"applicability": c.Controls[0].AssessmentRequirements[0].Applicability, "steps": []string{tc.Command}, "steps-executed": 1, "start": tc.Start, "end": tc.End,
		})
		findings = append(findings, object{"id": tc.ID, "title": tc.ID + " " + tc.Status, "type": kind, "description": msg + ". " + tc.Advice,
			"evidence":           evidence,
			"criteria-reference": object{"reference-id": c.Metadata.Id, "entries": []object{{"reference-id": r.Control}}}})
	}
	evaluation := log("EvaluationLog")
	evaluation["result"] = status
	evaluation["evaluations"] = []object{{"name": c.Controls[0].Title, "control": entry(c.Metadata.Id, r.Control), "result": status, "message": summary, "assessment-logs": assessments}}
	audit := log("AuditLog")
	audit["criteria"] = []object{{"reference-id": c.Metadata.Id}}
	audit["summary"] = summary
	audit["results"] = findings
	return evaluation, audit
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
	fmt.Fprintf(&md, "# Compatibility detector audit\n\n**%s** · %s · %s\n\n", r.Control, summary, r.Cases[0].Start.Format("2006-01-02 15:04:05 UTC"))
	fmt.Fprintf(&md, "[Source](https://github.com/gemaraproj/gemara/commit/%s) · %s · baseline SHA-256 `%s`\n\n", r.Source, r.Baseline, r.BaselineSHA256)
	md.WriteString("A pass means the observed diagnostics matched the prediction. Only TC-001 is an acceptable input. TC-004 exposes a limitation even though the test passes.\n\n| Case | Expected | Observed | Verdict |\n|---|---|---|---|\n")
	for _, tc := range r.Cases {
		fmt.Fprintf(&md, "| [%s](../evidence/%s/check.log) | %s | %s | %s |\n", tc.ID, tc.ID, tc.Expected, tc.Actual, tc.Status)
	}
	md.WriteString("\n## Review actions\n\n")
	for _, tc := range r.Cases {
		fmt.Fprintf(&md, "- %s — %s\n", tc.ID, tc.Advice)
	}
	if r.Cases[2].Status == "Passed" && r.Cases[3].Status == "Passed" {
		md.WriteString("\n## What the comparison shows\n\nTC-003 and TC-004 delete the same field. With the historical list, four exceptions become active and suppress the four removal diagnostics. The checker still rejects the input because 66 other exceptions are unused. Review active exceptions as well as unused ones. This automated assessment covers only the pinned scenarios.\n")
	}
	return md.String()
}

func publish(m model, r run) error {
	if err := os.MkdirAll("reports", 0755); err != nil {
		return err
	}
	status, summary := summarize(r)
	evaluation, audit := nativeLogs(m, r, status, summary)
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
	fmt.Println(summary, "→ reports/audit-report.md")
	if status != "Passed" {
		return fmt.Errorf("review evidence before accepting this run")
	}
	return nil
}
