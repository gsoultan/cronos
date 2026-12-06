// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The stagger rule: schedules that start in the same minute on one database.

package advice

import "github.com/gsoultan/cronos/internal/core/workload"

const (
	// staggerMany is how many schedules starting together on one database
	// are worth spreading out, however quick they are.
	staggerMany = 3
	// staggerLong is how long, in milliseconds, two or more schedules'
	// queries take together before two are worth spreading out.
	staggerLong = 30_000.0
	// staggerGap is the least time, in minutes, between two moved schedules.
	staggerGap = 5
)

// fired is one schedule's queries on one database, as the window measured them.
type fired struct {
	s          Scheduled
	db, source string
	driver     string
	ms         float64
	statements []string
}

/*
Spread finds schedules that start in the same minute and read the same
physical database, across every project in the organization, and proposes
spreading them out: the first keeps its time, and each next one starts once
the one before is expected to be done.

Only schedules that have run are counted: their queries' timings in the window
are what says how long each takes. A schedule reading two databases is
counted on each. One recommendation per project is returned, each with only
that project's schedules, for Combine to merge on the database.
*/
func Spread(schedules []Scheduled, queries []workload.Query, locate func(project, source string) string) []Recommendation {
	var out []Recommendation
	for _, g := range together(scheduledRuns(schedules, queries, locate)) {
		out = append(out, g.recommend()...)
	}
	return out
}

func scheduledRuns(schedules []Scheduled, queries []workload.Query, locate func(project, source string) string) []fired {
	var out []fired
	for _, s := range schedules {
		byDB := map[string]*fired{}
		var order []string
		for _, q := range queries {
			if q.Project != s.Project || !contains(q.Reports, s.Report) || !hasOrigin(q.Origins, workload.Schedule) {
				continue
			}
			db := locate(q.Project, q.Source)
			if db == "" {
				db = q.Project + "/" + q.Source
			}
			f, ok := byDB[db]
			if !ok {
				f = &fired{s: s, db: db, source: q.Source, driver: q.Driver}
				byDB[db], order = f, append(order, db)
			}
			f.ms += q.MeanMS
			f.statements = append(f.statements, q.Fingerprint)
		}
		for _, db := range order {
			out = append(out, *byDB[db])
		}
	}
	return out
}

func hasOrigin(in []workload.Origin, o workload.Origin) bool {
	for _, x := range in {
		if x == o {
			return true
		}
	}
	return false
}
