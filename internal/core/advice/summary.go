// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The summary rule: a report opened often that sums a large table to a few
// rows, which a summary kept in the database answers from far fewer.

package advice

import (
	"fmt"
	"slices"

	"github.com/gsoultan/cronos/internal/core/workload"
)

const (
	// SummaryOpens is how many times a week a statement is run for readers
	// before keeping a summary for it is worth its upkeep.
	SummaryOpens = 50
	// SummarySlowMS is the p95 below which a reader barely waits.
	SummarySlowMS = 250
	// summaryShrink is how much smaller than the table a summary has to be.
	summaryShrink = 10
	// unknownShare is the summary's size against its table when the
	// database did not say how many distinct values a column holds.
	unknownShare = 0.01
)

/*
summaryRule proposes keeping a summary of a large table, grouped by what a
report's statement groups and filters by, when readers run the statement
often, wait on it, and it reads the table to return a few rows. Never for data
written faster than a refreshed summary keeps up with, except where the
database maintains the summary as rows arrive.
*/
func summaryRule(s subject) []Recommendation {
	if !opened(s.q) || s.q.P95MS < SummarySlowMS {
		return nil
	}
	t, ok := onlyLarge(s.plan)
	if !ok || len(t.Columns) == 0 {
		return nil
	}
	sh, ok := shapeOf(s.q.SQL)
	if !ok || !measuresOn(t, sh.measures) {
		return nil
	}
	keep, ok := s.keeps(t, sh)
	if !ok {
		return nil
	}
	size, known := summarySize(t, keep)
	if size*summaryShrink > float64(t.Rows) {
		return nil
	}
	fresh, busy := freshness(s, t)
	if busy && !maintained(s.q.Driver) {
		return nil
	}
	fix, ok := summaryFix(s.q.Driver, t, keep, sh.measures)
	if !ok {
		return nil
	}
	ev := summaryEvidence(s, t, keep, size, known)
	predicted := max(s.q.P95MS*size/float64(t.Rows), 5)
	r := s.recommend(Summary, t.Name, summaryTitle(t, keep), append(ev, fresh), fix, predicted)
	return []Recommendation{r}
}

// opened says readers ran the statement often: in the portal or a host's
// page, not only on a schedule or in the editor.
func opened(q workload.Query) bool {
	read := slices.Contains(q.Origins, workload.Portal) || slices.Contains(q.Origins, workload.Embed)
	return read && q.Runs > 0
}

// onlyLarge is the one large table the plan reads. Two large tables joined
// are a summary of the join, which is a different change.
func onlyLarge(p workload.Inspection) (workload.Table, bool) {
	var out workload.Table
	n := 0
	for _, t := range p.Tables {
		if t.Rows >= MinRows {
			out, n = t, n+1
		}
	}
	return out, n == 1
}

func measuresOn(t workload.Table, ms []measure) bool {
	for _, m := range ms {
		if _, ok := column(t, m.Col); m.Col != "*" && !ok {
			return false
		}
	}
	return true
}

// summarySize is how many rows the summary holds: the product of each kept
// column's distinct values, a day being one of at most ten years' worth.
func summarySize(t workload.Table, keep []grouping) (float64, bool) {
	size, known := 1.0, true
	for _, g := range keep {
		d := distinct(t, g.Col)
		switch {
		case g.Day && (d == 0 || d > 3650):
			d = 3650
		case d == 0:
			return float64(t.Rows) * unknownShare, false
		}
		size *= d
	}
	return min(size, float64(t.Rows)), known
}

func summaryTitle(t workload.Table, keep []grouping) string {
	if len(keep) == 0 {
		return "Keep a running total of " + t.Name
	}
	names := make([]string, len(keep))
	for i, g := range keep {
		names[i] = g.Col
		if g.Day {
			names[i] = g.Col + " (by day)"
		}
	}
	return fmt.Sprintf("Keep a summary of %s by %s", t.Name, joinAnd(names))
}
