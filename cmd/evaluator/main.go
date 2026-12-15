// SPDX-License-Identifier: Apache-2.0
package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	g "github.com/gemaraproj/go-gemara"
)

type result struct {
	ID, Expected, Actual, Status, Advice         string
	Start, End                                   time.Time
	Exit, Entries, Unused, Breaks                int
	Command, AllowSHA256, LogSHA256, PatchSHA256 string
}

type run struct {
	Source, HistoricalSource, Baseline, BaselineSHA256, Control, Requirement, SDKSchema string
	Cases                                                                               []result
}

func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }

func pairs(b []byte) []string {
	var out []string
	for line := range strings.Lines(string(b)) {
		s, _, _ := strings.Cut(line, "#")
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	slices.Sort(out)
	return out
}

var removal = regexp.MustCompile("^ERR\\[(request-property-removed|response-required-property-removed)\\] (Control|ControlCatalog): removed the (?:required|request) property \x60([^\x60]+)\x60")

// judge checks the diagnostics of the pinned CLI, including its projection marker.
func (r *result) judge(log string, clean, old []string) {
	r.Status = "Failed"
	r.Advice = "Review the diff and exceptions against the pinned release."
	var unused, breaks []string
	inUnused, projected, unexpected, finished := false, false, false, false
	for line := range strings.Lines(log) {
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "cue2openapi:"):
			projected = true
		case strings.HasPrefix(line, "Error: unused allowlist entries in "):
			inUnused = true
		case line == "Error: breaking changes detected":
			finished = true
		case strings.HasPrefix(line, "ERR["):
			breaks = append(breaks, line)
		case strings.HasPrefix(line, "Error:") || strings.Contains(strings.ToLower(line), "skip"):
			unexpected = true
		case inUnused && line != "":
			unused = append(unused, line)
		}
	}
	r.Unused = len(unused)
	r.Breaks = len(breaks)
	r.Actual = fmt.Sprintf("exit %d, %d unused, %d breaks", r.Exit, r.Unused, r.Breaks)
	if unexpected || !projected || (r.Exit != 0 && (r.Exit != 1 || (!inUnused && !finished))) {
		r.Status = "Inconclusive"
		r.Advice = "Check the toolchain, baseline and command log before retrying."
		return
	}
	pass := false
	switch r.ID {
	case "TC-001":
		pass = r.Exit == 0 && r.Entries == 5 && !inUnused && !finished && len(breaks) == 0
		r.Advice = "Recheck retained entries when the baseline changes."
	case "TC-002", "TC-004":
		// Removing objective activates four previously unused exceptions.
		// Check their identities, not just the resulting count.
		used := slices.Clone(clean)
		if r.ID == "TC-004" {
			used = append(used, "request-property-removed Control", "request-property-removed ControlCatalog",
				"response-required-property-removed Control", "response-required-property-removed ControlCatalog")
		}
		want := slices.DeleteFunc(slices.Clone(old), func(x string) bool { return slices.Contains(used, x) })
		pass = r.Exit == 1 && r.Entries == 75 && inUnused && len(unused) == 75-len(used) && slices.Equal(unused, want) && len(breaks) == 0 && !finished
		r.Advice = "Review and remove the unused pairs as in PR #731."
		if r.ID == "TC-004" {
			r.Advice = "The old list hides four removals. Reject the change, clean up the list and repeat TC-003."
		}
	case "TC-003":
		found := map[string]bool{}
		for _, line := range breaks {
			if m := removal.FindStringSubmatch(line); m != nil && ((m[2] == "Control" && m[3] == "objective") || (m[2] == "ControlCatalog" && m[3] == "controls/items/objective")) {
				found[m[1]+"/"+m[2]] = true
			}
		}
		pass = r.Exit == 1 && r.Entries == 5 && finished && !inUnused && len(breaks) == 4 && len(found) == 4
		r.Advice = "Restore Control.objective before merging the simulated change."
	}
	if pass {
		r.Status = "Passed"
	}
}

