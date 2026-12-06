// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The partition rules: a large table read by date range that is not split, and
// a split table whose queries never skip a partition.

package advice

import (
	"fmt"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// MinPartitionRows is the smallest table worth partitioning.
const MinPartitionRows = 1_000_000

// partitionRule proposes partitioning a large table by month when the
// statement reads it by a date range, and flags a partitioned table whose
// statement filters on nothing it is partitioned by.
func partitionRule(s subject) []Recommendation {
	var out []Recommendation
	for _, t := range s.plan.Tables {
		if t.Rows < MinPartitionRows {
			continue
		}
		if partitioned(t) {
			if r, ok := notPruning(s, t); ok {
				out = append(out, r)
			}
			continue
		}
		if r, ok := proposePartition(s, t); ok {
			out = append(out, r)
		}
	}
	return out
}

func partitioned(t workload.Table) bool { return t.PartitionKey != "" && t.Partitions > 1 }

func proposePartition(s subject, t workload.Table) (Recommendation, bool) {
	var col workload.Column
	for _, f := range s.on(t) {
		if c, ok := column(t, f.Column); ok && f.ranged() && f.Func == "" && temporal(c) {
			col = c
			break
		}
	}
	script, ok := partitionScript(s.q.Driver, t, col.Name, col.Type)
	if col.Name == "" || !ok {
		return Recommendation{}, false
	}
	ev := []Check{
		{Name: "Table is large", Passed: true, Detail: fmt.Sprintf("%s rows; partitioning pays from %s.", rows(t.Rows), rows(MinPartitionRows))},
		{Name: "Read by a date range", Passed: true, Detail: fmt.Sprintf("The statement narrows %s by a range on %s.", t.Name, col.Name)},
		{Name: "Not partitioned", Passed: true, Detail: "Every run reads the whole table, whatever range it asks for."},
		{Name: "Grain", Passed: true, Detail: "By month: few enough partitions for years of data. Cronos keeps no filter values, so the grain follows the table's size, not the ranges asked for."},
	}
	script.Script = true
	return s.recommend(Partition, t.Name, fmt.Sprintf("Partition %s by month of %s", t.Name, col.Name), ev, script, s.q.P95MS*0.5), true
}

func notPruning(s subject, t workload.Table) (Recommendation, bool) {
	keys := keyColumns(t.PartitionKey)
	for _, f := range s.on(t) {
		if contains(keys, f.Column) && f.Func == "" {
			return Recommendation{}, false
		}
	}
	ev := []Check{
		{Name: "Partitioned", Passed: true, Detail: fmt.Sprintf("%s is split into %d partitions by %s.", t.Name, t.Partitions, t.PartitionKey)},
		{Name: "No partition skipped", Passed: true, Detail: "The statement does not filter on the partition column, so it reads every partition."},
	}
	fix := Fix{Notes: []string{
		fmt.Sprintf("Give the report a filter on %v — a date range by default — so each run reads only the partitions it needs.", keys),
		"If reports never filter on it, the table is partitioned by the wrong column: partition by the one they do filter on."}}
	return s.recommend(Partition, t.Name, "Queries on "+t.Name+" read every partition", ev, fix, 0), true
}
