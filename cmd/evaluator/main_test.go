// SPDX-License-Identifier: Apache-2.0
package main

import (
	"encoding/json"
	g "github.com/gemaraproj/go-gemara"
	"os"
	"strings"
	"testing"
)

func TestReferences(t *testing.T) {
	t.Chdir("../..")
	for name, breakLink := range map[string]func(model){
		"catalog":  func(m model) { m.Policy.Imports.Catalogs[0].ReferenceId = "missing" },
		"plan":     func(m model) { m.Policy.Adherence.AssessmentPlans[0].RequirementId = "missing" },
		"guidance": func(m model) { m.Catalog.Controls[0].Guidelines[0].Entries[0].ReferenceId = "missing" },
		"risk":     func(m model) { m.Policy.Risks.Mitigated[0].Risk.EntryId = "missing" },
		"version":  func(m model) { m.Policy.Metadata.MappingReferences[0].Version = "9" },
	} {
		t.Run(name, func(t *testing.T) {
			m, err := readModel()
			if err != nil {
				t.Fatal(err)
			}
			breakLink(m)
			if m.check() == nil {
				t.Fatal("broken link accepted")
			}
		})
	}
}

func TestSDKContactFormat(t *testing.T) {
	t.Chdir("../..")
	_, err := g.Decode[g.Policy](read(t, "artifacts/policy.yaml"))
	if err == nil || !strings.Contains(err.Error(), "string was used where mapping is expected") {
		t.Fatalf("revisit policy adapter: %v", err)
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
	if len(r.Cases) != 3 {
		t.Fatal("expected three cases")
	}
	for _, tc := range r.Cases {
		dir := "evidence/" + tc.ID + "/"
		if digest(read(t, dir+"check.log")) != tc.LogSHA256 || digest(read(t, dir+"allowlist.txt")) != tc.AllowSHA256 || tc.End.Before(tc.Start) {
			t.Fatal(tc.ID, "evidence mismatch")
		}
	}
}

func TestEvidenceAgreement(t *testing.T) {
	t.Chdir("../..")
	var report run
	var eval struct {
		Result      string
		Evaluations []struct {
			Control     g.EntryMapping
			Assessments []struct {
				Result      string
				Requirement g.EntryMapping
				Evidence    []struct {
					Payload struct {
						Exit int
						Log  string `json:"log-sha256"`
					}
				}
			} `json:"assessment-logs"`
		}
	}
	var audit struct{ Results []struct{ Id, Title string } }
	for path, dst := range map[string]any{"reports/results.json": &report, "reports/audit.json": &audit, "evidence/evaluation.json": &eval} {
		if err := json.Unmarshal(read(t, path), dst); err != nil {
			t.Fatal(err)
		}
	}
	if len(eval.Evaluations) != 1 || len(eval.Evaluations[0].Assessments) != 3 || len(audit.Results) != 3 || len(report.Cases) != 3 || eval.Evaluations[0].Control.EntryId != report.Control {
		t.Fatal("incomplete trace")
	}
	clean := pairs(read(t, "evidence/TC-001/allowlist.txt"))
	old := pairs(read(t, "evidence/TC-002/allowlist.txt"))
	status := "Passed"
	for i, tc := range report.Cases {
		a, f := eval.Evaluations[0].Assessments[i], audit.Results[i]
		actual := tc
		actual.judge(string(read(t, "evidence/"+tc.ID+"/check.log")), clean, old)
		if actual.Status != tc.Status || actual.Actual != tc.Actual || f.Id != tc.ID || f.Title != tc.ID+" "+tc.Status || a.Requirement.EntryId != report.Requirement || len(a.Evidence) != 1 || a.Evidence[0].Payload.Exit != tc.Exit || a.Evidence[0].Payload.Log != tc.LogSHA256 {
			t.Fatalf("inconsistent evidence for %s", tc.ID)
		}
		want := tc.Status
		if want == "Inconclusive" {
			want = "Needs Review"
		}
		if want != a.Result {
			t.Fatalf("assessment mismatch %s", tc.ID)
		}
		if want == "Failed" || status == "Passed" {
			status = want
		}
	}
	if eval.Result != status {
		t.Errorf("overall result %s disagrees with assessments %s", eval.Result, status)
	}
}
