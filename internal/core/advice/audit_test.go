// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests each rule on the evidence that should trigger it, and on what should not.

package advice_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gsoultan/cronos/internal/core/advice"
	"github.com/gsoultan/cronos/internal/core/workload"
)

var now = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func query(fp, driver, sql string) workload.Query {
	return workload.Query{Fingerprint: fp, Project: "finance", Source: "warehouse", Driver: driver,
		SQL: workload.Normalize(sql), Reports: []string{"sales"}, Runs: 700, P95MS: 1200, MeanMS: 900, RowsPerRun: 1}
}

func orders(rows int64) workload.Table {
	return workload.Table{Schema: "public", Name: "orders", Rows: rows,
		Indexes: []workload.Index{{Name: "orders_pkey", Columns: []string{"id"}, Primary: true}},
		Columns: []workload.Column{{Name: "id", Type: "bigint", Distinct: -1}, {Name: "sku", Type: "text", Distinct: 20000},
			{Name: "region", Type: "text", Distinct: 3}, {Name: "name", Type: "text"},
			{Name: "ordered_at", Type: "timestamp with time zone", Distinct: -1}},
		Analyzed: &now}
}

func plan(q workload.Query, t workload.Table, nodes ...workload.Node) workload.Inspection {
	return workload.Inspection{Project: q.Project, Source: q.Source, Driver: q.Driver,
		Fingerprint: q.Fingerprint, Nodes: nodes, Tables: []workload.Table{t}}
}

func audit(qs []workload.Query, ps ...workload.Inspection) []advice.Recommendation {
	return advice.Audit(advice.Input{Days: 7, Queries: qs, Plans: ps, Now: now})
}

func only(t *testing.T, recs []advice.Recommendation, kind advice.Kind) advice.Recommendation {
	t.Helper()
	var got []advice.Recommendation
	for _, r := range recs {
		if r.Kind == kind {
			got = append(got, r)
		}
	}
	if len(got) != 1 {
		t.Fatalf("want one %s recommendation, got %d: %+v", kind, len(got), recs)
	}
	return got[0]
}

func none(t *testing.T, recs []advice.Recommendation, kind advice.Kind) {
	t.Helper()
	for _, r := range recs {
		if r.Kind == kind {
			t.Fatalf("want no %s recommendation, got %+v", kind, r)
		}
	}
}

func scan(table string, rows float64, cond string) workload.Node {
	return workload.Node{Op: "Seq Scan", Table: table, Full: true, Rows: rows, Condition: workload.Normalize(cond)}
}

func TestASelectiveFilterOnAFullScanGetsAnIndex(t *testing.T) {
	q := query("a", "postgres", "SELECT sum(amount) FROM orders WHERE sku = 'X-1' AND ordered_at >= '2026-01-01'")
	r := only(t, audit([]workload.Query{q}, plan(q, orders(300000), scan("orders", 15, "sku = 'X-1'"))), advice.Index)
	if r.Fix.SQL != `CREATE INDEX CONCURRENTLY "ix_orders_sku_ordered_at" ON "orders" ("sku", "ordered_at");` || !r.Fix.Online {
		t.Fatalf("fix: %q", r.Fix.SQL)
	}
	if r.Saving.RunsPerWeek != 700 || r.Saving.MSPerWeek <= 0 || !r.Saving.Estimated || r.Severity != advice.Medium {
		t.Fatalf("saving: %+v %s", r.Saving, r.Severity)
	}
	if len(r.Evidence) != 4 || r.Reports[0] != "sales" {
		t.Fatalf("evidence: %+v", r.Evidence)
	}
}

func TestAnIndexIsNotProposedWhereItWouldNotHelp(t *testing.T) {
	region := query("a", "postgres", "SELECT sum(amount) FROM orders WHERE region = 'EMEA'")
	small := query("b", "postgres", "SELECT sum(amount) FROM orders WHERE sku = 'X'")
	covered := query("c", "postgres", "SELECT sum(amount) FROM orders WHERE id = 7")
	recs := audit([]workload.Query{region, small, covered},
		plan(region, orders(300000), scan("orders", 100000, "region = 'EMEA'")),
		plan(small, orders(800), scan("orders", 1, "sku = 'X'")),
		plan(covered, orders(300000), scan("orders", 1, "id = 7")))
	none(t, recs, advice.Index)
}

