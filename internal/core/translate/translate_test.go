// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests for translate.go and the rules it runs.

package translate_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/gsoultan/cronos/internal/core/translate"
)

const (
	pg = translate.Postgres
	my = translate.MySQL
	ms = translate.SQLServer
	ch = translate.ClickHouse
	sl = translate.SQLite
	dk = translate.DuckDB
)

func must(t *testing.T, sql string, from, to translate.Database) translate.Translation {
	t.Helper()
	tr, err := translate.Translate(sql, from, to)
	if err != nil {
		t.Fatalf("%s to %s: %v", from, to, err)
	}
	return tr
}

// The rewrites, one construct at a time. The proof that each means the same
// on the other side is TestTranslationsAnswerTheSame in driver/sql, against
// real databases; this pins the text so a change to it is a decision.
func TestRewrites(t *testing.T) {
	for _, c := range rewrites {
		t.Run(c.name, func(t *testing.T) {
			if got := must(t, c.in, c.from, c.to).SQL; got != c.want {
				t.Errorf("%s to %s\n got %q\nwant %q", c.from, c.to, got, c.want)
			}
		})
	}
}

var rewrites = []struct {
	name     string
	from, to translate.Database
	in, want string
}{
	{"month to ClickHouse", pg, ch, "SELECT date_trunc('month', d) FROM t", "SELECT toStartOfMonth(d) FROM t"},
	{"week to SQL Server starts on Monday", pg, ms, "SELECT date_trunc('week', d) FROM t",
		"SELECT DATEADD(day, -((DATEPART(weekday, d) + @@DATEFIRST - 2) % 7), CAST(d AS date)) FROM t"},
	{"SQL Server's month idiom", ms, pg, "SELECT DATEADD(month, DATEDIFF(month, 0, d), 0) FROM t",
		"SELECT date_trunc('month', d) FROM t"},
	{"MySQL's month format", my, ch, "SELECT DATE_FORMAT(d, '%Y-%m-01') FROM t", "SELECT toStartOfMonth(d) FROM t"},
	{"SQLite's month format, format first", sl, pg, "SELECT strftime('%Y-%m-01', d) FROM t",
		"SELECT date_trunc('month', d) FROM t"},
	{"cast operator", pg, my, "SELECT x::numeric(10,2) FROM t", "SELECT CAST(x AS DECIMAL(10, 2)) FROM t"},
	{"chained casts", pg, ch, "SELECT x::text::date FROM t", "SELECT CAST(CAST(x AS String) AS Date32) FROM t"},
	{"cast to a whole number rounds", pg, ms, "SELECT x::int FROM t", "SELECT CAST(ROUND(x, 0) AS int) FROM t"},
	{"cast to a whole number cuts off", ms, pg, "SELECT CAST(x AS int) FROM t", "SELECT CAST(trunc(x, 0) AS integer) FROM t"},
	{"quoted names", my, ms, "SELECT `a b` FROM t", "SELECT [a b] FROM t"},
	{"MySQL's double quotes are strings", my, pg, `SELECT "x" FROM t`, "SELECT 'x' FROM t"},
	{"backslash escapes", my, pg, `SELECT 'it\'s' FROM t`, "SELECT 'it''s' FROM t"},
	{"backslash written for ClickHouse", pg, ch, `SELECT 'a\b' FROM t`, `SELECT 'a\\b' FROM t`},
	{"default schema", ms, pg, "SELECT * FROM dbo.t", "SELECT * FROM t"},
	{"other schemas stay", pg, ch, "SELECT * FROM sales.t", "SELECT * FROM sales.t"},
	{"concat for MySQL", pg, my, "SELECT a || '-' || b FROM t", "SELECT CONCAT(a, '-', b) FROM t"},
	{"TOP to LIMIT", ms, pg, "SELECT TOP 5 a FROM t ORDER BY a", "SELECT a FROM t ORDER BY a\nLIMIT 5"},
	{"LIMIT to TOP", pg, ms, "SELECT DISTINCT a FROM t\nLIMIT 5", "SELECT DISTINCT TOP (5) a FROM t"},
	{"MySQL's LIMIT skip, count", my, ch, "SELECT a FROM t LIMIT 10, 5", "SELECT a FROM t\nLIMIT 5 OFFSET 10"},
	{"OFFSET FETCH to LIMIT", ms, my, "SELECT a FROM t ORDER BY a OFFSET 10 ROWS FETCH NEXT 5 ROWS ONLY",
		"SELECT a FROM t ORDER BY a\nLIMIT 5 OFFSET 10"},
	{"a subquery keeps its own cap", pg, ms, "SELECT * FROM (SELECT a FROM t LIMIT 3) x",
		"SELECT * FROM (SELECT TOP (3) a FROM t) x"},
	{"interval for ClickHouse", pg, ch, "SELECT now() - interval '12 months'", "SELECT addMonths(now(), -12)"},
	{"interval for SQL Server", my, ms, "SELECT d + INTERVAL 3 DAY FROM t", "SELECT DATEADD(day, 3, d) FROM t"},
	{"DATE_SUB", my, pg, "SELECT DATE_SUB(d, INTERVAL 3 DAY) FROM t", "SELECT (d + INTERVAL '-3 day') FROM t"},
	{"ILIKE where LIKE ignores case", pg, my, "SELECT 1 FROM t WHERE a ILIKE 'x%'", "SELECT 1 FROM t WHERE a LIKE 'x%'"},
	{"LIKE where it did ignore case", ms, pg, "SELECT 1 FROM t WHERE a LIKE 'x%'", "SELECT 1 FROM t WHERE a ILIKE 'x%'"},
	{"booleans", pg, ms, "SELECT 1 FROM t WHERE a = TRUE", "SELECT 1 FROM t WHERE a = 1"},
	{"NOLOCK", ms, pg, "SELECT a FROM t WITH (NOLOCK)", "SELECT a FROM t"},
	{"FINAL", ch, pg, "SELECT a FROM t FINAL WHERE a > 1", "SELECT a FROM t WHERE a > 1"},
	{"null replacement", ms, ch, "SELECT ISNULL(a, 0) FROM t", "SELECT COALESCE(a, 0) FROM t"},
	{"MySQL's ISNULL is a test", my, pg, "SELECT ISNULL(a) FROM t", "SELECT (a IS NULL) FROM t"},
	{"IF as CASE", my, pg, "SELECT IF(a, 1, 2) FROM t", "SELECT CASE WHEN a THEN 1 ELSE 2 END FROM t"},
	{"IIF as if", ms, ch, "SELECT IIF(a, 1, 2) FROM t", "SELECT if(a, 1, 2) FROM t"},
	{"natural log keeps its base", ms, pg, "SELECT LOG(x) FROM t", "SELECT ln(x) FROM t"},
	{"base-10 log keeps its base", pg, my, "SELECT log(x) FROM t", "SELECT log10(x) FROM t"},
	{"needle first", ms, my, "SELECT CHARINDEX('a', s) FROM t", "SELECT LOCATE('a', s) FROM t"},
	{"case of a search", my, pg, "SELECT LOCATE('a', s) FROM t", "SELECT strpos(lower(s), lower('a')) FROM t"},
	{"string aggregation", my, pg, "SELECT GROUP_CONCAT(DISTINCT a SEPARATOR '|') FROM t",
		"SELECT string_agg(DISTINCT CAST(a AS text), '|') FROM t"},
	{"ClickHouse's conditional aggregates", ch, ms, "SELECT countIf(a > 1), sumIf(b, a > 1) FROM t",
		"SELECT COUNT(CASE WHEN a > 1 THEN 1 END), SUM(CASE WHEN a > 1 THEN b END) FROM t"},
	{"count()", ch, pg, "SELECT count() FROM t", "SELECT COUNT(*) FROM t"},
	{"a date literal ClickHouse reads", pg, ch, "SELECT DATE '2026-01-01'", "SELECT CAST('2026-01-01' AS Date32)"},
	{"date difference", ms, ch, "SELECT DATEDIFF(day, a, b) FROM t", "SELECT dateDiff('day', a, b) FROM t"},
	{"MySQL's DATEDIFF is the other way", my, ms, "SELECT DATEDIFF(b, a) FROM t", "SELECT DATEDIFF(day, a, b) FROM t"},
	{"GROUP BY written out", pg, ms, "SELECT date_trunc('year', d) AS y, COUNT(*) FROM t GROUP BY y",
		"SELECT DATEFROMPARTS(YEAR(d), 1, 1) AS y, COUNT(*) FROM t GROUP BY DATEFROMPARTS(YEAR(d), 1, 1)"},
	{"current date", pg, ms, "SELECT CURRENT_DATE", "SELECT CAST(GETDATE() AS date)"},
	{"DuckDB reads Postgres", pg, dk, "SELECT x::int, date_trunc('month', d) FROM t", "SELECT x::int, date_trunc('month', d) FROM t"},
}

