// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// What each target does with the evidence: indexes for a row store, a sort
// key and partitions for ClickHouse.

package tables

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// rowStore adds the indexes every row store wants: one composite index on
// what reports filter by, equality columns first and the date range last so
// one index serves both, and one per join column the key does not lead.
func (ev *evidence) rowStore(tu *Tuning) {
	cols := append(first(ev.eqs, 2), ev.date)
	cols = without(cols, "")
	if len(cols) > 0 && !ev.keyLeads(cols) {
		ix := Index{Columns: cols, Why: ev.why(cols)}
		if ev.target == translate.SQLServer && len(ev.measures) > 0 {
			ix.Include = first(without(ev.measures, cols...), 4)
		}
		tu.Indexes = append(tu.Indexes, ix)
	}
	for _, j := range ev.joins {
		if ev.keyLeads([]string{j}) || len(cols) > 0 && strings.EqualFold(cols[0], j) {
			continue
		}
		tu.Indexes = append(tu.Indexes, Index{Columns: []string{j}, Why: "Reports join on " + j + "."})
	}
}

// postgres is a row store, plus monthly partitions for a huge table with a
// date to split by, or a block-range index on the date for a large one.
func (ev *evidence) postgres(tu *Tuning) {
	ev.rowStore(tu)
	if ev.date == "" || ev.st.Rows < Large {
		return
	}
	if ev.st.Rows >= Huge && ev.partitionable() {
		tu.Partition = ev.date
		return
	}
	tu.Indexes = append(tu.Indexes, Index{Columns: []string{ev.date}, Method: "brin",
		Why: "A block-range index on " + ev.date + " is a few pages for " + count(ev.st.Rows) + " rows, read in date order."})
	tu.Order = []string{ev.date}
}

// columnstore adds SQL Server's columnstore index on a large table, over the
// columns reports group and sum: aggregates over millions of rows read
// column segments rather than every page.
func (ev *evidence) columnstore(tu *Tuning) {
	if ev.st.Rows < Large {
		return
	}
	cols := without(append(append(first(ev.eqs, 4), ev.date), ev.measures...), "")
	if len(cols) == 0 {
		return
	}
	tu.Indexes = append(tu.Indexes, Index{Columns: cols, Method: "columnstore",
		Why: "Reports sum and group " + count(ev.st.Rows) + " rows; a columnstore reads only these columns."})
}

// clickHouse chooses the engine's sort key, partitions, dictionaries and
// skipping indexes.
//
// A table whose rows change is a ReplacingMergeTree ordered by its key,
// because that order is what decides which rows are copies of each other;
// the filters then get skipping indexes instead. A table only appended to is
// ordered by what reports filter on, fewest distinct values first, which is
// what lets ClickHouse skip the most granules.
func (ev *evidence) clickHouse(tu *Tuning) {
	tu.Compact = ev.compact()
	nonNull := func(cols []string) []string {
		var out []string
		for _, c := range cols {
			if col, ok := ev.t.Column(c); ok && !col.Nullable {
				out = append(out, col.Name)
			}
		}
		return out
	}
	if tu.Updates() {
		tu.Key = nonNull(ev.t.Key)
	} else {
		tu.Key = nil
		tu.Sort = nonNull(dedupe(append(append(ev.byDistinct(first(ev.eqs, 3)), ev.date), ev.t.Key...)))
	}
	if ev.st.Rows >= Large && ev.date != "" && ev.date != tu.Version && ev.partitionable() {
		tu.Partition = ev.date
	}
	lead := append(append([]string{}, tu.Key...), tu.Sort...)
	for _, c := range first(ev.eqs, 3) {
		if !contains(first(lead, 3), c) {
			tu.Indexes = append(tu.Indexes, Index{Columns: []string{c}, Method: "bloom_filter",
				Why: "Reports filter on " + c + "; a bloom filter skips the granules without the value."})
		}
	}
	if ev.date != "" && !contains(lead, ev.date) {
		tu.Indexes = append(tu.Indexes, Index{Columns: []string{ev.date}, Method: "minmax",
			Why: "Reports read " + ev.date + " by range; minmax skips the granules outside it."})
	}
}

// compact are the text columns with few enough values to keep as a
// dictionary: under ten thousand, and each repeated ten times on average, or
// the dictionary is as big as the column.
func (ev *evidence) compact() []string {
	var out []string
	for _, c := range ev.t.Columns {
		if d, ok := ev.st.Distinct[c.Name]; ok && c.Kind == Text && d > 0 && d < compactBelow && d*10 <= ev.st.Rows {
			out = append(out, c.Name)
		}
	}
	return out
}

// byDistinct orders columns fewest distinct values first; unmeasured last.
func (ev *evidence) byDistinct(cols []string) []string {
	out := append([]string{}, cols...)
	sort.SliceStable(out, func(i, j int) bool {
		di, oki := ev.st.Distinct[out[i]]
		dj, okj := ev.st.Distinct[out[j]]
		if oki != okj {
			return oki
		}
		return di < dj
	})
	return out
}

// partitionable reports whether the date column can split the table: never
// empty, and spanning no more months than is sensible to keep apart.
func (ev *evidence) partitionable() bool {
	c, ok := ev.t.Column(ev.date)
	if !ok || c.Nullable || ev.st.Earliest.IsZero() || ev.st.Latest.IsZero() {
		return false
	}
	months := (ev.st.Latest.Year()-ev.st.Earliest.Year())*12 + int(ev.st.Latest.Month()-ev.st.Earliest.Month()) + 1
	return months <= mostPartitions
}

// keyLeads reports whether the primary key already starts with cols, so an
// index on them would only duplicate it.
func (ev *evidence) keyLeads(cols []string) bool {
	if len(ev.t.Key) < len(cols) {
		return false
	}
	for i, c := range cols {
		if !strings.EqualFold(ev.t.Key[i], c) {
			return false
		}
	}
	return true
}

func (ev *evidence) why(cols []string) string {
	var eq []string
	for _, c := range cols {
		if c != ev.date {
			eq = append(eq, c)
		}
	}
	switch {
	case len(eq) > 0 && ev.date != "":
		return "Reports filter on " + strings.Join(eq, " and ") + ", and read " + ev.date + " by range."
	case len(eq) > 0:
		return "Reports filter or group on " + strings.Join(eq, " and ") + "."
	}
	return "Reports read " + ev.date + " by range or by period."
}

func dedupe(list []string) []string {
	var out []string
	for _, s := range list {
		if s != "" && !contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// count writes a row count the way a person says it.
func count(n int64) string {
	switch {
	case n >= 1_000_000_000:
		return strconv.FormatFloat(float64(n)/1e9, 'f', -1, 64) + " billion"
	case n >= 1_000_000:
		return strconv.FormatFloat(float64(n)/1e6, 'f', 1, 64) + " million"
	}
	return strconv.FormatInt(n, 10)
}
