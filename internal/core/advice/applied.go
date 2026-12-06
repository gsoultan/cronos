// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A fix that was made, and what the queries it was for did before and after.

package advice

import (
	"time"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// How a fix was made.
const (
	// ByCronos is a fix Cronos ran on the database, where it was allowed to.
	ByCronos = "cronos"
	// ByHand is a fix somebody ran themselves and told Cronos about.
	ByHand = "hand"
)

// What became of a fix Cronos was asked to run.
const (
	Running = "running"
	Done    = "applied"
	Failed  = "failed"
)

/*
Applied is a fix that was made: what it was, on which database, for which
projects' statements, and how those statements ran before it and since.

Baseline is what each statement had already run in the hour the fix was
made, by workload.StatementID, so that hour's earlier runs are taken out of
the measurement after it: the store keeps hours, and a fix made at ten past
is not ten past's to judge. It is kept and never sent.

Known is, for a summary, every statement its reports had run before it was
made: a report pointed at the summary runs new statements, and those are what
After measures. Kept and never sent, like Baseline.
*/
type Applied struct {
	Org      string                     `json:"-"`
	ID       string                     `json:"id"`
	Kind     Kind                       `json:"kind"`
	Title    string                     `json:"title"`
	Database string                     `json:"database"`
	SQL      string                     `json:"sql"`
	Projects []Share                    `json:"projects"`
	Others   int                        `json:"otherProjects,omitempty"`
	How      string                     `json:"how"`
	By       string                     `json:"by"`
	At       time.Time                  `json:"at"`
	Status   string                     `json:"status"`
	Error    string                     `json:"error,omitempty"`
	Before   Saving                     `json:"before"`
	After    *Measure                   `json:"after,omitempty"`
	Baseline map[string]workload.Rollup `json:"baseline,omitempty"`
	Known    []string                   `json:"known,omitempty"`
}

// Measure is how the fix's statements have run since it was made.
type Measure struct {
	Runs  int64   `json:"runs"`
	P95MS float64 `json:"p95Ms"`
	// MSPerWeek is the time given back a week at that pace: the runs a week
	// it was costing, times what each run no longer takes.
	MSPerWeek float64 `json:"msPerWeek"`
}

// Made records r as made, by whom and how, with the baseline its measurement
// starts from.
func Made(r Recommendation, how, by string, at time.Time, baseline map[string]workload.Rollup) Applied {
	status := Done
	if how == ByCronos {
		status = Running
	}
	return Applied{ID: r.ID, Kind: r.Kind, Title: r.Title, Database: r.Database, SQL: r.Fix.SQL,
		Projects: r.Projects, How: how, By: by, At: at, Status: status, Before: r.Saving, Baseline: baseline}
}

// Statements is each statement the fix was for, by workload.StatementID.
func (a Applied) Statements() []string {
	var out []string
	for _, s := range a.Projects {
		for _, fp := range s.Statements {
			out = append(out, workload.StatementID(s.Project, s.Source, fp))
		}
	}
	return out
}

/*
Measured sets Before from the shares a reader sees and After from how their
statements have run since: rollups are the organization's from the fix's hour
on, and each statement's baseline is taken out of its own.
*/
func (a *Applied) Measured(rollups []workload.Rollup) {
	for i, s := range a.Projects {
		if i == 0 {
			a.Before = s.Saving
		} else {
			a.Before.add(s.Saving)
		}
	}
	mine := a.measures()
	since := a.At.Truncate(time.Hour)
	var total workload.Rollup
	per := map[string]*workload.Rollup{}
	for _, r := range rollups {
		id := workload.StatementID(r.Project, r.Source, r.Fingerprint)
		if !mine(id, r) || r.Hour.Before(since) {
			continue
		}
		if per[id] == nil {
			per[id] = &workload.Rollup{}
		}
		per[id].Merge(r)
	}
	for id, r := range per {
		r.Less(a.Baseline[id])
		total.Merge(*r)
	}
	if total.Runs <= 0 {
		return
	}
	p95 := total.Quantile(0.95)
	a.After = &Measure{Runs: total.Runs, P95MS: p95,
		MSPerWeek: a.Before.RunsPerWeek * max(a.Before.P95MS-p95, 0)}
}

// AppliedWithin keeps what a reader whose projects are given may see, as
// Within does for recommendations: their shares, a count of the rest, and
// nothing that touches none of their projects. Nil projects is everything.
func AppliedWithin(list []Applied, projects []string) []Applied {
	if projects == nil {
		return list
	}
	var out []Applied
	for _, a := range list {
		var mine []Share
		others := map[string]bool{}
		for _, s := range a.Projects {
			if contains(projects, s.Project) {
				mine = append(mine, s)
			} else {
				others[s.Project] = true
			}
		}
		if len(mine) == 0 {
			continue
		}
		a.Projects, a.Others = mine, len(others)
		out = append(out, a)
	}
	return out
}
