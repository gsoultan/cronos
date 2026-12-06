// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// ClickHouse rules: a filter the sort key cannot skip on, and too many parts.

package advice

import (
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

const (
	// MaxPartsPerPartition is where merges are falling behind inserts.
	MaxPartsPerPartition = 100
	// MinGranules is the smallest read worth a skip index.
	MinGranules = 64
)

// clickhouseRule proposes a data-skipping index for a read that selected
// nearly every granule while filtering on a column outside the sort key, and
// flags a table whose parts are not being merged.
func clickhouseRule(s subject) []Recommendation {
	if s.q.Driver != "clickhouse" {
		return nil
	}
	var out []Recommendation
	for _, n := range s.plan.Nodes {
		t, ok := s.table(n.Table)
		if !ok || !strings.HasPrefix(n.Op, "ReadFrom") {
			continue
		}
		if r, ok := skipIndex(s, n, t); ok {
			out = append(out, r)
		}
		if r, ok := tooManyParts(s, t); ok {
			out = append(out, r)
		}
	}
	return out
}

func skipIndex(s subject, n workload.Node, t workload.Table) (Recommendation, bool) {
	if n.GranulesTotal < MinGranules || float64(n.GranulesRead) < 0.8*float64(n.GranulesTotal) {
		return Recommendation{}, false
	}
	sortKey := keyColumns(t.SortKey)
	var col workload.Column
	for _, f := range s.on(t) {
		if c, ok := column(t, f.Column); ok && f.Func == "" && !contains(sortKey, c.Name) {
			col = c
			break
		}
	}
	if col.Name == "" {
		return Recommendation{}, false
	}
	share := float64(n.GranulesRead) / float64(n.GranulesTotal)
	ev := []Check{
		{Name: "Reads nearly every granule", Passed: true, Detail: fmt.Sprintf("%d of %d granules read.", n.GranulesRead, n.GranulesTotal)},
		{Name: "Filter misses the sort key", Passed: true, Detail: fmt.Sprintf("Filters on %s; the table is ordered by (%s).", col.Name, t.SortKey)},
	}
	if ix, ok := covering(t, []string{col.Name}); ok {
		ev = append(ev, Check{Name: "A skip index does not help", Passed: true,
			Detail: fmt.Sprintf("%s exists on %s, yet nearly every granule is read: its values are spread through every granule.", ix.Name, col.Name)})
		title := fmt.Sprintf("Projection of %s ordered by %s", t.Name, col.Name)
		return s.recommend(Index, t.Name, title, ev, projection(t, col.Name), s.q.P95MS*0.1), true
	}
	kind := "bloom_filter"
	if temporal(col) || numeric(col) {
		kind = "minmax"
	}
	name, on := quote("clickhouse", indexName(t.Name, col.Name)), qualified("clickhouse", t.Schema, t.Name)
	fix := Fix{SQL: fmt.Sprintf("ALTER TABLE %s ADD INDEX %s %s TYPE %s GRANULARITY 4;\nALTER TABLE %s MATERIALIZE INDEX %s;",
		on, name, quote("clickhouse", col.Name), kind, on, name), Online: true,
		Notes: []string{"MATERIALIZE builds the index for existing parts in the background; new parts get it as they are written.",
			"A skip index helps only where values cluster in the table's order. If it does not, Cronos will say so and propose a projection."}}
	title := fmt.Sprintf("Skip index on %s.%s", t.Name, col.Name)
	return s.recommend(Index, t.Name, title, ev, fix, s.q.P95MS*min(max(share/3, 0.1), 1)), true
}

// projection keeps a second copy of the table's parts ordered by col, which
// the planner reads instead whenever a query filters on col.
func projection(t workload.Table, col string) Fix {
	on, p := qualified("clickhouse", t.Schema, t.Name), quote("clickhouse", "p_"+col)
	return Fix{SQL: fmt.Sprintf("ALTER TABLE %s ADD PROJECTION %s (SELECT * ORDER BY %s);\nALTER TABLE %s MATERIALIZE PROJECTION %s;",
		on, p, quote("clickhouse", col), on, p), Online: true,
		Notes: []string{"A projection stores the table a second time in another order: the disk it takes is the table's size again.",
			"MATERIALIZE builds it for existing parts in the background; queries use it as soon as it is there."}}
}

func tooManyParts(s subject, t workload.Table) (Recommendation, bool) {
	per := float64(t.Parts) / float64(max(t.Partitions, 1))
	if per <= MaxPartsPerPartition {
		return Recommendation{}, false
	}
	ev := []Check{{Name: "Parts per partition", Passed: true,
		Detail: fmt.Sprintf("%d active parts in %d partitions, %.0f each; merges are not keeping up.", t.Parts, t.Partitions, per)}}
	fix := Fix{Notes: []string{
		"Insert in larger batches — thousands of rows at a time, not a few — or turn on async_insert.",
		"OPTIMIZE TABLE … FINAL merges now, but rewrites the whole table; run it only in a quiet hour."}}
	return s.recommend(Parts, t.Name, "Too many parts in "+t.Name, ev, fix, 0), true
}

// keyColumns are the bare columns of a ClickHouse key expression:
// "customer_id, toDate(ordered_at)" is customer_id and ordered_at.
func keyColumns(key string) []string {
	var out []string
	for _, f := range filters("select 1 where " + strings.ReplaceAll(key, ",", " = ? and ") + " = ?") {
		out = append(out, f.Column)
	}
	return out
}

func numeric(c workload.Column) bool {
	t := strings.ToLower(c.Type)
	for _, p := range []string{"int", "float", "decimal", "numeric", "double", "real"} {
		if strings.Contains(t, p) {
			return true
		}
	}
	return false
}
