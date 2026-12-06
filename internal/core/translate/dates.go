// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Dates truncated to a period, read from every database's spelling and
// written in the target's.

package translate

import "strings"

// dateCalls are the rewrites for date functions, by the name a source writes.
func dateCalls() map[string]rewrite {
	m := map[string]rewrite{
		"DATE_TRUNC": (*translator).truncCall, "DATETRUNC": (*translator).truncCall,
		"DATE_FORMAT": (*translator).formatTrunc, "STRFTIME": (*translator).formatTrunc,
		"DATE": (*translator).dateCall, "DATEFROMPARTS": (*translator).fromParts,
		"EXTRACT": (*translator).extractCall, "DATE_PART": (*translator).extractCall,
		"DATEPART": (*translator).extractCall,
		"DATEADD":  (*translator).dateAdd, "DATE_ADD": (*translator).dateAdd, "DATE_SUB": (*translator).dateAdd,
		"DATEDIFF": (*translator).dateDiff, "DATE_DIFF": (*translator).dateDiff,
		"TIMESTAMPDIFF": (*translator).dateDiff,
	}
	for name := range chStarts {
		m[name] = (*translator).chTrunc
	}
	for name := range partCalls {
		m[name] = (*translator).partCall
	}
	for name := range chAdds {
		m[name] = (*translator).chAdd
	}
	return m
}

// periods are the grains a truncation can land on.
var periods = map[string]bool{"hour": true, "day": true, "week": true, "month": true, "quarter": true, "year": true}

// truncs are how each target lands a date on the start of its period. A week
// starts on Monday everywhere, as it does in Postgres and ISO 8601.
var truncs = map[Database]map[string]string{
	ClickHouse: {"hour": "toStartOfHour($1)", "day": "toStartOfDay($1)", "week": "toMonday($1)",
		"month": "toStartOfMonth($1)", "quarter": "toStartOfQuarter($1)", "year": "toStartOfYear($1)"},
	SQLServer: {"hour": "DATEADD(hour, DATEDIFF(hour, 0, $1), 0)", "day": "CAST($1 AS date)",
		"week":    "DATEADD(day, -((DATEPART(weekday, $1) + @@DATEFIRST - 2) % 7), CAST($1 AS date))",
		"month":   "DATEFROMPARTS(YEAR($1), MONTH($1), 1)",
		"quarter": "DATEFROMPARTS(YEAR($1), (DATEPART(quarter, $1) - 1) * 3 + 1, 1)",
		"year":    "DATEFROMPARTS(YEAR($1), 1, 1)"},
	MySQL: {"hour": "DATE_FORMAT($1, '%Y-%m-%d %H:00:00')", "day": "DATE($1)",
		"week":    "DATE_SUB(DATE($1), INTERVAL WEEKDAY($1) DAY)",
		"month":   "DATE_SUB(DATE($1), INTERVAL DAYOFMONTH($1) - 1 DAY)",
		"quarter": "MAKEDATE(YEAR($1), 1) + INTERVAL QUARTER($1) - 1 QUARTER",
		"year":    "MAKEDATE(YEAR($1), 1)"},
	SQLite: {"hour": "strftime('%Y-%m-%d %H:00:00', $1)", "day": "date($1)",
		"week": "date($1, 'weekday 0', '-6 days')", "month": "date($1, 'start of month')",
		"quarter": "date($1, 'start of month', '-' || ((CAST(strftime('%m', $1) AS INTEGER) - 1) % 3) || ' months')",
		"year":    "date($1, 'start of year')"},
}

// trunc writes expr truncated to period in the target's terms.
func (tr *translator) trunc(period string, expr []*node) *node {
	tr.change("Dates truncated to a " + period)
	expr = tr.dateArg(expr)
	tpl, ok := truncs[tr.to][period]
	if !ok { // Postgres and DuckDB
		tpl = "date_trunc('" + period + "', $1)"
	}
	return fill(tpl, expr)
}

// truncCall reads date_trunc('month', x), DATETRUNC(month, x) and dateTrunc.
func (tr *translator) truncCall(c call) *node {
	if len(c.args) != 2 || (tr.from.postgresLike() && tr.to.postgresLike()) {
		return nil
	}
	p := periodOf(c.args[0])
	if p == "" {
		tr.note(c.at, "This truncation's period could not be read, so it was left as written.")
		return nil
	}
	return tr.trunc(p, c.args[1])
}

