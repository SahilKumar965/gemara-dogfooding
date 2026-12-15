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
	UnusedCheck, ScopeCheck, Compliance          g.Result
	Release                                      string
	Unapproved                                   int
	Start, End                                   time.Time
	Exit, Entries, Unused, Breaks                int
	Command, AllowSHA256, LogSHA256, PatchSHA256 string
}

type run struct {
	Source, HistoricalSource, Baseline, BaselineSHA256, SDKSchema string
	Inputs                                                        map[string]artifact
	Cases                                                         []result
}

const (
	sourceRev     = "85c52e982094863160a9d6ad80784b22081d554d"
	historicalRev = "c74b1415b4dc3d770a31ef9d6e341fb5fa343f2c"
	baseHash      = "2e9b5ee061fbd548c4aee108d3ee211d6f0f63b3ce15aa5c98794a93784c2a6b"
	cleanHash     = "d64271c2b71dc348aac4aa73b2872568409b13cf5fe101cb2f0224dd69b3d433"
	oldHash       = "3e90a5d5c91cbeb9426d9ae635c9d3372940e2e4cc01f2e8a78029a5e97d6c2b"
	patchDigest   = "3bc0f62d0fe8a60bcdfa3a26a114e032cc1d482216bed9ac0f0e25188fd7aa7e"
)

var removalPairs = []string{
	"request-property-removed Control", "request-property-removed ControlCatalog",
	"response-required-property-removed Control", "response-required-property-removed ControlCatalog",
}

type scenario struct {
	id, expected string
	mutated      bool
	allow        []byte
}

func scenarios(clean, old []byte) []scenario {
	nine := []byte(strings.TrimSpace(string(clean)) + "\n" + strings.Join(removalPairs, "\n") + "\n")
	return []scenario{
		{"TC-001", "exit 0 with five exceptions", false, clean},
		{"TC-002", "exit 1 with 70 unused pairs", false, old},
		{"TC-003", "exit 1 with four objective removals", true, clean},
		{"TC-004", "exit 1 with 66 unused pairs and four removals masked", true, old},
		{"TC-005-before", "exit 1 with four unused pairs", false, nine},
		{"TC-005", "exit 0 with four removals masked", true, nine},
	}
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
	case "TC-005-before":
		pass = r.Exit == 1 && r.Entries == 9 && inUnused && !finished && slices.Equal(unused, removalPairs) && len(breaks) == 0
		r.Advice = "Remove the four unused Control and ControlCatalog exceptions."
	case "TC-005":
		pass = r.Exit == 0 && r.Entries == 9 && !inUnused && !finished && len(breaks) == 0
		r.Advice = "Hold despite exit 0. Remove the four unapproved pairs and repeat the comparison."
	case "TC-002", "TC-004":
		// Removing objective activates four previously unused exceptions.
		// Check their identities, not just the resulting count.
		used := slices.Clone(clean)
		if r.ID == "TC-004" {
			used = append(used, removalPairs...)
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

// Assess the submitted input separately from the test of detector behavior.
func (r *result) assess(submitted, approved []string) {
	r.Unapproved = 0
	for _, pair := range submitted {
		if !slices.Contains(approved, pair) {
			r.Unapproved++
		}
	}
	r.UnusedCheck, r.ScopeCheck = g.Passed, g.Passed
	if r.Status != "Passed" {
		r.UnusedCheck, r.ScopeCheck = g.NeedsReview, g.NeedsReview
	} else {
		if r.Unused > 0 {
			r.UnusedCheck = g.Failed
		}
		if r.Unapproved > 0 || r.Breaks > 0 {
			r.ScopeCheck = g.Failed
		}
	}
	r.Compliance = g.UpdateAggregateResult(r.UnusedCheck, r.ScopeCheck)
	r.Release = "Hold"
	if r.Compliance == g.Passed && r.Exit == 0 {
		r.Release = "Allow"
	}
}

func checkerArgs(id string) []string {
	return []string{"breaking-check", "--schema", ".", "--base", "../openapi.yaml", "--allow", "../../evidence/" + id + "/allowlist.txt"}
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
	diff, err := git(work, "diff", "--no-color", "--no-ext-diff", "--abbrev=7", "--unified=3")
	if err != nil {
		return err
	}
	if src != sourceRev || oldSrc != historicalRev || digest(base) != baseHash || digest(clean) != cleanHash || digest(old) != oldHash || digest([]byte(diff+"\n")) != patchDigest {
		return fmt.Errorf("unexpected source, baseline, allowlist or deletion patch")
	}
	report := run{Source: src, HistoricalSource: oldSrc, Baseline: "v1.6.0", BaselineSHA256: digest(base), Inputs: m.Inputs, SDKSchema: g.SchemaVersion}
	for _, tc := range scenarios(clean, old) {
		cwd := schema
		dir := "evidence/" + tc.id
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		var patchHash string
		if tc.mutated {
			cwd = work
			patchHash = digest([]byte(diff + "\n"))
			if err := os.WriteFile(dir+"/change.patch", []byte(diff+"\n"), 0644); err != nil {
				return err
			}
		}
		if err := os.WriteFile(dir+"/allowlist.txt", tc.allow, 0644); err != nil {
			return err
		}
		args := checkerArgs(tc.id)
		cmd := exec.Command("../checker", args...)
		cmd.Dir = cwd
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
		abs, err := filepath.Abs(cwd)
		if err != nil {
			return err
		}
		log := strings.ReplaceAll(string(out), abs+"/", "./")
		if err = os.WriteFile(dir+"/check.log", []byte(log), 0644); err != nil {
			return err
		}
		r.LogSHA256 = digest([]byte(log))
		r.judge(log, pairs(clean), pairs(old))
		r.assess(pairs(tc.allow), pairs(clean))
		fmt.Printf("%s expected %s | observed %s | test %s | policy %v | %s (%s)\n", r.ID, r.Expected, r.Actual, r.Status, r.Compliance, r.Release, dir)
		report.Cases = append(report.Cases, r)
	}
	return publish(m, report)
}

func runCLI() error {
	if len(os.Args) == 3 && os.Args[1] == "check-log" {
		return verifyLog(os.Args[2])
	}
	m, err := readModel()
	if err != nil {
		return err
	}
	if len(os.Args) == 3 && os.Args[1] == "gate" {
		return gate(m, os.Args[2])
	}
	fmt.Printf("SDK %s schema: loaded guidance, risk, controls and policy. References verified.\n", g.SchemaVersion)
	for _, c := range m.Catalog.Controls {
		fmt.Printf("%s → %s → %s\n", m.Policy.Title, c.Id, c.AssessmentRequirements[0].Text)
	}
	if len(os.Args) == 2 && os.Args[1] == "inspect" {
		return nil
	}
	if len(os.Args) == 3 && os.Args[1] == "evaluate" {
		return evaluate(m, os.Args[2])
	}
	return fmt.Errorf("use evaluator inspect, evaluator gate CASE, evaluator check-log FILE or make evaluate")
}

func main() {
	if err := runCLI(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
