// SPDX-License-Identifier: Apache-2.0
package main

import (
	"os"
	"strings"
	"testing"

	g "github.com/gemaraproj/go-gemara"
)

func TestReferences(t *testing.T) {
	t.Chdir("../..")
	for name, breakLink := range map[string]func(*model){
		"requirement": func(m *model) {
			m.Catalog.Controls[0].AssessmentRequirements[0].Text = "Every schema change MUST be reviewed by two people."
		},
		"second control": func(m *model) { m.Catalog.Controls[1].AssessmentRequirements[0].Text = "Approve automatically." },
		"policy rule":    func(m *model) { m.Policy.Adherence.NonCompliance = "Allow" },
		"second method":  func(m *model) { m.Policy.Adherence.AssessmentPlans[1].EvaluationMethods[0].Id = "breaking-check" },
		"catalog":        func(m *model) { m.Policy.Imports.Catalogs[0].ReferenceId = "missing" },
		"plan":           func(m *model) { m.Policy.Adherence.AssessmentPlans[0].RequirementId = "missing" },
		"guidance":       func(m *model) { m.Catalog.Controls[0].Guidelines[0].Entries[0].ReferenceId = "missing" },
		"risk":           func(m *model) { m.Policy.Risks.Mitigated[0].Risk.EntryId = "missing" },
		"schema":         func(m *model) { m.Policy.Metadata.GemaraVersion = "1.5.0" },
		"version":        func(m *model) { m.Policy.Metadata.MappingReferences[0].Version = "9" },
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
		{"TC-005-before", "request-property-removed Control", "request-property-removed Policy", 9},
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
	m, err := readModel()
	if err != nil {
		t.Fatal(err)
	}
	r, err := savedRun(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyLog("evidence/evaluation.json"); err != nil {
		t.Fatal(err)
	}
	saved, err := g.Decode[g.AuditLog](read(t, "reports/audit.json"))
	if err != nil || len(saved.Results) != len(r.Cases)*len(bindings) {
		t.Fatal("SDK audit round trip failed", err)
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

func TestIndependentDecisions(t *testing.T) {
	t.Chdir("../..")
	clean := read(t, "evidence/TC-001/allowlist.txt")
	old := read(t, "evidence/TC-002/allowlist.txt")
	for _, tc := range scenarios(clean, old) {
		r := result{ID: tc.id, Entries: len(pairs(tc.allow)), Exit: 1}
		if tc.id == "TC-001" || tc.id == "TC-005" {
			r.Exit = 0
		}
		r.judge(string(read(t, "evidence/"+tc.id+"/check.log")), pairs(clean), pairs(old))
		r.assess(pairs(tc.allow), pairs(clean))
		if r.Status != "Passed" {
			t.Fatalf("%s: prediction failed", tc.id)
		}
		if (r.Release == "Allow") != (tc.id == "TC-001") {
			t.Fatal(tc.id, "incorrect decision")
		}
		if tc.id == "TC-005" && (r.UnusedCheck != g.Passed || r.ScopeCheck != g.Failed || r.Compliance != g.Failed || r.Unapproved != 4) {
			t.Fatal("masked removal escaped policy")
		}
	}
	r := result{Status: "Inconclusive"}
	r.assess(nil, nil)
	if r.Release != "Hold" || r.Compliance != g.NeedsReview {
		t.Fatal("missing evidence must hold")
	}
}

func TestRollup(t *testing.T) {
	t.Chdir("../..")
	log, err := g.Decode[g.EvaluationLog](read(t, "evidence/evaluation.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = checkRollup(log); err != nil || log.Result != g.Failed {
		t.Fatal("expected consistent failure", err)
	}
	log.Result = g.Passed
	if checkRollup(log) == nil {
		t.Fatal("misleading summary accepted")
	}
	log.Result = g.Failed
	log.Evaluations[0].Result = g.Passed
	if checkRollup(log) == nil {
		t.Fatal("misleading control accepted")
	}
}

func TestEvidenceRejectsChanges(t *testing.T) {
	t.Chdir("../..")
	m, err := readModel()
	if err != nil {
		t.Fatal(err)
	}
	r, err := savedRun(m)
	if err != nil {
		t.Fatal(err)
	}
	for key, input := range m.Inputs {
		m.Inputs[key] = artifact{input.ID, input.Version, "changed"}
		if verifyEvidence(m, r) == nil {
			t.Fatal("accepted stale", key)
		}
		m.Inputs[key] = input
	}
	r.Cases[len(r.Cases)-1].Release = "Allow"
	if verifyEvidence(m, r) == nil {
		t.Fatal("accepted false approval")
	}
}

func TestGate(t *testing.T) {
	t.Chdir("../..")
	m, err := readModel()
	if err != nil {
		t.Fatal(err)
	}
	if err := gate(m, "TC-001"); err != nil {
		t.Fatal(err)
	}
	if err := gate(m, "TC-005"); err == nil || !strings.Contains(err.Error(), "Hold") {
		t.Fatal("missing hold", err)
	}
	if gate(m, "unknown") == nil {
		t.Fatal("unknown case passed")
	}
}
