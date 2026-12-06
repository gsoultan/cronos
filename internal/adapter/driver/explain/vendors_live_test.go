// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Each vendor's plan of a filter on an unindexed column, read live.

package explain_test

import (
	"testing"

	"github.com/gsoultan/cronos/internal/core/workload"
)

func TestPostgresSaysTheFilterScansTheWholeTable(t *testing.T) {
	db := live(t, "CRONOS_POSTGRES_DSN", "caduceus")
	exec(t, db, `DROP TABLE IF EXISTS explain_orders`,
		`CREATE TABLE explain_orders (id bigint PRIMARY KEY, customer_id int, region text, amount numeric, ordered_at timestamptz)`,
		`CREATE INDEX explain_orders_customer ON explain_orders (customer_id)`,
		`INSERT INTO explain_orders SELECT g, g % 5000, (ARRAY['EMEA','APAC','AMER'])[1 + g % 3], g % 997, now() - (g || ' minutes')::interval FROM generate_series(1, 60000) g`,
		`ANALYZE explain_orders`)
	in := inspect(t, "postgres", db, `SELECT region, sum(amount) FROM explain_orders WHERE region = $1 GROUP BY region`, "EMEA")
	scan := scanOf(t, in, "explain_orders")
	if !scan.Full || !has(scan.Columns, "region") {
		t.Fatalf("want a full scan filtered on region, got %+v", scan)
	}
	tb := tableOf(t, in, "explain_orders")
	if tb.Rows < 50000 || len(tb.Indexes) != 2 || tb.Analyzed == nil || !has(colNames(tb), "region") {
		t.Fatalf("catalogue: %+v", tb)
	}
	seek := scanOf(t, inspect(t, "postgres", db, `SELECT * FROM explain_orders WHERE customer_id = $1`, 7), "explain_orders")
	if seek.Full || seek.Index != "explain_orders_customer" {
		t.Fatalf("want the customer index, got %+v", seek)
	}
}

func TestMySQLSaysTheFilterScansTheWholeTable(t *testing.T) {
	db := live(t, "CRONOS_MYSQL_DSN", "caduceus-mysql")
	exec(t, db, `DROP TABLE IF EXISTS explain_orders`,
		`CREATE TABLE explain_orders (id bigint PRIMARY KEY, customer_id int, region varchar(8), amount decimal(10,2), ordered_at datetime, KEY explain_orders_customer (customer_id))`,
		`INSERT /*+ SET_VAR(cte_max_recursion_depth = 100000) */ INTO explain_orders WITH RECURSIVE g(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM g WHERE n < 30000)
		 SELECT n, n % 5000, ELT(1 + n % 3, 'EMEA', 'APAC', 'AMER'), n % 997, NOW() - INTERVAL n MINUTE FROM g`,
		`ANALYZE TABLE explain_orders`)
	in := inspect(t, "mysql", db, `SELECT region, SUM(amount) FROM explain_orders WHERE region = ? GROUP BY region`, "EMEA")
	scan := scanOf(t, in, "explain_orders")
	if !scan.Full || !has(scan.Columns, "region") || scan.Examined < 10000 {
		t.Fatalf("want a full scan filtered on region, got %+v", scan)
	}
	tb := tableOf(t, in, "explain_orders")
	if tb.Engine != "InnoDB" || len(tb.Indexes) != 2 || !has(colNames(tb), "region") {
		t.Fatalf("catalogue: %+v", tb)
	}
	seek := scanOf(t, inspect(t, "mysql", db, `SELECT * FROM explain_orders WHERE customer_id = ?`, 7), "explain_orders")
	if seek.Full || seek.Index != "explain_orders_customer" {
		t.Fatalf("want the customer index, got %+v", seek)
	}
}

