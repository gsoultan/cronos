// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The columns a summary holds, written for one database, and how a report
// reads each measure from them.

package advice

import (
	"fmt"
	"strings"
)

// summaryCols is a summary's columns for one database: what it groups by,
// what it selects, and how the report reads each of its measures after.
type summaryCols struct {
	group   []string
	sel     []string
	readsAs []string
}

// rowCount is the column every summary keeps, the rows each group stands for.
const rowCount = "row_count"

/*
columnsFor writes the summary's columns for driver. Each measure becomes what
can be added up again: a sum stays a sum, a count becomes a sum of counts, an
average its sum and its count. False when driver's summary cannot hold one:
ClickHouse's summing table and SQL Server's indexed view keep no minimum or
maximum, and SQL Server counts only rows.
*/
func columnsFor(driver string, keep []grouping, ms []measure) (summaryCols, bool) {
	q := func(s string) string { return quote(driver, s) }
	var c summaryCols
	for _, g := range keep {
		expr, item := q(g.Col), q(g.Col)
		if g.Day {
			expr = dayOf(driver, q(g.Col))
			item = expr + " AS " + q(g.Col+"_day")
		}
		c.group = append(c.group, expr)
		c.sel = append(c.sel, item)
	}
	seen := map[string]bool{}
	add := func(name, expr string) {
		if !seen[name] {
			seen[name] = true
			c.sel = append(c.sel, expr+" AS "+q(name))
		}
	}
	for _, m := range ms {
		reads, ok := measureCols(driver, m, add)
		if !ok {
			return summaryCols{}, false
		}
		c.readsAs = append(c.readsAs, reads)
	}
	add(rowCount, countRows(driver))
	return c, true
}

// measureCols adds the summary columns m needs, and says how m reads them.
func measureCols(driver string, m measure, add func(name, expr string)) (string, bool) {
	keepsRange := driver != "clickhouse" && driver != "sqlserver" && driver != "mssql"
	col := quote(driver, m.Col)
	sum := func() string { add(m.Col+"_sum", sumOf(driver, col)); return "sum(" + m.Col + "_sum)" }
	switch {
	case m.Fn == "sum":
		return fmt.Sprintf("sum(%s) is %s", m.Col, sum()), true
	case m.Fn == "count" && m.Col == "*":
		return "count(*) is sum(" + rowCount + ")", true
	case m.Fn == "count" && driver != "sqlserver" && driver != "mssql":
		add(m.Col+"_count", "count("+col+")")
		return fmt.Sprintf("count(%s) is sum(%s_count)", m.Col, m.Col), true
	case m.Fn == "avg" && (driver == "sqlserver" || driver == "mssql"):
		return fmt.Sprintf("avg(%s) is %s / sum(%s)", m.Col, sum(), rowCount), true
	case m.Fn == "avg":
		s := sum()
		add(m.Col+"_count", "count("+col+")")
		return fmt.Sprintf("avg(%s) is %s / sum(%s_count)", m.Col, s, m.Col), true
	case (m.Fn == "min" || m.Fn == "max") && keepsRange:
		add(m.Col+"_"+m.Fn, m.Fn+"("+col+")")
		return fmt.Sprintf("%s(%s) is %s(%s_%s)", m.Fn, m.Col, m.Fn, m.Col, m.Fn), true
	}
	return "", false
}

func dayOf(driver, col string) string {
	switch driver {
	case "postgres", "pgx":
		return "date_trunc('day', " + col + ")::date"
	case "mysql":
		return "DATE(" + col + ")"
	case "clickhouse":
		return "toDate(" + col + ")"
	}
	return "CAST(" + col + " AS date)"
}

// sumOf is a sum SQL Server's indexed view accepts: never of a value that
// may be null.
func sumOf(driver, col string) string {
	if driver == "sqlserver" || driver == "mssql" {
		return "SUM(ISNULL(" + col + ", 0))"
	}
	return "sum(" + col + ")"
}

func countRows(driver string) string {
	switch driver {
	case "sqlserver", "mssql":
		return "COUNT_BIG(*)"
	case "clickhouse":
		return "count()"
	}
	return "count(*)"
}

// joinAnd is "a", "a and b", "a, b and c".
func joinAnd(xs []string) string {
	if len(xs) < 2 {
		return strings.Join(xs, "")
	}
	return strings.Join(xs[:len(xs)-1], ", ") + " and " + xs[len(xs)-1]
}
