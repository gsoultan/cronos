// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Speed works out how long a report takes to open, from its rollups and fixes.

package advice

import (
	"sort"

	"github.com/gsoultan/cronos/internal/core/workload"
)

/*
Speed is how long project's report takes to open, from the window's rollups
of it, and what recs would save.

Only the runs a reader waited for count: a schedule's runs are nobody's wait,
and would make a report opened once a day by a person look like one opened
every morning by a machine. Opens is the most any one block ran, as each open
runs every block once.
*/
func Speed(project, report string, days int, rollups []workload.Rollup, recs []Recommendation) ReportSpeed {
	out := ReportSpeed{Report: report, Project: project, Days: days, Blocks: blocks(project, report, rollups)}
	for i := range out.Blocks {
		out.Opens = max(out.Opens, out.Blocks[i].Runs)
	}
	for _, r := range recs {
		if f, ok := helps(r, project, out.Blocks); ok {
			out.Fixes = append(out.Fixes, f)
		}
	}
	for _, b := range out.Blocks {
		out.P95MS += b.P95MS
		out.PredictedMS += b.PredictedMS
	}
	sort.SliceStable(out.Fixes, func(i, j int) bool { return out.Fixes[i].SavingMS > out.Fixes[j].SavingMS })
	return out
}

func blocks(project, report string, rollups []workload.Rollup) []BlockSpeed {
	sums := map[string]*workload.Rollup{}
	fps := map[string][]string{}
	var order []string
	for _, r := range rollups {
		if r.Project != project || r.Report != report || r.Origin == workload.Schedule {
			continue
		}
		if sums[r.Block] == nil {
			sums[r.Block] = &workload.Rollup{Key: r.Key}
			order = append(order, r.Block)
		}
		sums[r.Block].Merge(r)
		if !contains(fps[r.Block], r.Fingerprint) {
			fps[r.Block] = append(fps[r.Block], r.Fingerprint)
		}
	}
	out := make([]BlockSpeed, 0, len(order))
	for _, b := range order {
		p95 := sums[b].Quantile(0.95)
		out = append(out, BlockSpeed{Block: b, Runs: sums[b].Runs, P95MS: p95, PredictedMS: p95, statements: fps[b]})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Block < out[j].Block })
	return out
}

// helps is r as a fix for the report's blocks, and marks those blocks with
// it, lowering their predicted p95 where it saves more than any fix before.
func helps(r Recommendation, project string, bs []BlockSpeed) (SpeedFix, bool) {
	mine := map[string]bool{}
	for _, s := range r.Projects {
		if s.Project == project {
			for _, fp := range s.Statements {
				mine[fp] = true
			}
		}
	}
	save := 0.0
	if r.Saving.PredictedMS > 0 && r.Saving.PredictedMS < r.Saving.P95MS {
		save = r.Saving.P95MS - r.Saving.PredictedMS
	}
	f := SpeedFix{ID: r.ID, Kind: r.Kind, Severity: r.Severity, Title: r.Title}
	for i := range bs {
		if !anyIn(bs[i].statements, mine) {
			continue
		}
		bs[i].Fixes = append(bs[i].Fixes, r.ID)
		cut := min(save, bs[i].P95MS)
		bs[i].PredictedMS = min(bs[i].PredictedMS, bs[i].P95MS-cut)
		f.SavingMS += cut
	}
	return f, touched(bs, r.ID)
}

func anyIn(fps []string, set map[string]bool) bool {
	for _, fp := range fps {
		if set[fp] {
			return true
		}
	}
	return false
}

func touched(bs []BlockSpeed, id string) bool {
	for _, b := range bs {
		if contains(b.Fixes, id) {
			return true
		}
	}
	return false
}
