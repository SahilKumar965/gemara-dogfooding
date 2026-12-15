// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"
	"slices"

	g "github.com/gemaraproj/go-gemara"
)

type artifact struct {
	ID, Version, SHA256 string
}

type model struct {
	Inputs   map[string]artifact
	Catalog  g.ControlCatalog
	Policy   g.Policy
	Guidance g.GuidanceCatalog
	Risk     g.RiskCatalog
}

func load[T any](name string, dst *T, meta *g.Metadata, inputs map[string]artifact) error {
	b, err := os.ReadFile("artifacts/" + name + ".yaml")
	if err != nil {
		return err
	}
	v, err := g.Decode[T](b)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	*dst = *v
	inputs[name] = artifact{meta.Id, meta.Version, digest(b)}
	return nil
}

func readModel() (model, error) {
	m := model{Inputs: make(map[string]artifact)}
	if err := load("control-catalog", &m.Catalog, &m.Catalog.Metadata, m.Inputs); err != nil {
		return m, err
	}
	if err := load("policy", &m.Policy, &m.Policy.Metadata, m.Inputs); err != nil {
		return m, err
	}
	if err := load("guidance", &m.Guidance, &m.Guidance.Metadata, m.Inputs); err != nil {
		return m, err
	}
	if err := load("risk", &m.Risk, &m.Risk.Metadata, m.Inputs); err != nil {
		return m, err
	}
	return m, m.check()
}

func declared(from, to g.Metadata, title string) bool {
	matches := 0
	for _, ref := range from.MappingReferences {
		if ref.Id == to.Id {
			if ref.Version != to.Version || ref.Title != title {
				return false
			}
			matches++
		}
	}
	return matches == 1
}

// A new requirement or policy revision needs an explicit evaluator review.
type binding struct{ control, requirement, plan, method, risk, guideline, text string }

var bindings = []binding{
	{"GEM-BC-001", "GEM-BC-001-AR01", "PLAN-01", "breaking-check", "R-01", "GL-01", "Every allowlist entry MUST match a detected breaking change."},
	{"GEM-BC-002", "GEM-BC-002-AR01", "PLAN-02", "approved-pairs", "R-02", "GL-02", "The candidate MUST use only the five approved RACI pairs and have no reported breaking changes."},
}

func (m model) check() error {
	c, p, r, h := m.Catalog, m.Policy, m.Risk, m.Guidance
	for id, meta := range map[string]g.Metadata{"BC-CONTROLS": c.Metadata, "BC-POLICY": p.Metadata, "BC-RISKS": r.Metadata, "BC-GUIDE": h.Metadata} {
		if meta.Id != id || meta.GemaraVersion != "1.6.0" || meta.Version != "1.1.0" {
			return fmt.Errorf("unsupported identity or version for %s", id)
		}
	}
	if len(p.Imports.Catalogs) != 1 || p.Imports.Catalogs[0].ReferenceId != c.Metadata.Id || len(p.Imports.Catalogs[0].Exclusions) != 0 || !declared(p.Metadata, c.Metadata, c.Title) || !declared(p.Metadata, r.Metadata, r.Title) || !declared(c.Metadata, h.Metadata, h.Title) {
		return fmt.Errorf("invalid imports or references")
	}
	if p.Adherence.NonCompliance != "Hold the release for unused or unapproved exceptions, breaking changes, or inconclusive evidence." {
		return fmt.Errorf("unsupported non-compliance rule")
	}
	plans, risks := p.Adherence.AssessmentPlans, p.Risks.Mitigated
	n := len(bindings)
	if len(plans) != n || len(c.Controls) != n || len(risks) != n || len(r.Risks) != n || len(h.Guidelines) != n {
		return fmt.Errorf("expected %d complete control mappings", n)
	}
	for i, b := range bindings {
		control, plan, risk := c.Controls[i], plans[i], risks[i].Risk
		if control.Id != b.control || control.State != g.LifecycleActive || len(control.AssessmentRequirements) != 1 {
			return fmt.Errorf("invalid control %s", b.control)
		}
		a := control.AssessmentRequirements[0]
		if a.Id != b.requirement || a.Text != b.text || a.State != g.LifecycleActive || !slices.Equal(a.Applicability, []string{"stable-schemas"}) || !slices.Equal(p.Scope.In.Technologies, a.Applicability) {
			return fmt.Errorf("unsupported requirement or scope for %s", b.requirement)
		}
		if plan.Id != b.plan || plan.RequirementId != a.Id || len(plan.EvaluationMethods) != 1 {
			return fmt.Errorf("invalid plan %s", b.plan)
		}
		method := plan.EvaluationMethods[0]
		if method.Id != b.method || method.Type != g.MethodBehavioral || method.Mode != g.ModeAutomated || !method.Required {
			return fmt.Errorf("unsupported method for %s", b.plan)
		}
		links := control.Guidelines
		if len(links) != 1 || len(links[0].Entries) != 1 || links[0].ReferenceId != h.Metadata.Id || links[0].Entries[0].ReferenceId != b.guideline || h.Guidelines[i].Id != b.guideline {
			return fmt.Errorf("broken guidance for %s", b.control)
		}
		if risk.ReferenceId != r.Metadata.Id || risk.EntryId != b.risk || r.Risks[i].Id != b.risk {
			return fmt.Errorf("invalid risk mapping for %s", b.control)
		}
	}
	return nil
}
