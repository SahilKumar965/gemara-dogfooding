// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"
	"slices"

	g "github.com/gemaraproj/go-gemara"
	"github.com/goccy/go-yaml"
)

type model struct {
	Catalog  g.ControlCatalog
	Policy   g.Policy
	Guidance g.GuidanceCatalog
	Risk     g.RiskCatalog
}

// SDK v0.13.0 expects inline contacts. CUE checks role bindings on the original.
// Only project the fields used by the evaluator. Never rewrite the policy.
func load[T any](name string, dst *T) error {
	b, err := os.ReadFile("artifacts/" + name + ".yaml")
	if err != nil {
		return err
	}
	if name == "policy" {
		var doc map[string]any
		if err = yaml.Unmarshal(b, &doc); err != nil {
			return err
		}
		delete(doc, "contacts")
		delete(doc, "stakeholders")
		b, err = yaml.Marshal(doc)
		if err != nil {
			return err
		}
	}
	v, err := g.Decode[T](b)
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	*dst = *v
	return nil
}

func readModel() (model, error) {
	var m model
	if err := load("control-catalog", &m.Catalog); err != nil {
		return m, err
	}
	if err := load("policy", &m.Policy); err != nil {
		return m, err
	}
	if err := load("guidance", &m.Guidance); err != nil {
		return m, err
	}
	if err := load("risk", &m.Risk); err != nil {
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

// The exercise deliberately models one control, one plan and one requirement.
func (m model) check() error {
	c, p, r, h := m.Catalog, m.Policy, m.Risk, m.Guidance
	if len(c.Controls) != 1 || c.Controls[0].Id != "GEM-BC-001" || len(c.Controls[0].AssessmentRequirements) != 1 {
		return fmt.Errorf("expected GEM-BC-001 with one requirement")
	}
	a := c.Controls[0].AssessmentRequirements[0]
	if len(p.Imports.Catalogs) != 1 || p.Imports.Catalogs[0].ReferenceId != c.Metadata.Id || len(p.Imports.Catalogs[0].Exclusions) != 0 || !declared(p.Metadata, c.Metadata, c.Title) {
		return fmt.Errorf("invalid catalog import")
	}
	plans := p.Adherence.AssessmentPlans
	if len(plans) != 1 || plans[0].RequirementId != a.Id || a.Id != "GEM-BC-001-AR01" || !slices.Equal(a.Applicability, []string{"stable-schemas"}) || !slices.Equal(p.Scope.In.Technologies, a.Applicability) {
		return fmt.Errorf("assessment plan or scope mismatch")
	}
	methods := plans[0].EvaluationMethods
	if len(methods) != 1 || methods[0].Id != "breaking-check" || methods[0].Type != g.MethodBehavioral || methods[0].Mode != g.ModeAutomated || !methods[0].Required {
		return fmt.Errorf("expected a required automated breaking-check")
	}
	if c.Controls[0].State != g.LifecycleActive || a.State != g.LifecycleActive {
		return fmt.Errorf("control and requirement must be active")
	}
	links := c.Controls[0].Guidelines
	if len(links) != 1 || len(links[0].Entries) != 1 || links[0].ReferenceId != h.Metadata.Id || len(h.Guidelines) != 1 || links[0].Entries[0].ReferenceId != h.Guidelines[0].Id || !declared(c.Metadata, h.Metadata, h.Title) {
		return fmt.Errorf("invalid guidance mapping")
	}
	risks := p.Risks.Mitigated
	if len(risks) != 1 || len(r.Risks) != 1 || risks[0].Risk.ReferenceId != r.Metadata.Id || risks[0].Risk.EntryId != r.Risks[0].Id || !declared(p.Metadata, r.Metadata, r.Title) {
		return fmt.Errorf("invalid risk mapping")
	}
	return nil
}
