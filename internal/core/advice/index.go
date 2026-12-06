// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The index rule: a full scan of a large table, narrowed by a selective filter.

package advice

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

const (
	// MinRows is the smallest table an index is worth proposing for.
	MinRows = 10_000
	// MaxShare is the largest share of a table a filter can keep and still
	// be worth an index: past it a scan is what the planner should choose.
	MaxShare = 0.2
)

// indexRule proposes an index for each full scan of a large table whose
// filter keeps a small share of it.
func indexRule(s subject) []Recommendation {
	if s.q.Driver == "clickhouse" || s.q.Driver == "duckdb" {
		return nil
	}
	var out []Recommendation
	for _, n := range s.plan.Nodes {
		if !n.Full || n.Table == "" {
			continue
		}
		t, ok := s.table(n.Table)
		if !ok {
			continue
		}
		if r, ok := indexFor(s, n, t); ok {
			out = append(out, r)
		}
	}
	return out
}

func indexFor(s subject, n workload.Node, t workload.Table) (Recommendation, bool) {
	fs := s.on(t)
	if len(fs) == 0 {
		return Recommendation{}, false
	}
	ev := []Check{{Name: "Full scan", Passed: true,
		Detail: fmt.Sprintf("%s reads every row of %s (%s).", n.Op, t.Name, rows(t.Rows))}}
	big := t.Rows >= MinRows
	ev = append(ev, Check{Name: "Table is large", Passed: big, Detail: fmt.Sprintf("%s rows; an index pays from %s.", rows(t.Rows), rows(MinRows))})
	share, how := selectivity(n, t, fs)
	ev = append(ev, Check{Name: "Filter is selective", Passed: share <= MaxShare,
		Detail: fmt.Sprintf("Keeps about %s of the rows (%s).", percent(share), how)})
	if !big || share > MaxShare {
		return Recommendation{}, false
	}
	cols, include := pick(s, t, fs)
	if ix, ok := covering(t, cols); ok {
		ev = append(ev, Check{Name: "No usable index", Passed: false,
			Detail: fmt.Sprintf("%s already starts with %s, and the planner did not use it.", ix.Name, cols[0])})
		return Recommendation{}, false
	}
	ev = append(ev, Check{Name: "No usable index", Passed: true,
		Detail: fmt.Sprintf("No index on %s starts with %s.", t.Name, cols[0])})
	fix := createIndex(s.q.Driver, t.Schema, t.Name, cols, include)
	title := fmt.Sprintf("Index %s on (%s)", t.Name, strings.Join(cols, ", "))
	return s.recommend(Index, t.Name, title, ev, fix, s.q.P95MS*min(max(share*3, 0.05), 1)), true
}

/*
selectivity is the share of the table the filter keeps, and how it was known:
the planner's own estimate of the scan's output where it gave one, otherwise
one over the most selective equality column's distinct values.
*/
func selectivity(n workload.Node, t workload.Table, fs []filter) (float64, string) {
	if n.Rows > 0 && t.Rows > 0 {
		share := n.Rows / float64(t.Rows)
		if n.Examined > 0 && share > 0.099 && share < 0.101 {
			// MySQL's guess for a column it has no histogram of.
			return share, "MySQL's default guess with no histogram on the column; ANALYZE TABLE … UPDATE HISTOGRAM would measure it"
		}
		return share, "the planner's estimate"
	}
	best := 0.0
	for _, f := range fs {
		if d := distinct(t, f.Column); f.equality() && d > best {
			best = d
		}
	}
	if best > 0 {
		return 1 / best, "distinct values in the statistics"
	}
	return 1, "no estimate"
}

/*
pick orders an index's columns: equality columns first, the most selective of
them leading, then one range column, which ends what an index can seek on.
SQL Server's own suggestion is taken when it made one for this table.
*/
func pick(s subject, t workload.Table, fs []filter) ([]string, []string) {
	for _, m := range s.plan.Missing {
		if strings.EqualFold(m.Table, t.Name) && len(m.Equality)+len(m.Inequality) > 0 {
			return append(append([]string{}, m.Equality...), m.Inequality...), m.Include
		}
	}
	var eq []string
	var rng string
	for _, f := range fs {
		switch {
		case f.Func != "":
		case f.equality() && !contains(eq, f.Column):
			eq = append(eq, f.Column)
		case f.ranged() && rng == "":
			rng = f.Column
		}
	}
	sort.SliceStable(eq, func(i, j int) bool { return distinct(t, eq[i]) > distinct(t, eq[j]) })
	if rng != "" && !contains(eq, rng) {
		eq = append(eq, rng)
	}
	if len(eq) == 0 && len(fs) > 0 {
		eq = []string{fs[0].Column}
	}
	return eq, nil
}

// covering is an index whose first column is the proposed one's.
func covering(t workload.Table, cols []string) (workload.Index, bool) {
	for _, ix := range t.Indexes {
		if len(ix.Columns) > 0 && strings.EqualFold(ix.Columns[0], cols[0]) {
			return ix, true
		}
	}
	return workload.Index{}, false
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if strings.EqualFold(s, v) {
			return true
		}
	}
	return false
}

func rows(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return fmt.Sprintf("%.1fB", float64(n)/1e9)
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 10_000:
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprint(n)
}

func percent(share float64) string {
	if share < 0.001 {
		return "less than 0.1%"
	}
	return fmt.Sprintf("%.1f%%", share*100)
}
