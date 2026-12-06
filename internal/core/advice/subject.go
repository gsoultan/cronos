// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// subject is one statement under audit: its cost, its plan and its filters.

package advice

import (
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// subject is one statement under audit, with everything a rule asks of it.
type subject struct {
	q       workload.Query
	plan    workload.Inspection
	filters []filter
	weekly  float64
	now     Input
}

func (s subject) table(name string) (workload.Table, bool) {
	for _, t := range s.plan.Tables {
		if strings.EqualFold(t.Name, name) {
			return t, true
		}
	}
	return workload.Table{}, false
}

// on are the filters on columns table has. A table whose columns the
// database did not list takes every filter.
func (s subject) on(t workload.Table) []filter {
	if len(t.Columns) == 0 {
		return s.filters
	}
	var out []filter
	for _, f := range s.filters {
		if _, ok := column(t, f.Column); ok {
			out = append(out, f)
		}
	}
	return out
}

func column(t workload.Table, name string) (workload.Column, bool) {
	for _, c := range t.Columns {
		if strings.EqualFold(c.Name, name) {
			return c, true
		}
	}
	return workload.Column{}, false
}

// temporal says a column holds dates or times, by its type's name.
func temporal(c workload.Column) bool {
	t := strings.ToLower(c.Type)
	return strings.Contains(t, "date") || strings.Contains(t, "time")
}

// distinct is the number of distinct values the planner expects in a
// column, turning Postgres's negative fractions into a count. Zero is unknown.
func distinct(t workload.Table, col string) float64 {
	c, ok := column(t, col)
	if !ok || c.Distinct == 0 {
		return 0
	}
	if c.Distinct < 0 {
		return -c.Distinct * float64(t.Rows)
	}
	return c.Distinct
}

// recommend is a recommendation about this statement, its saving worked out
// from predicted, the time each run should take after the fix.
func (s subject) recommend(kind Kind, table, title string, evidence []Check, fix Fix, predicted float64) Recommendation {
	sv := Saving{RunsPerWeek: s.weekly, P95MS: s.q.P95MS, PredictedMS: predicted, Estimated: true}
	if predicted > 0 && predicted < s.q.P95MS {
		sv.MSPerWeek = s.weekly * (s.q.P95MS - predicted)
	} else {
		sv.PredictedMS = s.q.P95MS
	}
	return Recommendation{Kind: kind, Title: title, Project: s.q.Project, Source: s.q.Source,
		Driver: s.q.Driver, Table: table, Statements: []string{s.q.Fingerprint},
		Reports: s.q.Reports, Evidence: evidence, Fix: fix, Saving: sv}
}
