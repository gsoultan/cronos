// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Rewrites for casts, nulls, conditions and the current time.

package translate

import "strings"

// castCall maps the type in CAST(x AS type) — the one part of a CAST the
// databases disagree on.
func (tr *translator) castCall(c call) *node {
	as := -1
	for i, k := range c.g.kids {
		if k.tok.is("AS") {
			as = i
		}
	}
	if as < 0 {
		return nil
	}
	t := text(trim(c.g.kids[as+1:]))
	if want, ok := tr.typeName(t); ok && want == strings.TrimSpace(t) && c.name == "CAST" && tr.to != SQLite {
		return nil
	}
	if c.name == "TRY_CAST" && tr.to != SQLServer && tr.to != DuckDB {
		tr.note(c.at, "TRY_CAST became CAST: "+tr.to.Title()+" fails the query on a value that does not convert, where "+tr.from.Title()+" gave NULL.")
	}
	tr.change("Type names")
	return tr.cast(trim(c.g.kids[:as]), t, c.at)
}

// convertCall reads SQL Server's CONVERT(type, x[, style]) and MySQL's
// CONVERT(x, type) as a CAST.
func (tr *translator) convertCall(c call) *node {
	if tr.to == tr.from || len(c.args) < 2 {
		return nil
	}
	typ, expr := c.args[0], c.args[1]
	if tr.from != SQLServer {
		typ, expr = c.args[1], c.args[0]
	}
	if len(c.args) == 3 {
		tr.note(c.at, "CONVERT's style argument formats dates and numbers in SQL Server only, and was dropped.")
	}
	tr.change("CONVERT as CAST")
	return tr.cast(expr, text(typ), c.at)
}

func (tr *translator) now(c call) *node {
	want := tr.pick(map[Database]string{SQLServer: "GETDATE", SQLite: "datetime", MySQL: "NOW"}, "now")
	if len(c.args) > 0 || strings.EqualFold(c.name, want) {
		return nil
	}
	tr.change("The current time")
	if tr.to == SQLite {
		return fill("datetime('now')")
	}
	return fill(want + "()")
}

func (tr *translator) curdate(c call) *node {
	if len(c.args) > 0 {
		return nil
	}
	want := tr.pick(map[Database]string{MySQL: "CURDATE()", ClickHouse: "today()",
		SQLServer: "CAST(GETDATE() AS date)", SQLite: "date('now')"}, "CURRENT_DATE")
	if strings.EqualFold(c.name+"()", want) {
		return nil
	}
	tr.change("The current date")
	return fill(want)
}

// coalesce writes the two-argument null replacements as COALESCE, which every
// database has. MySQL's ISNULL takes one argument and is a test, not a
// replacement.
func (tr *translator) coalesce(c call) *node {
	if c.name == "ISNULL" && len(c.args) == 1 {
		tr.change("ISNULL(x) as x IS NULL")
		return fill("($1 IS NULL)", c.args[0])
	}
	if len(c.args) != 2 {
		return nil
	}
	return tr.renamed(c, "COALESCE")
}

// ifCall writes IF and IIF as CASE, except where the target has the same
// function under its own name.
func (tr *translator) ifCall(c call) *node {
	if len(c.args) != 3 {
		return nil
	}
	if own := tr.pick(map[Database]string{MySQL: "IF", ClickHouse: "if", SQLServer: "IIF"}, ""); own != "" {
		return tr.renamed(c, own)
	}
	tr.change(strings.ToLower(c.name) + " as CASE")
	return fill("CASE WHEN $1 THEN $2 ELSE $3 END", c.args...)
}

// chCast reads ClickHouse's conversion functions as CASTs.
func (tr *translator) chCast(c call) *node {
	if tr.from != ClickHouse || len(c.args) != 1 {
		return nil
	}
	t := map[string]string{"TODATE": "date", "TODATETIME": "timestamp", "TOSTRING": "text",
		"TOINT32": "integer", "TOINT64": "bigint", "TOFLOAT64": "double precision"}[c.name]
	tr.change("ClickHouse conversions as CAST")
	return tr.cast(c.args[0], t, c.at)
}

// uniq reads ClickHouse's distinct counts. uniq is an estimate; COUNT
// DISTINCT is exact, so the number can only get better, but it can differ.
func (tr *translator) uniq(c call) *node {
	if tr.from != ClickHouse {
		return nil
	}
	if c.name == "UNIQ" {
		tr.note(c.at, "uniq is an estimate in ClickHouse. COUNT(DISTINCT …) is exact, so totals can differ slightly.")
	}
	tr.change("uniq as COUNT(DISTINCT …)")
	return fill("COUNT(DISTINCT $1)", c.g.kids)
}

// aggIf reads ClickHouse's conditional aggregates as an aggregate over CASE.
func (tr *translator) aggIf(c call) *node {
	if tr.from != ClickHouse {
		return nil
	}
	agg := strings.TrimSuffix(c.name, "IF")
	tr.change(strings.ToLower(agg) + "If as " + agg + "(CASE …)")
	if agg == "COUNT" && len(c.args) == 1 {
		return fill("COUNT(CASE WHEN $1 THEN 1 END)", c.args[0])
	}
	if len(c.args) != 2 {
		return nil
	}
	return fill(agg+"(CASE WHEN $2 THEN $1 END)", c.args...)
}

// countAll reads ClickHouse's count(), which every other database spells
// COUNT(*).
func (tr *translator) countAll(c call) *node {
	if tr.from != ClickHouse || len(trim(c.g.kids)) != 0 {
		return nil
	}
	tr.change("count() as COUNT(*)")
	return fill("COUNT(*)")
}
