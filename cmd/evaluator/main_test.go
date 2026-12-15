// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	g "github.com/gemaraproj/go-gemara"
)

func TestReferences(t *testing.T) {
	t.Chdir("../..")
	for name, breakLink := range map[string]func(*model){
		"catalog":  func(m *model) { m.Policy.Imports.Catalogs[0].ReferenceId = "missing" },
		"plan":     func(m *model) { m.Policy.Adherence.AssessmentPlans[0].RequirementId = "missing" },
		"guidance": func(m *model) { m.Catalog.Controls[0].Guidelines[0].Entries[0].ReferenceId = "missing" },
		"risk":     func(m *model) { m.Policy.Risks.Mitigated[0].Risk.EntryId = "missing" },
		"schema":   func(m *model) { m.Policy.Metadata.GemaraVersion = "1.5.0" },
		"version":  func(m *model) { m.Policy.Metadata.MappingReferences[0].Version = "9" },
	} {
		t.Run(name, func(t *testing.T) {
			m, err := readModel()
			if err != nil {
				t.Fatal(err)
			}
			breakLink(&m)
			if m.check() == nil {
				t.Fatal("broken link accepted")
			}
		})
	}
}

func TestSDKContactFormat(t *testing.T) {
	t.Chdir("../..")
	policy, err := g.Decode[g.Policy](read(t, "artifacts/policy.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, contacts := range [][]g.Contact{policy.Contacts.Responsible, policy.Contacts.Accountable} {
		if len(contacts) != 1 || contacts[0].Name != "Sahil Kumar" {
			t.Fatal("lost policy contact")
		}
	}
}

func TestInfrastructure(t *testing.T) {
	for _, test := range []struct {
		exit int
		log  string
	}{{0, ""}, {0, "cue2openapi: projection\ncomparison skipped"}, {1, "cue2openapi: projection\nError: loading baseline"}, {2, "compiler error"}} {
		r := result{ID: "TC-001", Exit: test.exit, Entries: 5}
		r.judge(test.log, nil, nil)
		if r.Status != "Inconclusive" {
			t.Errorf("%q: %s", test.log, r.Status)
		}
	}
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDiagnostics(t *testing.T) {
	t.Chdir("../..")
	clean := pairs(read(t, "evidence/TC-001/allowlist.txt"))
	old := pairs(read(t, "evidence/TC-002/allowlist.txt"))
	for _, tc := range []struct {
		id, original, wrong string
		size                int
	}{
		{"TC-002", "new-required-request-property ControlEvaluation", "other ControlEvaluation", 75},
		{"TC-004", "new-required-request-property ControlEvaluation", "request-property-removed Control", 75},
		{"TC-003", "controls/items/objective", "controls/items/title", 5},
	} {
		log := string(read(t, "evidence/"+tc.id+"/check.log"))
		r := result{ID: tc.id, Exit: 1, Entries: tc.size}
		r.judge(log, clean, old)
		if r.Status != "Passed" {
			t.Fatal(tc.id, r.Status)
		}
		r.judge(strings.Replace(log, tc.original, tc.wrong, 1), clean, old)
		if r.Status != "Failed" {
			t.Fatal("accepted wrong diagnostic", tc.id)
		}
	}
}

func TestEvidence(t *testing.T) {
	t.Chdir("../..")
	var r run
	if err := json.Unmarshal(read(t, "reports/results.json"), &r); err != nil {
		t.Fatal(err)
	}
	m, err := readModel()
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Cases) != 4 ||
		r.Control != m.Catalog.Controls[0].Id || r.Requirement != m.Policy.Adherence.AssessmentPlans[0].RequirementId ||
		r.SDKSchema != g.SchemaVersion || r.Baseline != "v1.6.0" ||
		r.Source != "85c52e982094863160a9d6ad80784b22081d554d" ||
		r.HistoricalSource != "c74b1415b4dc3d770a31ef9d6e341fb5fa343f2c" ||
		r.BaselineSHA256 != "2e9b5ee061fbd548c4aee108d3ee211d6f0f63b3ce15aa5c98794a93784c2a6b" {
		t.Fatal("unexpected scope or source")
	}
	clean := pairs(read(t, "evidence/TC-001/allowlist.txt"))
	old := pairs(read(t, "evidence/TC-002/allowlist.txt"))
	for i, tc := range r.Cases {
		if tc.ID != fmt.Sprintf("TC-%03d", i+1) {
			t.Fatal("unexpected case order")
		}
		dir := "evidence/" + tc.ID + "/"
		log := read(t, dir+"check.log")
		allow := read(t, dir+"allowlist.txt")
		if digest(log) != tc.LogSHA256 || digest(allow) != tc.AllowSHA256 || len(pairs(allow)) != tc.Entries || tc.Start.IsZero() || tc.End.Before(tc.Start) {
			t.Fatal(tc.ID, "evidence mismatch")
		}
		if i >= 2 {
			patch := read(t, dir+"change.patch")
			if digest(patch) != tc.PatchSHA256 || tc.PatchSHA256 != r.Cases[2].PatchSHA256 ||
				tc.AllowSHA256 != r.Cases[i-2].AllowSHA256 || !bytes.Contains(patch, []byte("-\tobjective: string\n")) {
				t.Fatal(tc.ID, "comparison inputs differ")
			}
		} else if tc.PatchSHA256 != "" {
			t.Fatal(tc.ID, "unexpected mutation")
		}
		actual := tc
		actual.judge(string(log), clean, old)
		if actual != tc || actual.Status != "Passed" {
			t.Fatal(tc.ID, "diagnostics disagree or checker failed")
		}
	}
	status, summary := summarize(r)
	evaluation, audit := nativeLogs(m, r, status, summary)
	for path, doc := range map[string]object{"evidence/evaluation.json": evaluation, "reports/audit.json": audit} {
		encoded, err := json.MarshalIndent(doc, "", "  ")
		if err != nil || !bytes.Equal(append(encoded, '\n'), read(t, path)) {
			t.Fatal("inconsistent native evidence", path)
		}
	}
	if renderReport(r, summary) != string(read(t, "reports/audit-report.md")) {
		t.Fatal("stale Markdown report")
	}
}

func TestSummaryPrecedence(t *testing.T) {
	r := run{Cases: []result{{Status: "Passed"}, {Status: "Inconclusive"}}}
	if status, _ := summarize(r); status != "Needs Review" {
		t.Fatal(status)
	}
	r.Cases = append(r.Cases, result{Status: "Failed"})
	if status, _ := summarize(r); status != "Failed" {
		t.Fatal(status)
	}
}
