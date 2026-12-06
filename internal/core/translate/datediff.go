// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Dates moved by a unit, and the distance between two dates.

package translate

import "strings"

// dateAdd reads DATEADD(unit, n, x), DATE_ADD(x, INTERVAL …) and DATE_SUB.
// SQL Server's DATEADD(unit, DATEDIFF(unit, 0, x), 0) is a truncation, and
// read as one.
func (tr *translator) dateAdd(c call) *node {
	if len(c.args) == 3 {
		unit := periodWord(c.args[0])
		if p := bucketPattern(c, unit); p != nil {
			if tr.to == SQLServer {
				return nil
			}
			return tr.trunc(unit, p)
		}
		if tr.to == SQLServer || unit == "" {
			return nil
		}
		return tr.add(c.args[2], interval{n: c.args[1], unit: unit}, "+")
	}
	if len(c.args) != 2 || len(c.args[1]) != 1 || c.args[1][0].iv == nil {
		return nil
	}
	sign := map[bool]string{true: "-", false: "+"}[c.name == "DATE_SUB"]
	return tr.add(c.args[0], *c.args[1][0].iv, sign)
}

// bucketPattern is x in DATEADD(unit, DATEDIFF(unit, 0, x), 0), or nil.
func bucketPattern(c call, unit string) []*node {
	if !periods[unit] || text(c.args[2]) != "0" || len(c.args[1]) != 2 ||
		!strings.EqualFold(c.args[1][0].tok.text, "DATEDIFF") || !c.args[1][1].group() {
		return nil
	}
	in := args(c.args[1][1])
	if len(in) != 3 || periodWord(in[0]) != unit || text(in[1]) != "0" {
		return nil
	}
	return in[2]
}

var chAdds = map[string]string{"ADDYEARS": "year", "ADDQUARTERS": "quarter", "ADDMONTHS": "month",
	"ADDWEEKS": "week", "ADDDAYS": "day", "ADDHOURS": "hour", "ADDMINUTES": "minute", "ADDSECONDS": "second",
	"SUBTRACTYEARS": "year", "SUBTRACTQUARTERS": "quarter", "SUBTRACTMONTHS": "month", "SUBTRACTWEEKS": "week",
	"SUBTRACTDAYS": "day", "SUBTRACTHOURS": "hour", "SUBTRACTMINUTES": "minute", "SUBTRACTSECONDS": "second"}

// chAdd reads ClickHouse's addMonths(x, n) and subtractDays(x, n).
func (tr *translator) chAdd(c call) *node {
	if tr.from != ClickHouse || len(c.args) != 2 {
		return nil
	}
	sign := map[bool]string{true: "-", false: "+"}[strings.HasPrefix(c.name, "SUBTRACT")]
	return tr.add(c.args[0], interval{n: c.args[1], unit: chAdds[c.name]}, sign)
}

// dateDiff reads the distance from a to b in a unit: SQL Server's
// DATEDIFF(unit, a, b), ClickHouse's and DuckDB's date_diff('unit', a, b),
// MySQL's DATEDIFF(b, a) in days and TIMESTAMPDIFF(unit, a, b).
func (tr *translator) dateDiff(c call) *node {
	var unit string
	var a, b []*node
	switch {
	case len(c.args) == 2 && c.name == "DATEDIFF":
		unit, a, b = "day", c.args[1], c.args[0]
	case len(c.args) == 3 && tr.from == SQLServer && text(c.args[1]) == "0":
		return nil // half of DATEADD(unit, DATEDIFF(unit, 0, x), 0), which dateAdd reads whole
	case len(c.args) == 3:
		unit, a, b = periodWord(c.args[0]), c.args[1], c.args[2]
	default:
		return nil
	}
	if c.name == "TIMESTAMPDIFF" && unit != "day" && tr.to != MySQL {
		tr.note(c.at, "TIMESTAMPDIFF counts whole "+unit+"s. "+tr.to.Title()+" counts the boundaries crossed, which can be one more.")
	}
	out := tr.diff(c, unit, a, b)
	if out != nil {
		tr.change("Date differences")
	}
	return out
}

func (tr *translator) diff(c call, unit string, a, b []*node) *node {
	a, b = tr.dateArg(a), tr.dateArg(b)
	switch tr.to {
	case SQLServer:
		return fill("DATEDIFF("+unit+", $1, $2)", a, b)
	case ClickHouse:
		return fill("dateDiff('"+unit+"', $1, $2)", a, b)
	case DuckDB:
		return fill("date_diff('"+unit+"', $1, $2)", a, b)
	case MySQL:
		if unit == "day" {
			return fill("DATEDIFF($2, $1)", a, b)
		}
		return fill("TIMESTAMPDIFF("+strings.ToUpper(unit)+", $1, $2)", a, b)
	}
	tpl := map[Database]map[string]string{
		Postgres: {"day": "(CAST($2 AS date) - CAST($1 AS date))",
			"year":  "(EXTRACT(YEAR FROM $2) - EXTRACT(YEAR FROM $1))",
			"month": "((EXTRACT(YEAR FROM $2) - EXTRACT(YEAR FROM $1)) * 12 + EXTRACT(MONTH FROM $2) - EXTRACT(MONTH FROM $1))",
			"hour":  "FLOOR(EXTRACT(EPOCH FROM ($2 - $1)) / 3600)", "minute": "FLOOR(EXTRACT(EPOCH FROM ($2 - $1)) / 60)",
			"second": "FLOOR(EXTRACT(EPOCH FROM ($2 - $1)))"},
		SQLite: {"day": "CAST(julianday(date($2)) - julianday(date($1)) AS INTEGER)",
			"year":  "(CAST(strftime('%Y', $2) AS INTEGER) - CAST(strftime('%Y', $1) AS INTEGER))",
			"month": "((CAST(strftime('%Y', $2) AS INTEGER) - CAST(strftime('%Y', $1) AS INTEGER)) * 12 + CAST(strftime('%m', $2) AS INTEGER) - CAST(strftime('%m', $1) AS INTEGER))"},
	}[tr.to][unit]
	if tpl == "" {
		tr.note(c.at, "A difference in "+unit+"s has no rule for "+tr.to.Title()+". Rewrite it with date arithmetic.")
		return nil
	}
	return fill(tpl, a, b)
}
