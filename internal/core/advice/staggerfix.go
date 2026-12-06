// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The recommendation a group of colliding schedules makes.

package advice

import (
	"fmt"
	"time"
)

// recommend is one recommendation per project in the group, alike but for
// each project's own schedules, so a reader of one project sees only the
// names of its own and the rest as a count.
func (g *group) recommend() []Recommendation {
	moves := g.moves()
	title := fmt.Sprintf("Stagger %d schedules starting at %s UTC", len(g.members), g.at.Format("15:04"))
	ev := g.evidence()
	fix := Fix{Notes: []string{
		"Change each schedule's cron to the time shown, in its own timezone. The first keeps its time; each next one starts once the one before is expected to be done, and at least five minutes later.",
		"A schedule whose cron is not a plain minute and hour is shown with how far to move it instead.",
		"If they must all deliver at the same moment, give them a worker of their own rather than moving them.",
	}}
	sev := Low
	if len(g.members) >= 5 || g.total() >= 300_000 {
		sev = Medium
	}
	byProject := map[string]*Recommendation{}
	var order []string
	for i, f := range g.members {
		r, ok := byProject[f.s.Project]
		if !ok {
			r = &Recommendation{Kind: Stagger, Severity: sev, Title: title, Project: f.s.Project,
				Source: f.source, Driver: f.driver, Evidence: ev, Fix: fix,
				Saving: Saving{Estimated: true}}
			byProject[f.s.Project], order = r, append(order, f.s.Project)
		}
		r.Statements = append(r.Statements, f.statements...)
		if !contains(r.Reports, f.s.Report) {
			r.Reports = append(r.Reports, f.s.Report)
		}
		r.Moves = append(r.Moves, moves[i])
		// Runs a week is each scheduled run that starts with the others.
		r.Saving.RunsPerWeek += float64(g.times)
	}
	out := make([]Recommendation, 0, len(order))
	for _, p := range order {
		out = append(out, *byProject[p])
	}
	return out
}

// evidence says what was found without naming any project's schedules, which
// a reader of another project may not see.
func (g *group) evidence() []Check {
	return []Check{
		{Name: "Start together", Passed: true, Detail: fmt.Sprintf(
			"%s from %s start in the same minute on this database, %s in the week ahead.",
			plural(len(g.members), "schedule", "schedules"), plural(g.projects(), "project", "projects"),
			plural(g.times, "time", "times"))},
		{Name: "Run long enough to matter", Passed: true, Detail: fmt.Sprintf(
			"Their reports' queries take about %s one after another; started at once, they wait on each other for the database's connections and disk.",
			(time.Duration(g.total()) * time.Millisecond).Round(time.Second))},
		{Name: "Measured, not guessed", Passed: true,
			Detail: "Each schedule has run in the window, so how long it takes is its own timing."},
	}
}
