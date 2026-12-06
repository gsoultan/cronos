// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Combining recommendations across projects that share a database, and
// narrowing them to what one reader may see.

package advice

import (
	"sort"
	"strings"
)

/*
Combine merges recommendations that make the same change to the same
physical database, whichever projects found them: an index on warehouse's
orders is one decision, and its saving is every project's that reads it.

locate names the database a project's source reads; empty means unknown, and
such a source is its own database. Combining never crosses organizations,
because one audit only ever holds one organization's statements.
*/
func Combine(recs []Recommendation, locate func(project, source string) string) []Recommendation {
	byKey := map[string]int{}
	var out []Recommendation
	for _, r := range recs {
		db := locate(r.Project, r.Source)
		if db == "" {
			db = r.Project + "/" + r.Source
		}
		share := Share{Project: r.Project, Source: r.Source, Statements: r.Statements, Reports: r.Reports, Saving: r.Saving, Moves: r.Moves}
		key := strings.Join([]string{db, string(r.Kind), r.Title, r.Fix.SQL}, "\x00")
		if i, ok := byKey[key]; ok {
			out[i].Projects = append(out[i].Projects, share)
			out[i].Severity = higher(out[i].Severity, r.Severity)
			continue
		}
		r.Database, r.Projects = db, []Share{share}
		r.ID = id(Recommendation{Kind: r.Kind, Title: r.Title, Table: db, Fix: r.Fix})
		byKey[key] = len(out)
		out = append(out, r)
	}
	for i := range out {
		out[i].sum()
	}
	sort.SliceStable(out, func(i, j int) bool { return rank(out[i]) > rank(out[j]) })
	return out
}

/*
Within keeps what a reader whose projects are given may see: recommendations
touching at least one of them, each with only their shares. The rest become a
count. Nil projects is the whole organization.
*/
func Within(recs []Recommendation, projects []string) []Recommendation {
	if projects == nil {
		return recs
	}
	var out []Recommendation
	for _, r := range recs {
		var mine []Share
		others := map[string]bool{}
		for _, s := range r.Projects {
			if contains(projects, s.Project) {
				mine = append(mine, s)
			} else {
				others[s.Project] = true
			}
		}
		if len(mine) == 0 {
			continue
		}
		r.Projects, r.OtherProjects = mine, len(others)
		r.sum()
		out = append(out, r)
	}
	return out
}

// sum sets the recommendation's own statements, reports and saving from its
// shares, so what it shows is always the total of what the reader can see.
func (r *Recommendation) sum() {
	r.Statements, r.Reports, r.Saving, r.Moves = nil, nil, Saving{}, nil
	for i, s := range r.Projects {
		r.Statements = append(r.Statements, s.Statements...)
		r.Moves = append(r.Moves, s.Moves...)
		for _, rep := range s.Reports {
			if !contains(r.Reports, rep) {
				r.Reports = append(r.Reports, rep)
			}
		}
		if i == 0 {
			r.Saving = s.Saving
			continue
		}
		r.Saving.add(s.Saving)
	}
	if len(r.Projects) > 0 {
		r.Project, r.Source = r.Projects[0].Project, r.Projects[0].Source
	}
}

func higher(a, b Severity) Severity {
	order := map[Severity]int{Low: 1, Medium: 2, High: 3}
	if order[b] > order[a] {
		return b
	}
	return a
}