// periodOf reads a period given as a string or a bare word.
func periodOf(arg []*node) string {
	if len(arg) != 1 {
		return ""
	}
	w := arg[0].tok.text
	if arg[0].tok.kind == str {
		w = arg[0].tok.val
	}
	p := unitOf(w)
	if !periods[p] {
		return ""
	}
	return p
}

var chStarts = map[string]string{"TOSTARTOFHOUR": "hour", "TOSTARTOFDAY": "day", "TOMONDAY": "week",
	"TOSTARTOFWEEK": "week", "TOSTARTOFMONTH": "month", "TOSTARTOFQUARTER": "quarter", "TOSTARTOFYEAR": "year"}

func (tr *translator) chTrunc(c call) *node {
	if tr.from != ClickHouse || len(c.args) == 0 {
		return nil
	}
	if c.name == "TOSTARTOFWEEK" && (len(c.args) == 1 || text(c.args[1]) == "0") {
		tr.note(c.at, "toStartOfWeek starts weeks on Sunday by default. Weeks now start on Monday.")
	}
	return tr.trunc(chStarts[c.name], c.args[0])
}

// formatPeriods are the date formats that are in fact a truncation.
var formatPeriods = map[string]string{"%Y-%m-%d": "day", "%Y-%m-01": "month", "%Y-01-01": "year",
	"%Y-%m-%d %H:00:00": "hour"}

// formatTrunc reads MySQL's DATE_FORMAT(x, fmt), SQLite's strftime(fmt, x)
// and DuckDB's strftime(x, fmt) where the format lands on a period's start.
// Any other format is a display format, and those differ by database in
// every letter: it is left with a note.
func (tr *translator) formatTrunc(c call) *node {
	if len(c.args) != 2 {
		return nil
	}
	f, x := c.args[1], c.args[0]
	if c.name == "STRFTIME" && tr.from == SQLite {
		f, x = c.args[0], c.args[1]
	}
	if len(f) == 1 && f[0].tok.kind == str {
		if p, ok := formatPeriods[f[0].tok.val]; ok {
			return tr.trunc(p, x)
		}
	}
	tr.note(c.at, strings.ToLower(c.name)+" formats dates with "+tr.from.Title()+"'s own letters. Rewrite the format for "+tr.to.Title()+".")
	return nil
}

// dateCall reads DATE(x): a cast in MySQL, a cast or a modifier list in
// SQLite, where date('now') is today.
func (tr *translator) dateCall(c call) *node {
	if len(c.args) == 1 && len(c.args[0]) == 1 && c.args[0][0].tok.kind == str && strings.EqualFold(c.args[0][0].tok.val, "now") {
		return tr.curdate(call{name: "DATE_NOW"})
	}
	if len(c.args) == 2 && tr.from == SQLite && len(c.args[1]) == 1 {
		if p := map[string]string{"start of month": "month", "start of year": "year"}[strings.ToLower(c.args[1][0].tok.val)]; p != "" {
			return tr.trunc(p, c.args[0])
		}
	}
	if len(c.args) != 1 || tr.to == MySQL || tr.to == SQLite || tr.to.postgresLike() {
		if len(c.args) > 1 && tr.from == SQLite {
			tr.note(c.at, "SQLite's date modifiers have no "+tr.to.Title()+" equivalent. Rewrite this with date arithmetic.")
		}
		return nil
	}
	return tr.cast(c.args[0], "date", c.at)
}

// fromParts reads SQL Server's DATEFROMPARTS(YEAR(x), MONTH(x), 1) as the
// month truncation it is; any other DATEFROMPARTS is left with a note.
func (tr *translator) fromParts(c call) *node {
	if tr.to == SQLServer {
		return nil
	}
	if len(c.args) == 3 && text(c.args[2]) == "1" {
		y, m := trim(c.args[0]), trim(c.args[1])
		if len(y) == 2 && len(m) == 2 && strings.EqualFold(y[0].tok.text, "YEAR") &&
			strings.EqualFold(m[0].tok.text, "MONTH") && text(y[1].kids) == text(m[1].kids) {
			return tr.trunc("month", y[1].kids)
		}
	}
	tr.note(c.at, "DATEFROMPARTS has no rule here. Check "+tr.to.Title()+" can build this date.")
	return nil
}
