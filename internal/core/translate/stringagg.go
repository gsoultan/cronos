// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// A group's values joined into one string, read from one database's spelling
// and written in another's.

package translate

import "strings"

// agg is a string aggregation, whoever wrote it.
type agg struct {
	distinct bool
	expr     []*node
	sep      []*node
	order    []*node // ORDER BY …, keyword included; nil when unordered
}

func (tr *translator) readAgg(c call) (agg, bool) {
	if c.name == "ARRAYSTRINGCONCAT" {
		return readArrayConcat(c)
	}
	kids := trim(c.g.kids)
	var a agg
	if j := nextSolid(kids, 0); j >= 0 && kids[j].tok.is("DISTINCT") {
		a.distinct, kids = true, trim(kids[j+1:])
	}
	if s := find(kids, "SEPARATOR"); s >= 0 {
		a.sep, kids = trim(kids[s+1:]), trim(kids[:s])
	}
	if o := find(kids, "ORDER"); o >= 0 {
		a.order, kids = trim(kids[o:]), trim(kids[:o])
	}
	parts := args(&node{kids: kids})
	if len(parts) == 0 || len(parts) > 2 {
		return a, false
	}
	a.expr = parts[0]
	if len(parts) == 2 {
		a.sep = parts[1]
	}
	if a.sep == nil {
		a.sep = words("','")
	}
	return a, true
}

func readArrayConcat(c call) (agg, bool) {
	if len(c.args) == 0 || len(c.args) > 2 {
		return agg{}, false
	}
	inner := trim(c.args[0])
	if len(inner) != 2 || !inner[1].group() {
		return agg{}, false
	}
	fn := strings.ToUpper(inner[0].tok.text)
	if fn != "GROUPARRAY" && fn != "GROUPUNIQARRAY" {
		return agg{}, false
	}
	a := agg{distinct: fn == "GROUPUNIQARRAY", expr: trim(inner[1].kids), sep: words("''")}
	if len(c.args) == 2 {
		a.sep = c.args[1]
	}
	return a, true
}

// find is the index of the top-level keyword w in ns, or -1.
func find(ns []*node, w string) int {
	for i, n := range ns {
		if n.tok.is(w) {
			return i
		}
	}
	return -1
}

func (tr *translator) writeAgg(c call, a agg) *node {
	tr.change("String aggregation")
	d := ""
	if a.distinct {
		d = "DISTINCT "
	}
	switch tr.to {
	case Postgres, DuckDB:
		return fill("string_agg("+d+"CAST($1 AS "+tr.spell(textType, "", "")+"), $2$3)", a.expr, a.sep, spaced(a.order))
	case MySQL:
		return fill("GROUP_CONCAT("+d+"$1$3 SEPARATOR $2)", a.expr, a.sep, spaced(a.order))
	case SQLServer:
		if a.distinct {
			tr.note(c.at, "SQL Server's STRING_AGG has no DISTINCT. Repeated values appear more than once.")
		}
		if a.order != nil {
			return fill("STRING_AGG(CAST($1 AS nvarchar(max)), $2) WITHIN GROUP ($3)", a.expr, a.sep, a.order)
		}
		return fill("STRING_AGG(CAST($1 AS nvarchar(max)), $2)", a.expr, a.sep)
	case ClickHouse:
		tr.noteOrder(c, a, "groupArray")
		fn := map[bool]string{true: "groupUniqArray", false: "groupArray"}[a.distinct]
		return fill("arrayStringConcat("+fn+"($1), $2)", a.expr, a.sep)
	}
	if a.distinct {
		tr.note(c.at, "SQLite joins DISTINCT values with a comma only. The separator was dropped.")
		return fill("group_concat(DISTINCT $1)", a.expr)
	}
	tr.noteOrder(c, a, "group_concat")
	return fill("group_concat($1, $2)", a.expr, a.sep)
}

func (tr *translator) noteOrder(c call, a agg, fn string) {
	if a.order != nil || a.distinct {
		tr.note(c.at, fn+" does not keep an order, so the joined values may come out in a different order than in "+tr.from.Title()+".")
	}
}

// spaced is ns with a space before it, or nothing when ns is empty.
func spaced(ns []*node) []*node {
	if len(ns) == 0 {
		return nil
	}
	return append(words(" "), ns...)
}
