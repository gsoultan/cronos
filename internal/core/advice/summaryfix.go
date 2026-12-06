// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The summary each database keeps best, written out, and what to do after.

package advice

import (
	"fmt"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

/*
summaryFix is the summary for driver, as a script to review: Postgres's
materialized view, MySQL's table, SQL Server's indexed view, ClickHouse's
summing table fed by a materialized view. Never run by Cronos: a report has to
be pointed at it, and someone has to decide how current it must be.
*/
func summaryFix(driver string, t workload.Table, keep []grouping, ms []measure) (Fix, bool) {
	c, ok := columnsFor(driver, keep, ms)
	if !ok {
		return Fix{}, false
	}
	name := summaryName(t.Name, keep)
	var sql string
	var notes []string
	switch driver {
	case "postgres", "pgx":
		sql, notes = postgresSummary(t, name, c, len(keep) > 0)
	case "mysql":
		sql, notes = mysqlSummary(t, name, c, len(keep) > 0)
	case "sqlserver", "mssql":
		if len(keep) == 0 {
			return Fix{}, false
		}
		sql, notes = sqlserverSummary(t, name, c)
	case "clickhouse":
		sql, notes = clickhouseSummary(t, name, c)
	default:
		return Fix{}, false
	}
	notes = append(notes,
		fmt.Sprintf("Then point the report's dataset at %s instead of %s. Its measures read the summary's columns: %s.",
			name, t.Name, joinAnd(c.readsAs)),
		"If a few minutes' delay is fine and readers open the same views over and over, a longer live interval on the report (live: 5m) lets every open screen share one read, with no change to the database.")
	return Fix{SQL: sql, Script: true, Notes: notes}, true
}

func summaryName(table string, keep []grouping) string {
	if len(keep) == 0 {
		return table + "_totals"
	}
	cols := make([]string, len(keep))
	for i, g := range keep {
		cols[i] = g.Col
	}
	n := table + "_by_" + strings.Join(cols, "_")
	if len(n) > 60 {
		n = n[:51] + fmt.Sprintf("_%08x", fnv(n))
	}
	return n
}

// selectFrom is the summary's query: its columns from t, grouped.
func selectFrom(driver string, t workload.Table, c summaryCols) string {
	from := qualified(driver, t.Schema, t.Name)
	if driver == "sqlserver" || driver == "mssql" {
		from = twoPart(t.Schema, t.Name)
	}
	q := "SELECT " + strings.Join(c.sel, ", ") + "\nFROM " + from
	if len(c.group) > 0 {
		q += "\nGROUP BY " + strings.Join(c.group, ", ")
	}
	return q
}

// keyCols are the summary's own names for what it groups by.
func keyCols(c summaryCols) string {
	names := make([]string, len(c.group))
	for i, s := range c.sel[:len(c.group)] {
		names[i] = s
		if at := strings.LastIndex(s, " AS "); at >= 0 {
			names[i] = s[at+4:]
		}
	}
	return strings.Join(names, ", ")
}

func postgresSummary(t workload.Table, name string, c summaryCols, keyed bool) (string, []string) {
	view := qualified("postgres", t.Schema, name)
	l := []string{"CREATE MATERIALIZED VIEW " + view + " AS", selectFrom("postgres", t, c) + ";"}
	refresh := "REFRESH MATERIALIZED VIEW " + view + ";"
	if keyed {
		l = append(l, "CREATE UNIQUE INDEX "+quote("postgres", keyName(name))+" ON "+view+" ("+keyCols(c)+");")
		refresh = "REFRESH MATERIALIZED VIEW CONCURRENTLY " + view + ";"
	}
	l = append(l, "-- Refresh it on a schedule, as often as the reports need it current:", "-- "+refresh)
	return lines(l...), []string{
		"The view holds the table as it was at the last refresh; rows written since are not in it until the next.",
		"CONCURRENTLY lets reports read the view while it refreshes; it needs the unique index above.",
		"pg_cron, or any job runner the database team already uses, can run the refresh."}
}

func mysqlSummary(t workload.Table, name string, c summaryCols, keyed bool) (string, []string) {
	q := func(s string) string { return quote("mysql", s) }
	l := []string{"CREATE TABLE " + q(name) + " AS", selectFrom("mysql", t, c) + ";"}
	if keyed {
		l = append(l, "CREATE INDEX "+q(keyName(name))+" ON "+q(name)+" ("+keyCols(c)+");")
	}
	l = append(l, "-- Rebuild it as often as the reports need it current, for example nightly:",
		"-- CREATE TABLE "+q(name+"_next")+" LIKE "+q(name)+"; INSERT INTO "+q(name+"_next")+" SELECT ...;",
		"-- RENAME TABLE "+q(name)+" TO "+q(name+"_old")+", "+q(name+"_next")+" TO "+q(name)+"; DROP TABLE "+q(name+"_old")+";")
	return lines(l...), []string{
		"The table holds the data as it was when it was built; rows written since are not in it until the next rebuild.",
		"Building the next copy and renaming it in one statement means reports never read a half-built summary.",
		"An event (CREATE EVENT … ON SCHEDULE EVERY 1 DAY) or the job runner the team already uses can run the rebuild."}
}

func sqlserverSummary(t workload.Table, name string, c summaryCols) (string, []string) {
	view := twoPart(t.Schema, name)
	return lines(
			"CREATE VIEW "+view+" WITH SCHEMABINDING AS",
			selectFrom("sqlserver", t, c)+";",
			"CREATE UNIQUE CLUSTERED INDEX "+quote("sqlserver", keyName(name))+" ON "+view+" ("+keyCols(c)+");"),
		[]string{
			"An indexed view is kept current by SQL Server as rows are written, so it is never behind; each write to the table costs a little more.",
			"Standard Edition reads the view only when the query names it WITH (NOEXPAND); the report's dataset should say so."}
}

func clickhouseSummary(t workload.Table, name string, c summaryCols) (string, []string) {
	q := func(s string) string { return quote("clickhouse", s) }
	order := "tuple()"
	if len(c.group) > 0 {
		order = "(" + keyCols(c) + ")"
	}
	sel := selectFrom("clickhouse", t, c)
	return lines(
			"CREATE TABLE "+q(name)+" ENGINE = SummingMergeTree ORDER BY "+order+" AS",
			sel+";",
			"CREATE MATERIALIZED VIEW "+q(name+"_feed")+" TO "+q(name)+" AS",
			sel+";"),
		[]string{
			"The materialized view adds each insert to the summary as it arrives, so it is never behind.",
			"Rows inserted between the two statements are missed: create them in a quiet moment.",
			"ClickHouse merges the summary's rows in the background, so a report always sums its columns rather than reading them as they are."}
}

func twoPart(schema, name string) string {
	if schema == "" {
		schema = "dbo"
	}
	return quote("sqlserver", schema) + "." + quote("sqlserver", name)
}

// summaryEvidence is what the rule saw: how often readers wait, on what, and
// how much smaller the summary would be.
func summaryEvidence(s subject, t workload.Table, keep []grouping, size float64, known bool) []Check {
	by := "with nothing to group by: one row"
	if len(keep) > 0 {
		by = fmt.Sprintf("about %s rows", rows(int64(size)))
		if !known {
			by = "far fewer rows, though the database did not say how many distinct values each column holds"
		}
	}
	return []Check{
		{Name: "Opened often", Passed: true,
			Detail: fmt.Sprintf("Readers ran it %.0f times a week, and waited %s at the 95th percentile.", s.weekly, ms(s.q.P95MS))},
		{Name: "Reads much to return little", Passed: true,
			Detail: fmt.Sprintf("Each run sums %s's %s rows to return about %.0f.", t.Name, rows(t.Rows), s.q.RowsPerRun)},
		{Name: "Summary is small", Passed: true, Detail: "Grouped as the reports ask, the summary holds " + by + "."},
	}
}

func ms(v float64) string {
	if v >= 1000 {
		return fmt.Sprintf("%.1f s", v/1000)
	}
	return fmt.Sprintf("%.0f ms", v)
}

// keyName is ix_<summary>, the index on what the summary groups by.
func keyName(summary string) string { return strings.TrimSuffix(indexName(summary), "_") }
