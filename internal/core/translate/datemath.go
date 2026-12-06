// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Parts of a date, and dates moved by a number of units.

package translate

import "strings"

// unitOf is a unit of time in one word, whichever of the many spellings —
// SQL Server's dd and mi, Postgres's plurals, MySQL's capitals — wrote it.
func unitOf(w string) string {
	w = strings.ToLower(strings.TrimSpace(w))
	switch w {
	case "yy", "yyyy", "yr", "yrs", "years", "year":
		return "year"
	case "qq", "q", "quarters", "quarter":
		return "quarter"
	case "mm", "m", "mon", "mons", "months", "month":
		return "month"
	case "wk", "ww", "weeks", "week", "isowk", "isoww":
		return "week"
	case "dd", "d", "days", "day":
		return "day"
	case "hh", "hr", "hrs", "hours", "hour":
		return "hour"
	case "mi", "n", "min", "mins", "minutes", "minute":
		return "minute"
	case "ss", "s", "sec", "secs", "seconds", "second":
		return "second"
	}
	return w
}

var partCalls = map[string]string{"YEAR": "year", "QUARTER": "quarter", "MONTH": "month", "DAY": "day",
	"DAYOFMONTH": "day", "HOUR": "hour", "MINUTE": "minute", "SECOND": "second",
	"TOYEAR": "year", "TOQUARTER": "quarter", "TOMONTH": "month", "TODAYOFMONTH": "day",
	"TOHOUR": "hour", "TOMINUTE": "minute", "TOSECOND": "second"}

var chParts = map[string]string{"year": "toYear", "quarter": "toQuarter", "month": "toMonth",
	"day": "toDayOfMonth", "hour": "toHour", "minute": "toMinute", "second": "toSecond"}

var sqliteParts = map[string]string{"year": "%Y", "month": "%m", "day": "%d", "hour": "%H",
	"minute": "%M", "second": "%S"}

// extract writes one part of a date as a number.
func (tr *translator) extract(part string, x []*node) *node {
	tr.change("Date parts")
	x = tr.dateArg(x)
	switch tr.to {
	case ClickHouse:
		return fill(chParts[part]+"($1)", x)
	case SQLServer:
		return fill("DATEPART("+part+", $1)", x)
	case SQLite:
		if part == "quarter" {
			return fill("((CAST(strftime('%m', $1) AS INTEGER) + 2) / 3)", x)
		}
		return fill("CAST(strftime('"+sqliteParts[part]+"', $1) AS INTEGER)", x)
	}
	return fill("EXTRACT("+strings.ToUpper(part)+" FROM $1)", x)
}

// partCall reads YEAR(x), toYear(x) and their kin.
func (tr *translator) partCall(c call) *node {
	if len(c.args) != 1 || (strings.HasPrefix(c.name, "TO") && tr.from != ClickHouse) {
		return nil
	}
	part := partCalls[c.name]
	own := (tr.to == MySQL || tr.to == DuckDB) && !strings.HasPrefix(c.name, "TO") ||
		tr.to == SQLServer && (c.name == "YEAR" || c.name == "MONTH" || c.name == "DAY")
	if own {
		return nil
	}
	return tr.extract(part, c.args[0])
}

// extractCall reads EXTRACT(part FROM x), DATE_PART('part', x) and
// DATEPART(part, x).
func (tr *translator) extractCall(c call) *node {
	var part string
	var x []*node
	if c.name == "EXTRACT" {
		f := find(c.g.kids, "FROM")
		if f < 0 {
			return nil
		}
		part, x = unitOf(text(trim(c.g.kids[:f]))), trim(c.g.kids[f+1:])
	} else if len(c.args) == 2 {
		part, x = periodWord(c.args[0]), c.args[1]
	}
	if _, ok := chParts[part]; !ok {
		tr.note(c.at, "This date part has no rule here. Check "+tr.to.Title()+" can extract it.")
		return nil
	}
	if c.name == "EXTRACT" && (tr.to.postgresLike() || tr.to == MySQL) {
		return nil
	}
	return tr.extract(part, x)
}

func periodWord(arg []*node) string {
	if len(arg) != 1 {
		return ""
	}
	if arg[0].tok.kind == str {
		return unitOf(arg[0].tok.val)
	}
	return unitOf(arg[0].tok.text)
}
