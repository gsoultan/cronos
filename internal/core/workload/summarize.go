// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Summarize folds hourly rollups into one Query per statement, costliest first.

package workload

import (
	"slices"
	"sort"
)

// Summarize folds rollups into one Query per project, source and statement,
// ordered by the total time spent waiting on it.
func Summarize(rollups []Rollup, statements map[string]Statement) []Query {
	type id struct{ project, source, fp string }
	sums := map[id]*Rollup{}
	reports := map[id]map[string]bool{}
	origins := map[id]map[Origin]bool{}
	for _, r := range rollups {
		k := id{r.Project, r.Source, r.Fingerprint}
		if sums[k] == nil {
			sums[k] = &Rollup{Key: r.Key}
			reports[k] = map[string]bool{}
			origins[k] = map[Origin]bool{}
		}
		sums[k].Merge(r)
		if r.Report != "" {
			reports[k][r.Report] = true
		}
		origins[k][r.Origin] = true
	}
	out := make([]Query, 0, len(sums))
	for k, r := range sums {
		st := statements[StatementID(k.project, k.source, k.fp)]
		out = append(out, queryOf(*r, st, keys(reports[k]), keys(origins[k])))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TotalMS > out[j].TotalMS })
	return out
}

// StatementID is how Summarize looks a statement up.
func StatementID(project, source, fingerprint string) string {
	return project + "\x00" + source + "\x00" + fingerprint
}

func queryOf(r Rollup, st Statement, reports []string, origins []Origin) Query {
	q := Query{
		Fingerprint: r.Fingerprint, Project: r.Project, Source: r.Source,
		Driver: st.Driver, SQL: st.SQL, Reports: reports, Origins: origins,
		Runs: r.Runs, Failures: r.Failures, Timeouts: r.Timeouts, Capped: r.Capped,
		TotalMS: r.TotalMS, MeanMS: r.MeanMS(),
		P50MS: r.Quantile(0.5), P95MS: r.Quantile(0.95), MaxMS: r.MaxMS,
	}
	if r.Runs > 0 {
		q.RowsPerRun = float64(r.Rows) / float64(r.Runs)
	}
	return q
}

func keys[K ~string](m map[K]bool) []K {
	out := make([]K, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
