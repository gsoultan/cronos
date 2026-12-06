// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Tests a table copied between every pair of real databases arrives whole,
// tuned, and readable by the reports moved with it.

package tablecopy_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	_ "github.com/gsoultan/caduceus/clickhouse/stdlib"
	_ "github.com/gsoultan/caduceus/mssql/stdlib"
	_ "github.com/gsoultan/caduceus/mysql/stdlib"
	_ "github.com/gsoultan/caduceus/stdlib"
	_ "modernc.org/sqlite"

	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	"github.com/gsoultan/cronos/internal/adapter/tablecopy"
	"github.com/gsoultan/cronos/internal/core/tables"
	"github.com/gsoultan/cronos/internal/core/translate"
)

// seeded is how many rows each source holds: more than one batch everywhere,
// SQL Server's smallest included.
const seeded = 1500

// report is what a dashboard reads from the copied table, as written for
// Postgres; it is translated to each target and must answer the same there.
const report = `SELECT region, COUNT(*) AS n, SUM(qty) AS q
FROM copy_orders o
WHERE o.ordered_on >= DATE '2026-03-01' AND o.region <> 'none'
GROUP BY region ORDER BY region`

var schemas = map[translate.Database]string{
	translate.Postgres: `CREATE TABLE copy_orders (id int PRIMARY KEY, region varchar(20) NOT NULL, customer varchar(60),
  amount numeric(12,2) NOT NULL, qty int NOT NULL, paid boolean NOT NULL, ordered_on date NOT NULL,
  updated_at timestamp NOT NULL, note text)`,
	translate.MySQL: `CREATE TABLE copy_orders (id int PRIMARY KEY, region varchar(20) NOT NULL, customer varchar(60),
  amount decimal(12,2) NOT NULL, qty int NOT NULL, paid tinyint(1) NOT NULL, ordered_on date NOT NULL,
  updated_at datetime(6) NOT NULL, note text) DEFAULT CHARSET=utf8mb4`,
	translate.SQLServer: `CREATE TABLE copy_orders (id int PRIMARY KEY, region nvarchar(20) NOT NULL, customer nvarchar(60),
  amount decimal(12,2) NOT NULL, qty int NOT NULL, paid bit NOT NULL, ordered_on date NOT NULL,
  updated_at datetime2 NOT NULL, note nvarchar(max))`,
	translate.ClickHouse: `CREATE TABLE copy_orders (id Int32, region LowCardinality(String), customer Nullable(String),
  amount Decimal(12,2), qty Int32, paid Bool, ordered_on Date, updated_at DateTime64(6),
  note Nullable(String)) ENGINE = ReplacingMergeTree(updated_at) ORDER BY id`,
	translate.SQLite: `CREATE TABLE copy_orders (id integer PRIMARY KEY, region varchar(20) NOT NULL, customer text,
  amount decimal(12,2) NOT NULL, qty integer NOT NULL, paid boolean NOT NULL, ordered_on date NOT NULL,
  updated_at datetime NOT NULL, note text)`,
}

func open(t *testing.T) map[translate.Database]*sql.DB {
	t.Helper()
	dsns := map[translate.Database]string{
		translate.Postgres:   os.Getenv("CRONOS_TRANSLATE_POSTGRES"),
		translate.MySQL:      os.Getenv("CRONOS_TRANSLATE_MYSQL"),
		translate.SQLServer:  os.Getenv("CRONOS_TRANSLATE_SQLSERVER"),
		translate.ClickHouse: os.Getenv("CRONOS_TRANSLATE_CLICKHOUSE"),
		translate.SQLite:     filepath.Join(t.TempDir(), "copy.db"),
	}
	out := map[translate.Database]*sql.DB{}
	for d, dsn := range dsns {
		if dsn == "" {
			continue
		}
		db, err := sql.Open(registry.SQLDriver(string(d)), dsn)
		if err != nil {
			t.Fatalf("%s: %v", d, err)
		}
		t.Cleanup(func() { db.Close() })
		db.SetMaxOpenConns(1)
		seed(t, db, d)
		out[d] = db
	}
	return out
}

// row is the i'th seeded row, as SQL literals for d. Every tenth customer is
// missing; every note has a quote and letters outside ASCII.
func row(i int, d translate.Database) string {
	region := []string{"north", "south", "east", "west", "none"}[i%5]
	customer := fmt.Sprintf("'customer %d'", i%97)
	if i%10 == 0 {
		customer = "NULL"
	}
	paid := map[bool]string{true: "1", false: "0"}[i%3 == 0]
	if d == translate.Postgres || d == translate.ClickHouse {
		paid = map[bool]string{true: "true", false: "false"}[i%3 == 0]
	}
	day := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i%150)
	n := ""
	if d == translate.SQLServer {
		n = "N"
	}
	return fmt.Sprintf("(%d, '%s', %s, %d.%02d, %d, %s, '%s', '%s', %s'it''s nº %d — ünï')", i, region, customer,
		i*7%1000, i%100, i%13, paid, day.Format("2006-01-02"), day.Add(time.Duration(i)*time.Minute).Format("2006-01-02 15:04:05"), n, i)
}

