// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests the summary rule: when a summary is worth keeping, what it holds on
// each database, and when it is not offered.

package advice_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

// A block's statement, as Cronos writes it: the dataset inside, the report's
// filters and grouping outside.
const byRegion = `SELECT region, sum(amount) AS v, avg(amount) AS a, count(*) AS n
FROM (SELECT id, sku, region, amount, ordered_at FROM sales) AS b
WHERE sku = 'S-1' AND ordered_at >= '2026-01-01' AND ordered_at < '2026-02-01'
GROUP BY region`

func sales(changed int64) workload.Table {
	at := now.Add(-24 * time.Hour)
	return workload.Table{Schema: "public", Name: "sales", Rows: 2_000_000, Analyzed: &at, Changed: &changed,
		Columns: []workload.Column{{Name: "id", Type: "bigint", Distinct: -1}, {Name: "sku", Type: "text", Distinct: 40},
			{Name: "region", Type: "text", Distinct: 5}, {Name: "amount", Type: "numeric", Distinct: -0.5},
			{Name: "ordered_at", Type: "timestamp", Distinct: 400}}}
}

func opened(driver, sql string) workload.Query {
	q := query("s", driver, sql)
	q.Origins, q.Runs, q.P95MS, q.RowsPerRun = []workload.Origin{workload.Portal}, 120, 900, 5
	return q
}

func TestAReportOpenedOftenOnQuietDataGetsASummary(t *testing.T) {
	q := opened("postgres", byRegion)
	r := only(t, audit([]workload.Query{q}, plan(q, sales(1000))), advice.Summary)
	if r.Title != "Keep a summary of sales by region, sku and ordered_at (by day)" || !r.Fix.Script || r.Fix.Runnable() {
		t.Fatalf("title %q script %v", r.Title, r.Fix.Script)
	}
	for _, want := range []string{
		`CREATE MATERIALIZED VIEW "sales_by_region_sku_ordered_at" AS`,
		`SELECT "region", "sku", date_trunc('day', "ordered_at")::date AS "ordered_at_day", sum("amount") AS "amount_sum", count("amount") AS "amount_count", count(*) AS "row_count"`,
		`GROUP BY "region", "sku", date_trunc('day', "ordered_at")::date;`,
		`CREATE UNIQUE INDEX "ix_sales_by_region_sku_ordered_at" ON "sales_by_region_sku_ordered_at" ("region", "sku", "ordered_at_day");`,
		`-- REFRESH MATERIALIZED VIEW CONCURRENTLY "sales_by_region_sku_ordered_at";`,
	} {
		if !strings.Contains(r.Fix.SQL, want) {
			t.Fatalf("want %s in\n%s", want, r.Fix.SQL)
		}
	}
	notes := strings.Join(r.Fix.Notes, "\n")
	if !strings.Contains(notes, "avg(amount) is sum(amount_sum) / sum(amount_count)") || !strings.Contains(notes, "live: 5m") {
		t.Fatalf("notes: %s", notes)
	}
	// 5 regions × 40 SKUs × 400 days is 80,000 rows, a twenty-fifth of the table.
	if r.Saving.PredictedMS != 36 || r.Saving.RunsPerWeek != 120 {
		t.Fatalf("saving: %+v", r.Saving)
	}
	fresh := r.Evidence[len(r.Evidence)-1]
	if !fresh.Passed || !strings.HasPrefix(fresh.Detail, "Less than 0.1% of sales's rows") {
		t.Fatalf("freshness: %+v", fresh)
	}
}

func TestASummaryIsNotOfferedWhereItWouldNotHelp(t *testing.T) {
	cases := map[string]func() (workload.Query, workload.Table){
		"only a schedule runs it": func() (workload.Query, workload.Table) {
			q := opened("postgres", byRegion)
			q.Origins = []workload.Origin{workload.Schedule}
			return q, sales(0)
		},
		"readers barely wait": func() (workload.Query, workload.Table) {
			q := opened("postgres", byRegion)
			q.P95MS = 80
			return q, sales(0)
		},
		"the table is rewritten hourly": func() (workload.Query, workload.Table) {
			return opened("postgres", byRegion), sales(2_000_000)
		},
		"a distinct count cannot be added up": func() (workload.Query, workload.Table) {
			return opened("postgres", "SELECT count(DISTINCT sku) FROM (SELECT sku FROM sales) AS b"), sales(0)
		},
		"grouped by a near-unique column": func() (workload.Query, workload.Table) {
			return opened("postgres", "SELECT id, sum(amount) FROM (SELECT id, amount FROM sales) AS b GROUP BY id"), sales(0)
		},
		"not an aggregate": func() (workload.Query, workload.Table) {
			return opened("postgres", "SELECT sku, amount FROM (SELECT sku, amount FROM sales) AS b WHERE sku = 'x'"), sales(0)
		},
		"a column the table does not have": func() (workload.Query, workload.Table) {
			return opened("postgres", "SELECT sum(amount) FROM (SELECT * FROM sales) AS b WHERE customer = 'x'"), sales(0)
		},
		"SQLite keeps no summaries": func() (workload.Query, workload.Table) {
			return opened("sqlite", byRegion), sales(0)
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			q, tbl := c()
			none(t, audit([]workload.Query{q}, plan(q, tbl)), advice.Summary)
		})
	}
}