func TestSQLServerSaysTheFilterScansAndWhichIndexIsMissing(t *testing.T) {
	db := live(t, "CRONOS_SQLSERVER_DSN", "caduceus-sqlserver")
	exec(t, db, `DROP TABLE IF EXISTS explain_orders`,
		`CREATE TABLE explain_orders (id bigint PRIMARY KEY, customer_id int, region nvarchar(8), amount decimal(10,2), ordered_at datetime2)`,
		`CREATE INDEX explain_orders_customer ON explain_orders (customer_id)`,
		`WITH g AS (SELECT TOP 60000 ROW_NUMBER() OVER (ORDER BY (SELECT NULL)) AS n FROM sys.all_objects a CROSS JOIN sys.all_objects b)
		 INSERT INTO explain_orders SELECT n, n % 5000, CHOOSE(1 + n % 3, 'EMEA', 'APAC', 'AMER'), n % 997, DATEADD(minute, -n, SYSDATETIME()) FROM g`,
		`UPDATE STATISTICS explain_orders`)
	in := inspect(t, "sqlserver", db, `SELECT region, SUM(amount) FROM explain_orders WHERE region = @p1 GROUP BY region`, "EMEA")
	scan := scanOf(t, in, "explain_orders")
	if !scan.Full || !has(scan.Columns, "region") {
		t.Fatalf("want a full scan filtered on region, got %+v", scan)
	}
	if len(in.Missing) == 0 || !has(in.Missing[0].Equality, "region") {
		t.Fatalf("want SQL Server's missing index on region, got %+v", in.Missing)
	}
	tb := tableOf(t, in, "explain_orders")
	if tb.Rows != 60000 || len(tb.Indexes) != 2 || !has(colNames(tb), "ordered_at") {
		t.Fatalf("catalogue: %+v", tb)
	}
	// The connection the plan was read on went back to the pool with
	// SHOWPLAN off: a query on it returns rows, not a plan.
	db.SetMaxOpenConns(1)
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM explain_orders`).Scan(&n); err != nil || n != 60000 {
		t.Fatalf("pooled connection after a plan: %d, %v", n, err)
	}
}

func TestClickHouseSaysHowManyGranulesTheFilterRead(t *testing.T) {
	db := live(t, "CRONOS_CLICKHOUSE_DSN", "caduceus-clickhouse")
	exec(t, db, `DROP TABLE IF EXISTS explain_orders`,
		`CREATE TABLE explain_orders (id UInt64, customer_id UInt32, region String, amount Float64, ordered_at DateTime)
		 ENGINE = MergeTree PARTITION BY toYYYYMM(ordered_at) ORDER BY (customer_id, ordered_at)`,
		`INSERT INTO explain_orders SELECT number, number % 5000, ['EMEA','APAC','AMER'][1 + number % 3], number % 997,
		 now() - toIntervalMinute(number) FROM numbers(300000)`)
	in := inspect(t, "clickhouse", db, `SELECT region, sum(amount) FROM explain_orders WHERE region = ? GROUP BY region`, "EMEA")
	scan := scanOf(t, in, "explain_orders")
	if !scan.Full || scan.GranulesTotal == 0 {
		t.Fatalf("want every granule read, got %+v", scan)
	}
	keyed := scanOf(t, inspect(t, "clickhouse", db, `SELECT count() FROM explain_orders WHERE customer_id = ?`, 7), "explain_orders")
	if keyed.Full || keyed.GranulesRead >= keyed.GranulesTotal || len(keyed.KeyUsed) == 0 {
		t.Fatalf("want the sort key to skip granules, got %+v", keyed)
	}
	tb := tableOf(t, in, "explain_orders")
	if tb.Rows != 300000 || tb.PartitionKey == "" || tb.SortKey == "" || tb.Partitions < 2 || !has(colNames(tb), "ordered_at") {
		t.Fatalf("catalogue: %+v", tb)
	}
}

func colNames(tb workload.Table) []string {
	out := make([]string, len(tb.Columns))
	for i, c := range tb.Columns {
		out[i] = c.Name
	}
	return out
}
