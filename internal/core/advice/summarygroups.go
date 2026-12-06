// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// What a summary has to keep: the statement's own groups, and every column it
// filters on, so each run's question can still be asked of the summary.

package advice

import "github.com/gsoultan/cronos/internal/core/workload"

// groupBy reads the outermost GROUP BY: plain columns, and a date function
// over one column, which a summary by day can still answer.
func groupBy(rest []string) ([]grouping, bool) {
	depth, at := 0, -1
	for i, t := range rest {
		switch {
		case t == "(":
			depth++
		case t == ")":
			depth--
		case depth == 0 && t == "group" && i+1 < len(rest) && rest[i+1] == "by":
			at = i + 2
		}
	}
	if at < 0 {
		return nil, true
	}
	end := at
	for d := 0; end < len(rest); end++ {
		t := rest[end]
		if d == 0 && (ends[t] || t == ")") {
			break
		}
		switch t {
		case "(":
			d++
		case ")":
			d--
		}
	}
	var out []grouping
	for _, item := range split(rest[at:end]) {
		g, ok := groupOf(item)
		if !ok {
			return nil, false
		}
		out = append(out, g)
	}
	return out, true
}

func groupOf(item []string) (grouping, bool) {
	switch {
	case len(item) == 1 && item[0] != "?":
		return grouping{Col: bare(item[0])}, true
	case len(item) >= 3 && item[1] == "(" && dateFuncs[bare(item[0])]:
		f, ok := inside(item[2:closing(item, 1)], bare(item[0]))
		return grouping{Col: f.Column, Day: true}, ok
	}
	return grouping{}, false
}

/*
keeps is every column the summary of t must hold: the statement's groups, and
each column it filters on, by day where a date is filtered by a range. False
when a filter or a group is on a column t does not have, which a summary of t
alone cannot answer.
*/
func (s subject) keeps(t workload.Table, sh shape) ([]grouping, bool) {
	var out []grouping
	add := func(g grouping) bool {
		c, ok := column(t, g.Col)
		if !ok || (g.Day && !temporal(c)) {
			return false
		}
		g.Col = c.Name
		for i, o := range out {
			if o.Col == g.Col {
				out[i].Day = o.Day && g.Day
				return true
			}
		}
		out = append(out, g)
		return true
	}
	for _, g := range sh.groups {
		if !add(g) {
			return nil, false
		}
	}
	for _, f := range s.filters {
		c, _ := column(t, f.Column)
		day := temporal(c) && (f.ranged() || dateFuncs[f.Func])
		if (f.Func != "" && !day) || !add(grouping{Col: f.Column, Day: day}) {
			return nil, false
		}
	}
	return out, true
}