// A hole is the bind argument a caller's value arrives through. Rewriting
// inside one would change what binds where, so a hole is never read.
func TestHolesAndCommentsPassThrough(t *testing.T) {
	in := "SELECT a -- it's {{ not }} a hole\nFROM t /* LIMIT 5 */ WHERE b ILIKE {{ .params.q }} AND c = {{ .params.n }}"
	got := must(t, in, pg, my).SQL
	for _, kept := range []string{"-- it's {{ not }} a hole", "/* LIMIT 5 */", "{{ .params.q }}", "{{ .params.n }}"} {
		if !strings.Contains(got, kept) {
			t.Errorf("%q lost from\n%s", kept, got)
		}
	}
}

func TestTheSameDatabaseChangesNothing(t *testing.T) {
	in := "SELECT  x::int,\n  date_trunc('month', d)  FROM public.t LIMIT 5"
	tr := must(t, in, pg, pg)
	if tr.SQL != in || tr.Changed() {
		t.Errorf("got %q, changes %v", tr.SQL, tr.Changes)
	}
}

// What has no faithful equivalent is said, on the line it is on, and left
// for a person rather than guessed at.
func TestNotesSayWhatToCheck(t *testing.T) {
	cases := []struct {
		name     string
		from, to translate.Database
		in       string
		line     int
		says     string
	}{
		{"a display format", pg, ch, "SELECT a,\n  to_char(d, 'YYYY') FROM t", 2, "to_char"},
		{"order lost in groupArray", my, ch, "SELECT\nGROUP_CONCAT(a ORDER BY a) FROM t", 2, "order"},
		{"ClickHouse's own", ch, pg, "SELECT toYYYYMM(d) FROM t", 1, "toYYYYMM"},
		{"DISTINCT ON", pg, my, "SELECT DISTINCT ON (a) a, b FROM t", 1, "DISTINCT ON"},
		{"an interval SQL Server cannot hold", pg, ms, "SELECT f(INTERVAL '1 day')", 1, "DATEADD"},
		{"skipping rows needs an order", pg, ms, "SELECT a FROM t LIMIT 5 OFFSET 10", 1, "ORDER BY"},
		{"LIKE that starts ignoring case", pg, my, "SELECT 1 FROM t\nWHERE a LIKE 'X%'", 2, "ignores case"},
		{"|| in MySQL", my, pg, "SELECT a || b FROM t", 1, "OR"},
		{"uniq is an estimate", ch, pg, "SELECT uniq(a) FROM t", 1, "estimate"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tr := must(t, c.in, c.from, c.to)
			for _, n := range tr.Notes {
				if strings.Contains(n.Text, c.says) {
					if n.Line != c.line {
						t.Errorf("note on line %d, want %d: %s", n.Line, c.line, n.Text)
					}
					return
				}
			}
			t.Errorf("no note mentions %q; notes: %v\n%s", c.says, tr.Notes, tr.SQL)
		})
	}
}

