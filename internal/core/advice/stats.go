// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The statistics rule: a planner working from old numbers, or plainly wrong ones.

package advice

import (
	"fmt"
	"time"
)

// StaleAfter is how old statistics are before they are worth gathering again.
const StaleAfter = 7 * 24 * time.Hour

// statsRule proposes gathering statistics on a table last analyzed long ago,
// or never, or whose plan expected far fewer or more rows than runs return.
func statsRule(s subject) []Recommendation {
	switch s.q.Driver {
	case "postgres", "pgx", "mysql", "sqlserver", "mssql":
	default:
		return nil
	}
	var out []Recommendation
	for _, t := range s.plan.Tables {
		var ev []Check
		if t.Analyzed != nil && s.now.Now.Sub(*t.Analyzed) > StaleAfter {
			ev = append(ev, Check{Name: "Statistics are old", Passed: true,
				Detail: fmt.Sprintf("%s was last analyzed %s ago.", t.Name, s.now.Now.Sub(*t.Analyzed).Round(time.Hour))})
		}
		if t.Analyzed == nil && t.Rows >= MinRows && (s.q.Driver == "postgres" || s.q.Driver == "pgx") {
			ev = append(ev, Check{Name: "Statistics are missing", Passed: true,
				Detail: fmt.Sprintf("%s has never been analyzed.", t.Name)})
		}
		if c, ok := misestimate(s); ok && len(s.plan.Tables) == 1 {
			ev = append(ev, c)
		}
		if len(ev) == 0 || t.Rows < MinRows {
			continue
		}
		fix := Fix{SQL: analyze(s.q.Driver, t.Schema, t.Name), Online: true,
			Notes: []string{"Reads a sample of the table; it does not block reads or writes."}}
		out = append(out, s.recommend(Statistics, t.Name, "Refresh statistics on "+t.Name, ev, fix, 0))
	}
	return out
}

// misestimate compares the rows the plan's last step expected with the rows
// runs actually returned, past a factor of ten either way.
func misestimate(s subject) (Check, bool) {
	if len(s.plan.Nodes) == 0 || s.q.RowsPerRun < 100 {
		return Check{}, false
	}
	expected := s.plan.Nodes[0].Rows
	if expected <= 0 {
		return Check{}, false
	}
	ratio := s.q.RowsPerRun / expected
	if ratio < 10 && ratio > 0.1 {
		return Check{}, false
	}
	return Check{Name: "Estimates are off", Passed: true,
		Detail: fmt.Sprintf("The plan expected %.0f rows; runs return %.0f on average.", expected, s.q.RowsPerRun)}, true
}