func TestOneIndexForTwoStatementsIsOneRecommendation(t *testing.T) {
	a := query("a", "postgres", "SELECT sum(amount) FROM orders WHERE sku = 'X'")
	b := query("b", "postgres", "SELECT count(*) FROM orders WHERE sku = 'Y'")
	b.Reports = []string{"stock"}
	r := only(t, audit([]workload.Query{a, b},
		plan(a, orders(300000), scan("orders", 15, "sku = 'X'")),
		plan(b, orders(300000), scan("orders", 15, "sku = 'Y'"))), advice.Index)
	if len(r.Statements) != 2 || len(r.Reports) != 2 || r.Saving.RunsPerWeek != 1400 {
		t.Fatalf("merged: %+v", r)
	}
}

func TestSQLServerKeepsItsOwnSuggestionAndBuildsOnline(t *testing.T) {
	q := query("a", "sqlserver", "SELECT region, SUM(amount) FROM orders WHERE region = @p1 GROUP BY region")
	t0 := orders(300000)
	t0.Schema = "dbo"
	p := plan(q, t0, workload.Node{Op: "Clustered Index Scan", Table: "orders", Full: true, Rows: 2000, Examined: 300000})
	p.Missing = []workload.Missing{{Table: "orders", Equality: []string{"region"}, Include: []string{"amount"}, Impact: 80}}
	r := only(t, audit([]workload.Query{q}, p), advice.Index)
	if r.Fix.SQL != "CREATE NONCLUSTERED INDEX [ix_orders_region] ON [orders] ([region]) INCLUDE ([amount]) WITH (ONLINE = ON);" {
		t.Fatalf("fix: %q", r.Fix.SQL)
	}
}

func TestClickHouseGetsASkipIndexForAColumnOutsideTheSortKey(t *testing.T) {
	q := query("a", "clickhouse", "SELECT sum(amount) FROM orders WHERE region = 'EMEA'")
	tb := workload.Table{Schema: "shop", Name: "orders", Rows: 5000000, SortKey: "customer_id, ordered_at",
		Partitions: 8, Parts: 2000, Columns: []workload.Column{{Name: "region", Type: "LowCardinality(String)"}, {Name: "customer_id", Type: "UInt32"}}}
	recs := audit([]workload.Query{q}, plan(q, tb, workload.Node{Op: "ReadFromMergeTree", Table: "orders", Full: true, GranulesRead: 610, GranulesTotal: 610}))
	r := only(t, recs, advice.Index)
	if !strings.Contains(r.Fix.SQL, "ADD INDEX `ix_orders_region` `region` TYPE bloom_filter") || !strings.Contains(r.Fix.SQL, "MATERIALIZE INDEX") {
		t.Fatalf("fix: %q", r.Fix.SQL)
	}
	only(t, recs, advice.Parts)
	tb.Indexes = []workload.Index{{Name: "ix_orders_region", Columns: []string{"region"}}}
	r = only(t, audit([]workload.Query{q}, plan(q, tb, workload.Node{Op: "ReadFromMergeTree", Table: "orders", Full: true, GranulesRead: 610, GranulesTotal: 610})), advice.Index)
	if !strings.Contains(r.Fix.SQL, "ADD PROJECTION `p_region` (SELECT * ORDER BY `region`)") {
		t.Fatalf("a skip index that skips nothing should give way to a projection: %q", r.Fix.SQL)
	}
	keyed := query("b", "clickhouse", "SELECT sum(amount) FROM orders WHERE customer_id = 7")
	none(t, audit([]workload.Query{keyed}, plan(keyed, tb, workload.Node{Op: "ReadFromMergeTree", Table: "orders", GranulesRead: 600, GranulesTotal: 610})), advice.Index)
}

func TestAWrappedColumnIsRewrittenOrGetsAnExpressionIndex(t *testing.T) {
	q := query("a", "postgres", "SELECT * FROM orders WHERE lower(name) = 'acme'")
	r := only(t, audit([]workload.Query{q}, plan(q, orders(300000), scan("orders", 5, "lower(name) = 'acme'"))), advice.Rewrite)
	if r.Fix.SQL != `CREATE INDEX CONCURRENTLY "ix_orders_lower_name" ON "orders" ((lower("name")));` {
		t.Fatalf("fix: %q", r.Fix.SQL)
	}
	d := query("b", "postgres", "SELECT * FROM orders WHERE date_trunc('month', ordered_at) = '2026-01-01'")
	r = only(t, audit([]workload.Query{d}, plan(d, orders(300000), scan("orders", 5, "x"))), advice.Rewrite)
	if r.Fix.SQL != "" || !strings.Contains(r.Fix.Notes[0], "ordered_at >= start") {
		t.Fatalf("a date function should be rewritten as a range: %+v", r.Fix)
	}
}

