// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tune chooses how a target keeps a copied table, from how the reports read
// it.

package tables

import (
	"sort"
	"strings"

	"github.com/gsoultan/cronos/internal/core/translate"
)

// Sizes past which a table is kept differently. A million rows is where a
// scan stops being instant and a columnstore or a block-range index starts to
// pay; ten million is where Postgres's partitions do.
const (
	Large = 1_000_000
	Huge  = 10_000_000
	// compactBelow is how few distinct values a text column holds for
	// ClickHouse to keep it as a dictionary.
	compactBelow = 10_000
	// mostPartitions bounds monthly partitions: twenty years of them. A
	// table spanning more is not partitioned rather than split into a
	// thousand pieces.
	mostPartitions = 240
)

// evidence is a table's uses, tallied.
type evidence struct {
	target   translate.Database
	t        Table
	st       Stats
	counts   map[string]map[translate.Role]int
	eqs      []string // filtered or grouped on, most used first
	date     string   // the date column read by range or bucket, most used
	joins    []string
	measures []string
}

// Tune proposes how the target keeps t, from what the reports' statements do
// with its columns and what the source's data says.
func Tune(t Table, uses []Use, st Stats, to translate.Database) Tuning {
	ev := gather(t, uses, st)
	ev.target = to
	tu := Tuning{Key: t.Key, Version: ev.version()}
	switch to {
	case translate.ClickHouse:
		ev.clickHouse(&tu)
	case translate.Postgres:
		ev.postgres(&tu)
	case translate.SQLServer:
		ev.rowStore(&tu)
		ev.columnstore(&tu)
	default:
		ev.rowStore(&tu)
	}
	return tu
}

func gather(t Table, uses []Use, st Stats) *evidence {
	ev := &evidence{t: t, st: st, counts: map[string]map[translate.Role]int{}}
	for _, u := range uses {
		c, ok := t.Column(u.Column)
		if !ok {
			continue
		}
		if ev.counts[c.Name] == nil {
			ev.counts[c.Name] = map[translate.Role]int{}
		}
		ev.counts[c.Name][u.Role]++
	}
	ev.eqs = ev.ranked(func(c Column, n map[translate.Role]int) int {
		return n[translate.Filtered]*2 + n[translate.Grouped]
	})
	if dates := ev.ranked(func(c Column, n map[translate.Role]int) int {
		if !c.Kind.Temporal() {
			return 0
		}
		return n[translate.Ranged] + n[translate.Bucketed]
	}); len(dates) > 0 {
		ev.date = dates[0]
	}
	ev.eqs = without(ev.eqs, ev.date)
	ev.joins = ev.ranked(func(c Column, n map[translate.Role]int) int { return n[translate.Joined] })
	ev.measures = ev.ranked(func(c Column, n map[translate.Role]int) int {
		if !c.Kind.Numeric() {
			return 0
		}
		return n[translate.Measured]
	})
	return ev
}

// ranked is the columns score puts above zero, highest first, and among
// equals the one with more distinct values — the more selective index.
func (ev *evidence) ranked(score func(Column, map[translate.Role]int) int) []string {
	type scored struct {
		name     string
		n        int
		distinct int64
	}
	var all []scored
	for _, c := range ev.t.Columns {
		if n := score(c, ev.counts[c.Name]); n > 0 {
			all = append(all, scored{c.Name, n, ev.st.Distinct[c.Name]})
		}
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].n != all[j].n {
			return all[i].n > all[j].n
		}
		return all[i].distinct > all[j].distinct
	})
	out := make([]string, len(all))
	for i, s := range all {
		out[i] = s.name
	}
	return out
}

// versionNames are what a column that says when a row last changed is
// usually called.
var versionNames = []string{"updated_at", "updatedat", "modified_at", "modifiedat", "last_modified",
	"lastmodified", "last_updated", "updated", "modified", "changed_at", "row_version", "version"}

// version is the column marking a changed row's latest copy, if the table
// has a key and such a column: a table with neither is appended to.
func (ev *evidence) version() string {
	if len(ev.t.Key) == 0 {
		return ""
	}
	for _, want := range versionNames {
		for _, c := range ev.t.Columns {
			if strings.EqualFold(c.Name, want) && (c.Kind.Temporal() || c.Kind == Int || c.Kind == BigInt) && !c.Nullable {
				return c.Name
			}
		}
	}
	return ""
}

func without(list []string, drop ...string) []string {
	var out []string
	for _, s := range list {
		keep := true
		for _, d := range drop {
			if strings.EqualFold(s, d) {
				keep = false
			}
		}
		if keep {
			out = append(out, s)
		}
	}
	return out
}

func first(list []string, n int) []string {
	if len(list) > n {
		return list[:n]
	}
	return list
}
