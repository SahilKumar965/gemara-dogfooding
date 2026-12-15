// SPDX-License-Identifier: Apache-2.0
package main

import (
	"fmt"
	"os"

	g "github.com/gemaraproj/go-gemara"
)

// checkRollup checks internal consistency independently of the detector tests.
// A consistent failure is a valid record of a policy violation.
func checkRollup(log *g.EvaluationLog) error {
	if log == nil || log.Metadata.Type != g.EvaluationLogArtifact || len(log.Evaluations) == 0 {
		return fmt.Errorf("expected a nonempty EvaluationLog")
	}
	overall := g.NotRun
	for i, c := range log.Evaluations {
		if c == nil || len(c.AssessmentLogs) == 0 {
			return fmt.Errorf("missing assessments at control %d", i)
		}
		calculated := g.NotRun
		for _, a := range c.AssessmentLogs {
			if a == nil {
				return fmt.Errorf("missing assessment in %s", c.Control.EntryId)
			}
			calculated = g.UpdateAggregateResult(calculated, a.Result)
		}
		if calculated != c.Result {
			return fmt.Errorf("%s reports %v, assessments aggregate to %v", c.Control.EntryId, c.Result, calculated)
		}
		overall = g.UpdateAggregateResult(overall, calculated)
	}
	if log.Result != overall {
		return fmt.Errorf("log reports %v, controls aggregate to %v", log.Result, overall)
	}
	return nil
}

func verifyLog(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	log, err := g.Decode[g.EvaluationLog](data)
	if err != nil {
		return err
	}
	if err = checkRollup(log); err != nil {
		return err
	}
	fmt.Printf("Consistent EvaluationLog: %v across %d controls\n", log.Result, len(log.Evaluations))
	return nil
}
