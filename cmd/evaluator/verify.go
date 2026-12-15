// SPDX-License-Identifier: Apache-2.0
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"strings"

	g "github.com/gemaraproj/go-gemara"
)

// Reconstruct each decision from pinned inputs before trusting the saved reports.
func verifyEvidence(m model, r run) error {
	if !maps.Equal(m.Inputs, r.Inputs) {
		return fmt.Errorf("stale evidence: artifact digest, ID or version changed")
	}
	if r.SDKSchema != g.SchemaVersion || r.Baseline != "v1.6.0" || r.Source != sourceRev || r.HistoricalSource != historicalRev || r.BaselineSHA256 != baseHash {
		return fmt.Errorf("unexpected source or baseline")
	}
	clean, err := os.ReadFile("evidence/TC-001/allowlist.txt")
	if err != nil {
		return err
	}
	old, err := os.ReadFile("evidence/TC-002/allowlist.txt")
	if err != nil {
		return err
	}
	if digest(clean) != cleanHash || digest(old) != oldHash {
		return fmt.Errorf("pinned inputs changed")
	}
	cases := scenarios(clean, old)
	if len(r.Cases) != len(cases) {
		return fmt.Errorf("incomplete comparisons")
	}
	for i, want := range cases {
		tc := r.Cases[i]
		dir := "evidence/" + want.id + "/"
		log, err := os.ReadFile(dir + "check.log")
		if err != nil {
			return err
		}
		allow, err := os.ReadFile(dir + "allowlist.txt")
		if err != nil {
			return err
		}
		if tc.ID != want.id || tc.Expected != want.expected || tc.Command != "../checker "+strings.Join(checkerArgs(want.id), " ") {
			return fmt.Errorf("%s: unexpected experiment", want.id)
		}
		if !bytes.Equal(want.allow, allow) || digest(log) != tc.LogSHA256 || digest(allow) != tc.AllowSHA256 || len(pairs(allow)) != tc.Entries || tc.Start.IsZero() || tc.End.Before(tc.Start) {
			return fmt.Errorf("%s: evidence mismatch", tc.ID)
		}
		if want.mutated {
			patch, err := os.ReadFile(dir + "change.patch")
			if err != nil {
				return err
			}
			if tc.PatchSHA256 != patchDigest || digest(patch) != patchDigest {
				return fmt.Errorf("%s: wrong mutation", tc.ID)
			}
		} else if tc.PatchSHA256 != "" {
			return fmt.Errorf("%s: unexpected mutation", tc.ID)
		}
		actual := tc
		actual.judge(string(log), pairs(clean), pairs(old))
		actual.assess(pairs(allow), pairs(clean))
		if actual != tc || actual.Status != "Passed" {
			return fmt.Errorf("%s: diagnostics or decision disagree", tc.ID)
		}
	}
	_, summary := summarize(r)
	evaluation, audit, err := nativeLogs(m, r, summary)
	if err != nil {
		return err
	}
	for path, doc := range map[string]any{"evidence/evaluation.json": evaluation, "reports/audit.json": audit, "reports/results.json": r} {
		encoded, err := encode(doc)
		if err != nil {
			return err
		}
		saved, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !bytes.Equal(append(encoded, '\n'), saved) {
			return fmt.Errorf("inconsistent evidence in %s", path)
		}
	}
	md, err := os.ReadFile("reports/audit-report.md")
	if err != nil {
		return err
	}
	if renderReport(r, summary) != string(md) {
		return fmt.Errorf("stale Markdown report")
	}
	return nil
}

func savedRun(m model) (run, error) {
	var r run
	data, err := os.ReadFile("reports/results.json")
	if err != nil {
		return r, err
	}
	if err = json.Unmarshal(data, &r); err != nil {
		return r, err
	}
	return r, verifyEvidence(m, r)
}

func gate(m model, id string) error {
	r, err := savedRun(m)
	if err != nil {
		return err
	}
	for _, tc := range r.Cases {
		if tc.ID != id {
			continue
		}
		if tc.Release != "Allow" {
			return fmt.Errorf("%s: Hold — %s", id, tc.Advice)
		}
		fmt.Printf("%s: Allow — both controls passed\n", id)
		return nil
	}
	return fmt.Errorf("unknown case %q", id)
}