func TestSQLServerImplicitConversionIsNamed(t *testing.T) {
	q := query("a", "sqlserver", "SELECT * FROM orders WHERE region = @p1")
	n := workload.Node{Op: "Clustered Index Scan", Table: "orders", Full: true, Rows: 100000,
		Condition: workload.Normalize("CONVERT_IMPLICIT(nvarchar(8),shop.dbo.orders.region,0)=N'EMEA'")}
	r := only(t, audit([]workload.Query{q}, plan(q, orders(300000), n)), advice.Rewrite)
	if r.Title != "Compare region without converting it" {
		t.Fatalf("%+v", r)
	}
}

func TestOldOrWrongStatisticsAreRefreshed(t *testing.T) {
	q := query("a", "mysql", "SELECT * FROM orders WHERE region = 'EMEA'")
	old := orders(300000)
	month := now.Add(-30 * 24 * time.Hour)
	old.Analyzed = &month
	r := only(t, audit([]workload.Query{q}, plan(q, old, scan("orders", 100000, "region = ?"))), advice.Statistics)
	if r.Fix.SQL != "ANALYZE TABLE `orders`;" {
		t.Fatalf("fix: %q", r.Fix.SQL)
	}
	off := query("b", "postgres", "SELECT * FROM orders WHERE region = 'EMEA'")
	off.RowsPerRun = 90000
	r = only(t, audit([]workload.Query{off}, plan(off, orders(300000), scan("orders", 50, "region = ?"))), advice.Statistics)
	if !strings.Contains(r.Evidence[0].Detail, "expected 50 rows") {
		t.Fatalf("%+v", r.Evidence)
	}
	none(t, audit([]workload.Query{query("c", "postgres", "SELECT * FROM orders")}, plan(query("c", "postgres", ""), orders(300000))), advice.Statistics)
}

func TestALargeTableReadByDateRangeIsPartitionedByMonth(t *testing.T) {
	for driver, want := range map[string]string{
		"postgres":   `PARTITION BY RANGE ("ordered_at")`,
		"mysql":      "PARTITION BY RANGE (TO_DAYS(`ordered_at`))",
		"sqlserver":  "CREATE PARTITION FUNCTION [pf_orders_month] (timestamp with time zone)",
		"clickhouse": "PARTITION BY toYYYYMM(`ordered_at`) ORDER BY tuple()",
	} {
		q := query("a", driver, "SELECT sum(amount) FROM orders WHERE ordered_at >= '2026-01-01' AND ordered_at < '2026-02-01'")
		r := only(t, audit([]workload.Query{q}, plan(q, orders(5000000))), advice.Partition)
		if !strings.Contains(r.Fix.SQL, want) || !r.Fix.Script || len(r.Fix.Notes) == 0 {
			t.Errorf("%s: %q", driver, r.Fix.SQL)
		}
	}
	q := query("b", "postgres", "SELECT sum(amount) FROM orders WHERE ordered_at >= '2026-01-01'")
	none(t, audit([]workload.Query{q}, plan(q, orders(200000))), advice.Partition)
}

func TestAPartitionedTableTheStatementDoesNotFilterByIsFlagged(t *testing.T) {
	tb := orders(5000000)
	tb.PartitionKey, tb.Partitions = "RANGE (ordered_at)", 24
	q := query("a", "postgres", "SELECT sum(amount) FROM orders WHERE region = 'EMEA'")
	r := only(t, audit([]workload.Query{q}, plan(q, tb)), advice.Partition)
	if r.Title != "Queries on orders read every partition" {
		t.Fatalf("%+v", r)
	}
	pruned := query("b", "postgres", "SELECT sum(amount) FROM orders WHERE ordered_at >= '2026-01-01'")
	none(t, audit([]workload.Query{pruned}, plan(pruned, tb)), advice.Partition)
}

func TestTimeoutsAndCapsAreReportedWithoutAPlan(t *testing.T) {
	q := query("a", "postgres", "SELECT * FROM orders")
	q.Timeouts, q.Capped = 120, 3
	recs := audit([]workload.Query{q})
	r := only(t, recs, advice.Limit)
	if r.Severity != advice.High || len(r.Evidence) != 2 || len(recs) != 1 {
		t.Fatalf("%+v", recs)
	}
}

func TestIdentifiersAreQuoted(t *testing.T) {
	q := query("a", "postgres", `SELECT * FROM "we""ird" WHERE sku = 'X'`)
	tb := orders(300000)
	tb.Name = `we"ird`
	r := only(t, audit([]workload.Query{q}, plan(q, tb, scan(`we"ird`, 15, "sku = ?"))), advice.Index)
	if !strings.Contains(r.Fix.SQL, `ON "we""ird" ("sku")`) {
		t.Fatalf("fix: %q", r.Fix.SQL)
	}
}