func seed(t *testing.T, db *sql.DB, d translate.Database) {
	t.Helper()
	ctx := context.Background()
	for _, name := range []string{"copy_orders", "copy_orders_copy"} {
		if _, err := db.ExecContext(ctx, "DROP TABLE IF EXISTS "+name); err != nil {
			t.Fatalf("%s: %v", d, err)
		}
	}
	if _, err := db.ExecContext(ctx, schemas[d]); err != nil {
		t.Fatalf("%s: %v", d, err)
	}
	for lo := 1; lo <= seeded; lo += 500 {
		vals := make([]string, 0, 500)
		for i := lo; i < lo+500 && i <= seeded; i++ {
			vals = append(vals, row(i, d))
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO copy_orders VALUES "+strings.Join(vals, ", ")); err != nil {
			t.Fatalf("%s: seed: %v", d, err)
		}
	}
}

/*
TestCopiesArriveWholeAndTuned copies a table from every database it can reach
into every other, and requires every row to arrive with the same values, the
DDL the target was given to be accepted, a second copy to change nothing,
and the report written against the source to answer the same against the
copy — read with FINAL on ClickHouse, whose copy keeps a changed row's
versions until it merges them.

SQLite always runs; the others are set by the CRONOS_TRANSLATE_* DSNs that
TestTranslationsAnswerTheSame reads.
*/
func TestCopiesArriveWholeAndTuned(t *testing.T) {
	dbs := open(t)
	if len(dbs) < 2 {
		t.Skip("set at least one CRONOS_TRANSLATE_* DSN — SQLite alone has nothing to copy to")
	}
	for from, src := range dbs {
		for to, dst := range dbs {
			if from == to {
				continue
			}
			t.Run(fmt.Sprintf("%s to %s", from, to), func(t *testing.T) {
				copyOne(t, tablecopy.Side{DB: src, Database: from, Table: "copy_orders"},
					tablecopy.Side{DB: dst, Database: to, Table: "copy_orders_copy"})
			})
		}
	}
}

func copyOne(t *testing.T, from, to tablecopy.Side) {
	ctx := context.Background()
	tbl, err := tablecopy.Describe(ctx, from.DB, from.Database, from.Table)
	if err != nil {
		t.Fatal(err)
	}
	if len(tbl.Key) != 1 || tbl.Key[0] != "id" || len(tbl.Columns) != 9 {
		t.Fatalf("described %+v", tbl)
	}
	usage, err := translate.Read(report, translate.Postgres)
	if err != nil {
		t.Fatal(err)
	}
	uses := tables.UsesOf(usage, "copy_orders")
	distinct, date := tables.Wanted(tbl, uses)
	st, err := tablecopy.Measure(ctx, from.DB, from.Database, from.Table, tbl, distinct, date)
	if err != nil {
		t.Fatal(err)
	}
	if st.Rows != seeded || st.Distinct["region"] != 5 || st.Earliest.IsZero() {
		t.Fatalf("measured %+v", st)
	}
	tu := tables.Tune(tbl, uses, st, to.Database)
	made := tbl
	made.Name = to.Table
	ddl, err := tables.Create(made, tu, st, to.Database)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = to.DB.ExecContext(ctx, "DROP TABLE IF EXISTS "+to.Table)
	if err := tablecopy.Make(ctx, to, ddl); err != nil {
		t.Fatal(err)
	}
	for i := range 2 { // the second copy takes the changed row, and adds none
		if n, err := tablecopy.Copy(ctx, from, to, tbl, tu, nil); err != nil || n != seeded {
			t.Fatalf("copied %d: %v\n%s", n, err, strings.Join(ddl, ";\n"))
		}
		if i == 0 {
			change(t, from)
		}
	}
	same(t, from, to, tu)
	answers(t, from, to, tu)
}

// change updates one row of the source the way each database does: in place,
// or in ClickHouse by inserting its newer version.
func change(t *testing.T, s tablecopy.Side) {
	t.Helper()
	stmt := "UPDATE copy_orders SET amount = 999.99, updated_at = '2027-01-01 00:00:00' WHERE id = 7"
	if s.Database == translate.ClickHouse {
		stmt = `INSERT INTO copy_orders SELECT id, region, customer, 999.99, qty, paid, ordered_on,
  toDateTime64('2027-01-01 00:00:00', 6), note FROM copy_orders FINAL WHERE id = 7`
	}
	if _, err := s.DB.ExecContext(context.Background(), stmt); err != nil {
		t.Fatal(err)
	}
}
