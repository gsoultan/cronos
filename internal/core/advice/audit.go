// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Audit runs every rule over every statement and merges what they find.

package advice

import (
	"fmt"
	"sort"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// rule finds what is wrong with one statement.
type rule func(subject) []Recommendation

var rules = []rule{indexRule, clickhouseRule, wrappedRule, implicitRule, statsRule, partitionRule, limitsRule, summaryRule}

/*
Audit runs every rule over every statement in the window and merges what they
find: one recommendation per change, naming each statement it helps, with
their savings added. Costliest first, by the time each gives back a week.

A statement with no plan yet — it has never run slowly, or its plan could not
be read — gets only the rules that need none.
*/
func Audit(in Input) []Recommendation {
	plans := in.plans()
	byID := map[string]*Recommendation{}
	var order []string
	for _, q := range in.Queries {
		s := subject{q: q, filters: filters(q.SQL), now: in, weekly: weekly(q, in.Days)}
		s.plan = plans[workload.StatementID(q.Project, q.Source, q.Fingerprint)]
		if s.plan.Error != "" {
			s.plan = workload.Inspection{}
		}
		for _, r := range rules {
			for _, rec := range r(s) {
				rec.ID = id(rec)
				if cur, ok := byID[rec.ID]; ok {
					cur.merge(rec)
					continue
				}
				c := rec
				byID[rec.ID], order = &c, append(order, rec.ID)
			}
		}
	}
	out := make([]Recommendation, 0, len(order))
	for _, k := range order {
		r := byID[k]
		if r.Severity == "" {
			r.Severity = severity(r.Saving.MSPerWeek)
		}
		out = append(out, *r)
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) > rank(out[j]) })
	return out
}

func weekly(q workload.Query, days int) float64 {
	if days <= 0 {
		days = 7
	}
	return float64(q.Runs) * 7 / float64(days)
}

// id is the same for the same change, whichever statement found it.
func id(r Recommendation) string {
	key := fmt.Sprintf("%s|%s|%s|%s|%s|%s", r.Kind, r.Project, r.Source, r.Table, r.Title, r.Fix.SQL)
	return fmt.Sprintf("%08x", fnv(key))
}

func (r *Recommendation) merge(o Recommendation) {
	r.Statements = append(r.Statements, o.Statements...)
	for _, rep := range o.Reports {
		if !contains(r.Reports, rep) {
			r.Reports = append(r.Reports, rep)
		}
	}
	r.Saving.add(o.Saving)
	if o.Severity == High {
		r.Severity = High
	}
}

// severity is how much a week's saving matters: an hour or more is high,
// five minutes or more medium.
func severity(msPerWeek float64) Severity {
	switch {
	case msPerWeek >= 3_600_000:
		return High
	case msPerWeek >= 300_000:
		return Medium
	}
	return Low
}

func rank(r Recommendation) float64 {
	base := map[Severity]float64{High: 2e12, Medium: 1e12}[r.Severity]
	return base + r.Saving.MSPerWeek
}