func TestMySQLIsOfferedARebuiltTableWhenLastWriteIsOld(t *testing.T) {
	q := opened("mysql", "SELECT sum(amount) AS v FROM (SELECT sku, amount FROM sales) AS b WHERE sku = 'S-1'")
	tbl := sales(0)
	tbl.Changed, tbl.Analyzed = nil, nil
	old := now.Add(-5 * time.Hour)
	tbl.Written = &old
	r := only(t, audit([]workload.Query{q}, plan(q, tbl)), advice.Summary)
	if !strings.HasPrefix(r.Fix.SQL, "CREATE TABLE `sales_by_sku` AS\nSELECT `sku`, sum(`amount`) AS `amount_sum`, count(*) AS `row_count`") {
		t.Fatalf("sql:\n%s", r.Fix.SQL)
	}
	if fresh := r.Evidence[len(r.Evidence)-1]; !fresh.Passed || fresh.Detail != "sales was last written 5 hours ago." {
		t.Fatalf("freshness: %+v", fresh)
	}
	recent := now.Add(-3 * time.Minute)
	tbl.Written = &recent
	none(t, audit([]workload.Query{q}, plan(q, tbl)), advice.Summary)
}

func TestClickHouseAndSQLServerKeepTheSummaryCurrentThemselves(t *testing.T) {
	busy := sales(2_000_000)
	q := opened("clickhouse", byRegion)
	r := only(t, audit([]workload.Query{q}, plan(q, busy)), advice.Summary)
	for _, want := range []string{
		"ENGINE = SummingMergeTree ORDER BY (`region`, `sku`, `ordered_at_day`) AS",
		"toDate(`ordered_at`) AS `ordered_at_day`",
		"CREATE MATERIALIZED VIEW `sales_by_region_sku_ordered_at_feed` TO `sales_by_region_sku_ordered_at` AS",
	} {
		if !strings.Contains(r.Fix.SQL, want) {
			t.Fatalf("want %s in\n%s", want, r.Fix.SQL)
		}
	}
	q = opened("sqlserver", "SELECT region, sum(amount) AS v FROM (SELECT region, amount FROM sales) AS b GROUP BY region")
	busy.Schema = "dbo"
	r = only(t, audit([]workload.Query{q}, plan(q, busy)), advice.Summary)
	for _, want := range []string{
		"CREATE VIEW [dbo].[sales_by_region] WITH SCHEMABINDING AS",
		"SUM(ISNULL([amount], 0)) AS [amount_sum], COUNT_BIG(*) AS [row_count]",
		"CREATE UNIQUE CLUSTERED INDEX [ix_sales_by_region] ON [dbo].[sales_by_region] ([region]);",
	} {
		if !strings.Contains(r.Fix.SQL, want) {
			t.Fatalf("want %s in\n%s", want, r.Fix.SQL)
		}
	}
	// An indexed view keeps no maximum, so none is offered for one.
	q = opened("sqlserver", "SELECT region, max(amount) AS v FROM (SELECT region, amount FROM sales) AS b GROUP BY region")
	none(t, audit([]workload.Query{q}, plan(q, busy)), advice.Summary)
}

func TestASummaryIsMeasuredByTheStatementsItsReportRunsAfter(t *testing.T) {
	hour := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	of := func(fp, report string, runs int64, took time.Duration) workload.Rollup {
		r := rollup("finance", hour.Add(time.Hour), runs, took)
		r.Fingerprint, r.Report = fp, report
		return r
	}
	rec := advice.Recommendation{ID: "s", Kind: advice.Summary, Projects: []advice.Share{{Project: "finance",
		Source: "pg", Statements: []string{"slow"}, Reports: []string{"revenue"}, Saving: advice.Saving{RunsPerWeek: 60, P95MS: 500}}}}
	a := advice.Made(rec, advice.ByHand, "ada", hour, nil)
	// The report's other block ran before the summary; what it runs now is new.
	a.Known = []string{workload.StatementID("finance", "pg", "slow"), workload.StatementID("finance", "pg", "other")}
	a.Measured([]workload.Rollup{
		of("other", "revenue", 60, 300*time.Millisecond),
		of("fromsummary", "revenue", 60, 2*time.Millisecond),
		of("elsewhere", "pipeline", 60, time.Second),
	})
	if a.After == nil || a.After.Runs != 60 || a.After.P95MS > 5 {
		t.Fatalf("after should be the report's 60 reads of the summary: %+v", a.After)
	}
}