func TestUnreadableStatementsAreErrors(t *testing.T) {
	for _, in := range []string{"SELECT 'open", "SELECT (a", "SELECT a)", "SELECT /* open", "SELECT {{ .params.x"} {
		if _, err := translate.Translate(in, pg, my); !errors.Is(err, translate.ErrUnreadable) {
			t.Errorf("%q: got %v, want ErrUnreadable", in, err)
		}
	}
}

func TestForDriver(t *testing.T) {
	cases := map[string]translate.Database{"pgx": pg, "postgres": pg, "mssql": ms, "sqlserver": ms,
		"mysql": my, "clickhouse": ch, "sqlite": sl, "object-store": dk, "google-sheets": dk, "synology-office": dk}
	for driver, want := range cases {
		if got, err := translate.ForDriver(driver); err != nil || got != want {
			t.Errorf("%s: got %s, %v", driver, got, err)
		}
	}
	if _, err := translate.ForDriver("oracle"); !errors.Is(err, translate.ErrUnsupported) {
		t.Errorf("oracle: got %v, want ErrUnsupported", err)
	}
	if _, err := translate.Translate("SELECT 1", "oracle", pg); !errors.Is(err, translate.ErrUnsupported) {
		t.Errorf("oracle: got %v, want ErrUnsupported", err)
	}
}