func git(dir string, args ...string) (string, error) {
	b, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	return strings.TrimSpace(string(b)), err
}

func evaluate(m model, work string) error {
	const schema = ".cache/schema"
	src, err := git(schema, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	oldSrc, err := git(schema, "rev-parse", "HEAD~2")
	if err != nil {
		return err
	}
	base, err := os.ReadFile(".cache/openapi.yaml")
	if err != nil {
		return err
	}
	clean, err := os.ReadFile(schema + "/.oasdiff-allow")
	if err != nil {
		return err
	}
	old, err := os.ReadFile(".cache/old")
	if err != nil {
		return err
	}
	diff, err := git(work, "diff")
	if err != nil {
		return err
	}
	c := m.Catalog.Controls[0]
	report := run{Source: src, HistoricalSource: oldSrc, Baseline: "v1.6.0", BaselineSHA256: digest(base), Control: c.Id, Requirement: c.AssessmentRequirements[0].Id, SDKSchema: g.SchemaVersion}
	for _, tc := range []struct {
		id, expected, dir string
		allow             []byte
	}{
		{"TC-001", "exit 0 with five exceptions", schema, clean},
		{"TC-002", "exit 1 with 70 unused pairs", schema, old},
		{"TC-003", "exit 1 with four objective removals", work, clean},
		{"TC-004", "exit 1 with 66 unused pairs and four removals masked", work, old},
	} {
		dir := "evidence/" + tc.id
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		var patchHash string
		if tc.dir == work {
			patchHash = digest([]byte(diff + "\n"))
			if err := os.WriteFile(dir+"/change.patch", []byte(diff+"\n"), 0644); err != nil {
				return err
			}
		}
		if err := os.WriteFile(dir+"/allowlist.txt", tc.allow, 0644); err != nil {
			return err
		}
		args := []string{"breaking-check", "--schema", ".", "--base", "../openapi.yaml", "--allow", "../../" + dir + "/allowlist.txt"}
		cmd := exec.Command("../checker", args...)
		cmd.Dir = tc.dir
		r := result{ID: tc.id, Expected: tc.expected, PatchSHA256: patchHash, Entries: len(pairs(tc.allow)), Command: strings.Join(cmd.Args, " "), AllowSHA256: digest(tc.allow), Start: time.Now().UTC()}
		out, err := cmd.CombinedOutput()
		r.End = time.Now().UTC()
		if err != nil {
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				return err
			}
			r.Exit = exit.ExitCode()
		}
		// Replace only the checkout prefix in projection diagnostics.
		abs, err := filepath.Abs(tc.dir)
		if err != nil {
			return err
		}
		log := strings.ReplaceAll(string(out), abs+"/", "./")
		if err = os.WriteFile(dir+"/check.log", []byte(log), 0644); err != nil {
			return err
		}
		r.LogSHA256 = digest([]byte(log))
		r.judge(log, pairs(clean), pairs(old))
		fmt.Printf("%s expected %s | observed %s | %s (%s)\n", r.ID, r.Expected, r.Actual, r.Status, dir)
		report.Cases = append(report.Cases, r)
	}
	return publish(m, report)
}

func runCLI() error {
	m, err := readModel()
	if err != nil {
		return err
	}
	c := m.Catalog.Controls[0]
	fmt.Printf("SDK %s schema: loaded guidance, risk, controls and policy. References verified.\n%s → %s → %s\n", g.SchemaVersion, m.Policy.Title, c.Id, c.AssessmentRequirements[0].Text)
	if len(os.Args) == 2 && os.Args[1] == "inspect" {
		return nil
	}
	if len(os.Args) == 3 && os.Args[1] == "evaluate" {
		return evaluate(m, os.Args[2])
	}
	return fmt.Errorf("use evaluator inspect or make evaluate")
}

func main() {
	if err := runCLI(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
